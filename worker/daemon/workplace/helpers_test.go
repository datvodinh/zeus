package workplace

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/desktops"
	"example.com/app/worker/daemon/desktops/holder"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/link/linktest"
	"example.com/app/worker/daemon/logins"
)

// TestMain turns the bubblewrap probe off, so an agent starts the same way on a computer with it and one without, and
// keeps the computer's own settings of git out: those of Windows change how lines end.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "desk" {
		if err := holder.Keep(context.Background(), os.Args[2], slog.Default()); err != nil {
			slog.Error("a desktop", "err", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(os.Args) == 2 && os.Args[1] == "app-server" {
		fakeCodex()
		os.Exit(0)
	}
	if journal := os.Getenv(fakeSidecarVar); journal != "" {
		fakeSidecar(journal, os.Getenv(fakeLabelVar))
		os.Exit(0)
	}
	if job := os.Getenv(makeFolderVar); job != "" {
		os.Exit(makeFolderFor(job))
	}
	_ = os.Setenv("DAEMON_NO_SANDBOX", "1")
	_ = os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	_ = os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	settleAfter, renewAfter = 0, 10*time.Millisecond
	os.Exit(m.Run())
}

// fakeCodex says that it is signed in when its folder has a sign-in.
func fakeCodex() {
	_, err := os.Stat(filepath.Join(os.Getenv("CODEX_HOME"), "auth.json"))
	account := map[string]any{"requiresOpenaiAuth": err != nil}
	in, out := json.NewDecoder(os.Stdin), json.NewEncoder(os.Stdout)
	for {
		var msg struct {
			ID *int `json:"id"`
		}
		if in.Decode(&msg) != nil {
			return
		}
		if msg.ID != nil {
			_ = out.Encode(map[string]any{"id": msg.ID, "result": account})
		}
	}
}

// fixed are checkouts that never change.
func fixed(repos map[string]string) func() map[string]string {
	return func() map[string]string { return repos }
}

// newPlaces are those of a computer linked to b, with its state and work under a temp folder. Desktops boot with
// sidecarCmd.
func newPlaces(t *testing.T, b *linktest.Broker, cfg Config, sidecarCmd ...string) *Places {
	t.Helper()
	l := b.Link(t)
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
	log := slog.New(slog.DiscardHandler)
	desks := desktops.New(desktops.Config{Dir: shortDir(t), Keep: []string{os.Args[0], "desk"}, Sandbox: func() []string { return sidecarCmd }}, log, l)
	return New(cfg, log, logins.New(cfg.Dir, cfg.HarnessBins, log, l), desks, l)
}

// shortDir is a temp folder whose name leaves room for the address of a unix socket.
func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "d") //nolint:usetesting // t.TempDir is too long for that on macOS
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// here is a project side that is there.
func here(context.Context) error { return nil }

// shown is what a place adds to its thread.
type shown struct {
	mu  sync.Mutex
	evs []*pb.StreamEvent
}

func (s *shown) stream() Stream {
	return Stream{Tell: func(ev *pb.StreamEvent) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.evs = append(s.evs, ev)
	}}
}

// take is all of it since the last time.
func (s *shown) take() []*pb.StreamEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	evs := s.evs
	s.evs = nil
	return evs
}

// assigned is an assignment of a run of harness on a thread.
func assigned(id, harness string) *pb.RunAssigned {
	return &pb.RunAssigned{Run: &pb.Run{Id: id, Harness: harness}, Thread: &pb.Thread{Id: "th_" + id, Title: "A thread", Goal: "do it"}}
}

// use has the agent of p call one of its tools.
func use(t testing.TB, p *Place, tool, args string) toolsock.Response {
	t.Helper()
	res, err := p.Carry(t.Context(), Call{ID: "c1", Line: 1}, tool, json.RawMessage(args))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// opened are the doors of a program of p.
func opened(t testing.TB, p *Place) *doors.Doors {
	t.Helper()
	d, err := doors.Open(t.Context(), p.Doors(ids.New("t")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	return d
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
	git(t, dir, "commit", "-q", "-m", "seed")
	return dir
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=seed", "-c", "user.email=seed@example.com"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
