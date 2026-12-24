//go:build integration

package threads_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/project/side"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// world is the whole project side on a real database, with the control side faked at the seam.
type world struct {
	t      *testing.T
	ctx    context.Context
	pool   *pgxpool.Pool
	q      *store.Queries
	log    *eventlog.Log
	blobs  *blob.Store
	online *computers.Online
	side   *side.Side
	its    *pgxpool.Pool // the project side's own, for a test that has a hook in its queries
	hook   *inBetween
	models *models
	ctl    *control
}

func newWorld(t *testing.T) *world {
	return newWorldWith(t, side.Config{})
}

func newWorldWith(t *testing.T, cfg side.Config) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	blobs, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open blobs: %v", err)
	}
	w := &world{
		t: t, ctx: context.Background(), pool: pool, q: store.New(pool), log: eventlog.New(pool), blobs: blobs,
		online: computers.NewOnline(), its: pool, models: &models{}, ctl: &control{},
	}
	w.build(cfg)
	return w
}

// build makes the project side over the world's records and computers; built again, it is a restarted one.
func (w *world) build(cfg side.Config) {
	w.side = side.New(cfg.WithDefaults(), side.Deps{
		Pool: w.its, Q: store.New(w.its), Log: eventlog.New(w.its), Blobs: w.blobs, Online: w.online,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Leases: leases{}, Logins: logins{}, Credentials: credentials{}, Models: w.models, StepUp: stepUp{}, GitHub: gitHub{},
		Control: w.ctl,
	})
}

// inBetween does something right before one of the queries that are to come, or of those that write. Once the project
// side is stopped, no query comes to anything.
type inBetween struct {
	writes  bool
	left    atomic.Int64
	do      func()
	stopped atomic.Bool
}

var writes = regexp.MustCompile(`(?m)^(INSERT|UPDATE|DELETE|WITH)\b`)

func (h *inBetween) TraceQueryStart(ctx context.Context, _ *pgx.Conn, q pgx.TraceQueryStartData) context.Context {
	if (!h.writes || writes.MatchString(q.SQL)) && h.left.Add(-1) == 0 {
		h.do()
	}
	if h.stopped.Load() {
		gone, cancel := context.WithCancel(ctx)
		cancel()
		return gone
	}
	return ctx
}

func (*inBetween) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// inBetween builds the project side again, with a hook in its queries.
func (w *world) inBetween(cfg side.Config) *inBetween {
	w.t.Helper()
	hook := &inBetween{}
	pc := w.pool.Config()
	pc.ConnConfig.Tracer = hook
	pool, err := pgxpool.NewWithConfig(w.ctx, pc)
	if err != nil {
		w.t.Fatal(err)
	}
	w.t.Cleanup(pool.Close)
	w.its, w.hook = pool, hook
	w.build(cfg)
	return hook
}

// wrong says that something came to nothing, as the project side was stopped in the middle of it. Any other error fails
// the test.
func (w *world) wrong(err error, fail func(string, ...any)) bool {
	if err != nil && (w.hook == nil || !w.hook.stopped.Load()) {
		fail("%v", err)
	}
	return err != nil
}

// stopped has the project side stop right before the n-th query of what, and starts another one.
func (w *world) stopped(cfg side.Config, n int, what func()) {
	hook, pool := w.hook, w.its
	hook.do = func() { hook.stopped.Store(true) }
	hook.left.Store(int64(n))
	what()
	hook.stopped.Store(true)
	w.inBetween(cfg)
	go pool.Close() // waits for whoever still is at something
}

// before has do happen right before the n-th query of what, and says whether what has so many. what goes on after a
// while when do needs something that what holds.
func (h *inBetween) before(n int, do, what func()) bool {
	over := make(chan struct{})
	h.do = func() {
		go func() { defer close(over); do() }()
		select {
		case <-over:
		case <-time.After(20 * time.Millisecond):
		}
	}
	h.left.Store(int64(n))
	what()
	if h.left.Swap(0) > 0 {
		return false
	}
	<-over
	return true
}

func (w *world) project() store.Project {
	w.t.Helper()
	const id = "p1"
	p, err := w.q.CreateProject(w.ctx, store.CreateProjectParams{ID: id, Name: "Project " + id})
	if err != nil {
		w.t.Fatalf("create project: %v", err)
	}
	w.allowAll()
	return p
}

// allowAll lets the project use every computer, as before a project asked for one; askFirst takes them away again.
func (w *world) allowAll() {
	w.t.Helper()
	if _, err := w.pool.Exec(w.ctx, `UPDATE projects SET machines = ARRAY(SELECT id FROM machines WHERE status = 'approved')`); err != nil {
		w.t.Fatalf("allow machines: %v", err)
	}
}

// link is a connected computer's socket: it keeps what was pushed down it.
type link struct {
	mu     sync.Mutex
	pushed []*pb.Event
	err    error
}

func (l *link) Push(_ context.Context, ev *pb.Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pushed = append(l.pushed, ev)
	return l.err
}

func (l *link) Close(string) {}

func (l *link) events() []*pb.Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]*pb.Event(nil), l.pushed...)
}

func (l *link) clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pushed = nil
}

func (l *link) assigned() []*pb.RunAssigned {
	var out []*pb.RunAssigned
	for _, ev := range l.events() {
		if a := ev.GetRunAssigned(); a != nil {
			out = append(out, a)
		}
	}
	return out
}

// machine is an approved computer with these harnesses; it is not connected until connect.
func (w *world) machine(id string, facts computers.Facts) store.Machine {
	w.t.Helper()
	b, _ := json.Marshal(facts)
	if _, err := w.q.CreateMachine(w.ctx, store.CreateMachineParams{ID: id, Name: "name-" + id, Role: "code", Os: "linux", Arch: "arm64", Facts: b, PublicKey: []byte("key-" + id)}); err != nil {
		w.t.Fatalf("create machine: %v", err)
	}
	m, err := w.q.SetMachineStatus(w.ctx, store.SetMachineStatusParams{ID: id, Status: "approved"})
	if err != nil {
		w.t.Fatalf("approve machine: %v", err)
	}
	w.allowAll()
	return m
}

func (w *world) connect(id string) (*computers.Machine, *link) {
	l := &link{}
	d := computers.NewMachine(id, "name-"+id, l)
	w.online.Add(d)
	return d, l
}

// computer is an approved, connected computer that has Claude Code.
func (w *world) computer(id string) (*computers.Machine, *link) {
	w.machine(id, computers.Facts{Harnesses: []string{"claude-code"}})
	return w.connect(id)
}

func (w *world) thread(id string) store.Thread {
	w.t.Helper()
	t, err := w.q.GetThread(w.ctx, id)
	if err != nil {
		w.t.Fatalf("get thread %s: %v", id, err)
	}
	return t
}

func (w *world) run(id string) store.Run {
	w.t.Helper()
	r, err := w.q.GetRun(w.ctx, id)
	if err != nil {
		w.t.Fatalf("get run %s: %v", id, err)
	}
	return r
}

func (w *world) runs(thread string) []store.ListRunsRow {
	w.t.Helper()
	rs, err := w.q.ListRuns(w.ctx, thread)
	if err != nil {
		w.t.Fatalf("list runs: %v", err)
	}
	return rs
}

// activeRun is the thread's one live run.
func (w *world) activeRun(thread string) store.Run {
	w.t.Helper()
	r, err := w.q.ActiveRunForThread(w.ctx, thread)
	if err != nil {
		w.t.Fatalf("thread %s has no active run: %v", thread, err)
	}
	return r
}

func (w *world) events(stream string) []*pb.StreamEvent {
	w.t.Helper()
	evs, err := w.log.Since(w.ctx, stream, 0, 5000)
	if err != nil {
		w.t.Fatalf("read %s: %v", stream, err)
	}
	return evs
}

func (w *world) count(sql string, args ...any) int {
	w.t.Helper()
	var n int
	if err := w.pool.QueryRow(w.ctx, sql, args...).Scan(&n); err != nil {
		w.t.Fatalf("count %q: %v", sql, err)
	}
	return n
}

func codeOf(t *testing.T, err error) string {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error %v is not a wire error", err)
	}
	return we.Code
}

type leases struct{}

func (leases) Named(context.Context, string, string) (string, error) {
	return "", errors.New("no such secret")
}

type logins struct{}

func (logins) CoordinatorReport(context.Context, *pb.LoginReport) {}

type credentials struct{}

func (credentials) RecordLease(context.Context, string, string, store.Run, time.Time) {}

func (credentials) LeaseSecrets(_ context.Context, _ *computers.Machine, _ store.Run, _ string, secrets []string, l *pb.Lease) error {
	for _, s := range secrets {
		l.Env[s] = "value-of-" + s
	}
	return nil
}

func (credentials) Scopes(context.Context) []store.ListRunCredentialsRow { return nil }

func (credentials) Connections(context.Context) []*pb.CredentialInfo { return nil }

func (credentials) Allow(context.Context, seam.ConnectionAt, string) {}

func (credentials) Release(context.Context, seam.ConnectionAt) {}

// models lists the harness/model pairs a test adds; a run takes its thread's model.
type models struct {
	mu     sync.Mutex
	listed map[string]bool
}

func (m *models) Lists(_ context.Context, h, id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.listed[h+"/"+id]
}

func (m *models) Fits(ctx context.Context, h, _, id string) bool { return m.Lists(ctx, h, id) }

func (m *models) ForRun(_ context.Context, t store.Thread, _ string) string { return t.Model }

type stepUp struct{}

func (stepUp) SteppedUp(context.Context, who.Identity) bool { return true }

// gitHub is a workspace with no GitHub App installed.
type gitHub struct{}

func (gitHub) App() (string, string, bool) { return "", "", false }

func (gitHub) AppToken(context.Context, []string) (string, time.Time, error) {
	return "", time.Time{}, errors.New("no GitHub App")
}

func (gitHub) ChecksToken(context.Context, []string) (string, error) {
	return "", errors.New("no GitHub App")
}

func (gitHub) On(string, string) seam.Repo { return nil }

func (gitHub) Repositories(context.Context) ([]seam.RepoInfo, []string, error) {
	return nil, nil, errors.New("no GitHub App")
}

func (gitHub) MakeRepository(context.Context, string, string) error {
	return errors.New("no GitHub App")
}

func (gitHub) ReadToken(context.Context, []string) (string, time.Time, error) {
	return "", time.Time{}, errors.New("no GitHub App")
}

func (gitHub) PushPermit(context.Context, string, string, []string) (string, error) {
	return "", errors.New("no GitHub App")
}

// control is the control side: it knows which computer a request's certificate names.
type control struct {
	mu       sync.Mutex
	cert     string
	certCode int
}

func (c *control) CertMachine(*http.Request) (string, int, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.certCode != 0 {
		return "", c.certCode, "no client certificate"
	}
	return c.cert, 0, ""
}

func (c *control) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	return &pb.Machine{Id: m.ID, Name: m.Name}
}

func (c *control) Machines(context.Context) ([]*pb.Machine, error) { return nil, nil }

func (c *control) DecideMachine(context.Context, who.Identity, string, string) error { return nil }

func (c *control) MachinesChanged(context.Context, ...string) {}

func (c *control) SaveRule(context.Context, []byte) error { return nil }

func (c *control) PushApproval(*pb.Approval) {}

func (c *control) PushQuestion(*pb.Question) {}

func (c *control) Projects(context.Context) ([]seam.ProjectName, error) { return nil, nil }

func (c *control) MessageProject(context.Context, seam.ProjectMessage) error { return nil }
