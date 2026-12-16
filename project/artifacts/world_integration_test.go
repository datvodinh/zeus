//go:build integration

package artifacts

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/project/state"
	"example.com/app/shared/common/artifact"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

// fakeHost records what the service tells the apps, the threads and the coordinator, and the audit; machine is the
// certificate's machine.
type fakeHost struct {
	mu        sync.Mutex
	emits     []emitted
	audits    []string
	delivered []string
	wakes     []string
	machine   string
}

func (h *fakeHost) Deliver(_ context.Context, thread, msg, trust string, _ bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.delivered = append(h.delivered, thread+" "+trust+" "+msg)
}

func (h *fakeHost) Wake(_ context.Context, project, kind, env string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.wakes = append(h.wakes, project+" "+kind+" "+env)
}

func (h *fakeHost) Envelope(kind, id, from, trust, name, text string) string {
	return kind + "|" + id + "|" + from + "|" + trust + "|" + name + "|" + text
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.emits = append(h.emits, emitted{stream, ev})
	return ev
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, _ any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, actor+" "+action)
}

func (h *fakeHost) CertMachine(*http.Request) (string, int, string) {
	if h.machine == "" {
		return "", http.StatusUnauthorized, "no certificate"
	}
	return h.machine, 0, ""
}

// fakeGit is the state writer: the files it keeps, and each write ("+path") and delete ("-path") in order.
type fakeGit struct {
	mu     sync.Mutex
	files  map[string][]byte
	log    []string
	noRepo bool
}

func (g *fakeGit) Write(_ context.Context, _, p string, body []byte, _ string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.noRepo {
		return state.ErrNoRepository
	}
	g.files[p] = body
	g.log = append(g.log, "+"+p)
	return nil
}

func (g *fakeGit) Delete(_ context.Context, _, p, _ string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.noRepo {
		return state.ErrNoRepository
	}
	delete(g.files, p)
	g.log = append(g.log, "-"+p)
	return nil
}

func (g *fakeGit) take() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := g.log
	g.log = nil
	slices.Sort(out)
	return out
}

// world is the service on a real database and a blob store on disk: project p1 with the threads "Plan Q4" (th_1,
// run r1) and "Other work" (th_2, run r2), both running on m1.
type world struct {
	t    *testing.T
	s    *Service
	h    *fakeHost
	git  *fakeGit
	pool *pgxpool.Pool
	q    *store.Queries
}

func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	blobs, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, h: &fakeHost{machine: "m1"}, git: &fakeGit{files: map[string][]byte{}}, pool: pool, q: store.New(pool)}
	w.s = New(pool, w.q, blobs, w.h, w.git, slog.New(slog.DiscardHandler))
	w.exec(`INSERT INTO projects (id, name) VALUES ('p1', 'One')`)
	w.exec(`INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k1', 'approved'), ('m2', 'pc', 'code', 'k2', 'approved')`)
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ('th_1', 'p1', 'Plan Q4', 'g', 'working'), ('th_2', 'p1', 'Other work', 'g', 'working')`)
	w.exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('r1', 'th_1', 'm1', 'running', 'claude-code', 'm'), ('r2', 'th_2', 'm1', 'running', 'claude-code', 'm')`)
	return w
}

func (w *world) exec(sql string) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
}

// publish sends files as run's next publish with the query, as the daemon does.
func (w *world) publish(run, query string, files map[string]string) *httptest.ResponseRecorder {
	w.t.Helper()
	var fs []artifact.File
	for _, p := range slices.Sorted(maps.Keys(files)) {
		fs = append(fs, artifact.File{Path: p, Data: []byte(files[p])})
	}
	var body bytes.Buffer
	if err := artifact.WriteTar(&body, fs); err != nil {
		w.t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPut, "/v1/artifacts/"+run+"?"+query, &body)
	r.SetPathValue("run", run)
	rec := httptest.NewRecorder()
	w.s.RunPublish(rec, r)
	return rec
}

// published is a publish that must go in, and what it answered.
func (w *world) published(run, query string, files map[string]string) map[string]any {
	w.t.Helper()
	rec := w.publish(run, query, files)
	if rec.Code != http.StatusOK {
		w.t.Fatalf("publish %s: %d %s", query, rec.Code, rec.Body)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		w.t.Fatal(err)
	}
	return out
}

// live is the live version of q4-plan.
func (w *world) live() store.ArtifactVersion {
	w.t.Helper()
	v, err := w.s.Version(context.Background(), "p1", "q4-plan", 0)
	if err != nil {
		w.t.Fatal(err)
	}
	return v
}

// get is an app's GET of the raw route.
func (w *world) get(name, query string, header http.Header) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "/v1/artifacts/p1/"+name+"/raw?"+query, nil)
	r.SetPathValue("project", "p1")
	r.SetPathValue("name", name)
	maps.Copy(r.Header, header)
	rec := httptest.NewRecorder()
	w.s.Raw(rec, r)
	return rec
}
