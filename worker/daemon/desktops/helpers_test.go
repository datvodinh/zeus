package desktops

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/desktops/holder"
	"example.com/app/worker/daemon/link"
)

// fakeArg makes the test binary a sidecar instead of the tests: fakeArg, how it behaves, the file it logs calls to.
const fakeArg = "desktop-sidecar-fake"

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "desk" {
		if err := holder.Keep(context.Background(), os.Args[2], slog.Default()); err != nil {
			slog.Error("a desktop", "err", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(os.Args) > 3 && os.Args[1] == fakeArg {
		fakeSidecar(os.Args[2], os.Args[3], os.Args[4:])
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeSidecar(mode, logPath string, extra []string) {
	log, _ := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	note := func(s string) { _, _ = log.WriteString(s + "\n") }
	note("argv " + strings.Join(extra, " "))
	typed := ""
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		var m struct {
			ID     int64           `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		answer := func(result string) {
			_, _ = os.Stdout.WriteString(`{"id":` + jsonInt(m.ID) + `,"result":` + result + "}\n")
		}
		fail := func(why string) {
			_, _ = os.Stdout.WriteString(`{"id":` + jsonInt(m.ID) + `,"error":"` + why + "\"}\n")
		}
		if m.Method != "screenshot" {
			note(m.Method + " " + string(m.Params))
		}
		switch {
		case m.Method == "start" && mode == "nostart":
			fail("no container runtime")
		case m.Method == "start" && mode == "hang":
		case m.Method == "start":
			answer(`{"width":1280,"height":800}`)
		case m.Method == "screenshot":
			var p struct {
				MaxWidth int `json:"max_width"`
			}
			_ = json.Unmarshal(m.Params, &p)
			answer(`{"jpeg":"anBn","width":` + jsonInt(int64(p.MaxWidth)) + `,"height":10}`)
		case m.Method == "type":
			var p struct{ Text string }
			_ = json.Unmarshal(m.Params, &p)
			typed += p.Text
			answer("null")
		case m.Method == "typed":
			b, _ := json.Marshal(typed)
			answer(string(b))
		case m.Method == "die":
			os.Exit(1)
		case m.Method == "stop":
			answer("null")
			os.Exit(0)
		default:
			answer("null")
		}
	}
}

func jsonInt(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// world is a set of desktops whose broker and sidecar the test holds.
type world struct {
	set            *Set
	mode, dir, log string
	link           *link.Link
	url            string
	// endLife ends the daemon's lifetime, as when it stops.
	endLife context.CancelFunc

	mu   sync.Mutex
	reqs []*pb.Request
	conn *wire.Conn
	// serves is the broker's end of it.
	serves *wire.Conn
	// away: the project of its runs is, so that a report comes to nothing. knows is what the broker knows of each
	// desktop, as reports say it.
	away  bool
	knows map[string]string
}

func newWorld(t *testing.T, mode string) *world {
	t.Helper()
	//nolint:usetesting // a unix socket path has room for about 100 bytes, and t.TempDir is longer than that on macOS
	dir, err := os.MkdirTemp("", "d")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for end := time.Now().Add(20 * time.Second); len(boxes(t, dir)) > 0; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(end) {
				t.Errorf("desktops are left: %v", boxes(t, dir))
				break
			}
		}
		_ = os.RemoveAll(dir)
	})
	return begin(t, mode, dir, filepath.Join(t.TempDir(), "sidecar.log"))
}

// boxes are the runs whose desktops are there, or on their way out.
func boxes(t *testing.T, dir string) (runs []string) {
	t.Helper()
	all, err := holder.Boxes(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range all {
		runs = append(runs, b.Run)
	}
	slices.Sort(runs)
	return runs
}

// next is the daemon after this one, on the same computer.
func (w *world) next(t *testing.T) *world { t.Helper(); return begin(t, w.mode, w.dir, w.log) }

func begin(t *testing.T, mode, dir, log string) *world {
	t.Helper()
	w := &world{mode: mode, dir: dir, log: log, knows: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(rw, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		w.mu.Lock()
		w.serves = c
		w.mu.Unlock()
		c.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			w.mu.Lock()
			defer w.mu.Unlock()
			if w.serves != c {
				return nil, wire.Errf("unauthorized", "hello first") // there is a newer connection
			}
			if dk := req.GetDesktopReport().GetDesktop(); dk != nil {
				if w.away {
					return nil, &wire.Error{Code: "unavailable", Reason: "away"}
				}
				w.knows[dk.Id] = dk.State + "/" + dk.Run
			}
			w.reqs = append(w.reqs, req)
			return nil, nil
		}
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	w.url = "ws" + strings.TrimPrefix(srv.URL, "http")
	w.link = link.New(srv.URL, func() (*tls.Config, error) { return nil, nil })
	life, stop := context.WithCancel(context.Background())
	w.link.SetLife(life)
	w.endLife = stop
	w.connect(t)
	var sandbox, host []string
	switch mode {
	case "none":
	case "missing":
		sandbox = []string{filepath.Join(t.TempDir(), "no-such-sidecar")}
	default:
		sandbox = []string{os.Args[0], fakeArg, mode, w.log}
		host = []string{os.Args[0], fakeArg, mode, w.log, "host", "--display", ":0"}
	}
	w.set = New(Config{
		Dir: dir, Keep: []string{os.Args[0], "desk"}, Sandbox: func() []string { return sandbox }, Host: host, Beat: time.Millisecond,
	}, slog.New(slog.DiscardHandler), w.link)
	t.Cleanup(func() {
		w.set.mu.Lock()
		desks := make([]*Desktop, 0, len(w.set.desks))
		for _, k := range w.set.desks {
			desks = append(desks, k)
		}
		w.set.mu.Unlock()
		for _, k := range desks {
			k.Close()
		}
		stop()
		w.conn.Close("test over")
	})
	return w
}

// is is how a desktop is, as a report says it.
func (k *Desktop) is() string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.state + "/" + k.run
}

// connect is a new connection to the broker, which knows nothing from before it.
func (w *world) connect(t testing.TB) {
	t.Helper()
	ws, _, err := websocket.Dial(context.Background(), w.url, nil)
	if err != nil {
		t.Fatal(err)
	}
	conn := wire.New(ws)
	go func() { _ = conn.Serve(context.Background()) }()
	w.mu.Lock()
	w.conn, w.knows = conn, map[string]string{}
	w.mu.Unlock()
	w.link.Connected(conn)
}

// drop ends the connection, and there is a new one.
func (w *world) drop(t testing.TB) {
	t.Helper()
	w.link.Dropped(w.conn)
	w.conn.Close("dropped")
	w.connect(t)
	w.set.Online()
}

// reports is every desktop report the broker has for id, as "state" or "state/run", in order.
func (w *world) reports(id string) []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []string
	for _, r := range w.reqs {
		if dk := r.GetDesktopReport().GetDesktop(); dk != nil && dk.GetId() == id {
			s := dk.GetState()
			if dk.GetRun() != "" {
				s += "/" + dk.GetRun()
			}
			out = append(out, s)
		}
	}
	return out
}

func (w *world) frames() []*pb.ScreenFrame {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []*pb.ScreenFrame
	for _, r := range w.reqs {
		if f := r.GetScreenFrame(); f != nil {
			out = append(out, f)
		}
	}
	return out
}

// calls is what the sidecars were asked, one "method params" line each, screenshots left out.
func (w *world) calls() []string {
	b, _ := os.ReadFile(w.log)
	if len(b) == 0 {
		return nil
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}

// fataler is a test, or a made-up story.
type fataler interface {
	Helper()
	Fatalf(format string, args ...any)
}

// eventually waits for ok, which reads what the broker or the sidecar has seen.
func eventually(t fataler, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(30 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("never happened: %s", what)
		}
	}
}

func deadline(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}
