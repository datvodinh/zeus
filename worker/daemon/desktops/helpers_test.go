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
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link"
)

// fakeArg makes the test binary a sidecar instead of the tests: fakeArg, how it behaves, the file it logs calls to.
const fakeArg = "desktop-sidecar-fake"

func TestMain(m *testing.M) {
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
		case m.Method == "publish" && mode == "nopublish":
			fail("no route to the room")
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
	set *Set
	log string
	// endLife ends the daemon's lifetime, as when it stops.
	endLife context.CancelFunc

	mu   sync.Mutex
	reqs []*pb.Request
}

func newWorld(t *testing.T, mode string) *world {
	t.Helper()
	w := &world{log: filepath.Join(t.TempDir(), "sidecar.log")}
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(rw, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			w.mu.Lock()
			w.reqs = append(w.reqs, req)
			w.mu.Unlock()
			return nil, nil
		}
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	ws, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	conn := wire.New(ws)
	go func() { _ = conn.Serve(context.WithoutCancel(t.Context())) }()
	l := link.New(srv.URL, func() (*tls.Config, error) { return nil, nil })
	l.Connected(conn)
	life, stop := context.WithCancel(context.Background())
	l.SetLife(life)
	w.endLife = stop
	var sandbox, host []string
	switch mode {
	case "none":
	case "missing":
		sandbox = []string{filepath.Join(t.TempDir(), "no-such-sidecar")}
	default:
		sandbox = []string{os.Args[0], fakeArg, mode, w.log}
		host = []string{os.Args[0], fakeArg, mode, w.log, "host", "--display", ":0"}
	}
	w.set = New(sandbox, host, slog.New(slog.DiscardHandler), l)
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
		conn.Close("test over")
	})
	return w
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

// eventually waits for ok, which reads what the broker or the sidecar has seen.
func eventually(t *testing.T, what string, ok func() bool) {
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
