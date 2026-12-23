package runner

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/desktops"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/logins"
)

// TestMain turns the bubblewrap probe off, so a run starts the same way on a computer with it and one without.
func TestMain(m *testing.M) {
	if journal := os.Getenv(fakeSidecarVar); journal != "" {
		fakeSidecar(journal, os.Getenv(fakeLabelVar))
		os.Exit(0)
	}
	if job := os.Getenv(makeFolderVar); job != "" {
		os.Exit(makeFolderFor(job))
	}
	_ = os.Setenv("DAEMON_NO_SANDBOX", "1")
	settleAfter, renewAfter = 0, 10*time.Millisecond
	os.Exit(m.Run())
}

// broker is the broker as a runner sees it: one socket answering requests, and the HTTP routes for files.
type broker struct {
	mu     sync.Mutex
	reqs   []*pb.Request
	answer func(req *pb.Request) (*pb.Response, error)
	// ack says up to which event a batch is taken; nil takes all of it.
	ack  func(ev *pb.RunEvents) uint64
	http http.Handler
	seen chan struct{}
	url  string
}

func (b *broker) serve(_ context.Context, req *pb.Request) (*pb.Response, error) {
	b.mu.Lock()
	b.reqs = append(b.reqs, req)
	answer, ack := b.answer, b.ack
	b.mu.Unlock()
	select {
	case b.seen <- struct{}{}:
	default:
	}
	if ev := req.GetRunEvents(); ev != nil {
		upto := ev.GetFirstDseq() + uint64(len(ev.GetEvents())) - 1
		if ack != nil {
			upto = ack(ev)
		}
		return &pb.Response{Ok: true, Result: &pb.Response_RunEventsAck{RunEventsAck: &pb.RunEventsAck{UptoDseq: upto}}}, nil
	}
	if answer != nil {
		return answer(req)
	}
	return nil, nil
}

// all is every request the broker has received so far.
func (b *broker) all() []*pb.Request {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*pb.Request(nil), b.reqs...)
}

// await waits for the first request pick accepts.
func (b *broker) await(t *testing.T, what string, pick func(*pb.Request) bool) *pb.Request {
	t.Helper()
	deadline := time.After(60 * time.Second)
	for {
		for _, r := range b.all() {
			if pick(r) {
				return r
			}
		}
		select {
		case <-b.seen:
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			t.Fatalf("the broker never received %s", what)
		}
	}
}

// dial opens a connection to b, as the daemon does each time the one before ended.
func (b *broker) dial(t *testing.T) *wire.Conn {
	t.Helper()
	ws, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(b.url, "http")+"/socket", nil)
	if err != nil {
		t.Fatal(err)
	}
	conn := wire.New(ws)
	go func() { _ = conn.Serve(context.WithoutCancel(t.Context())) }()
	t.Cleanup(func() { conn.Close("test over") })
	return conn
}

// newRunner is a runner connected to b, with its state and work under a temp folder.
func newRunner(t *testing.T, b *broker, cfg Config) *Runner {
	t.Helper()
	return newRunnerWith(t, b, cfg, nil)
}

// newRunnerWith is newRunner whose runs boot their desktops with sidecarCmd.
func newRunnerWith(t *testing.T, b *broker, cfg Config, sidecarCmd []string) *Runner {
	t.Helper()
	b.seen = make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/socket" {
			if b.http == nil {
				http.NotFound(w, r)
				return
			}
			b.http.ServeHTTP(w, r)
			return
		}
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = b.serve
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	b.url = srv.URL
	l := link.New(srv.URL, func() (*tls.Config, error) { return nil, nil })
	l.Connected(b.dial(t))
	dir := t.TempDir()
	if cfg.Dir == "" {
		cfg.Dir = filepath.Join(dir, "state")
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = filepath.Join(dir, "work")
	}
	if cfg.Self == "" {
		cfg.Self = "/opt/daemon/daemon"
	}
	if cfg.IdleAfter == 0 {
		cfg.IdleAfter = time.Hour
	}
	log := slog.New(slog.DiscardHandler)
	return New(cfg, log, logins.New(cfg.Dir, cfg.HarnessBins, log, l), desktops.New(sidecarCmd, nil, log, l), l)
}

// assigned is an assignment of a run of harness on a thread.
func assigned(id, harness string) *pb.RunAssigned {
	return &pb.RunAssigned{Run: &pb.Run{Id: id, Harness: harness}, Thread: &pb.Thread{Id: "th_" + id, Title: "A thread", Goal: "do it"}}
}

// gitRepo makes a repository with one commit and returns its folder.
func gitRepo(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# repo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "seed")
	return dir
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
