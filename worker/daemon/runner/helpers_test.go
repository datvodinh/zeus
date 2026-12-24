package runner

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/desktops"
	"example.com/app/worker/daemon/link/linktest"
	"example.com/app/worker/daemon/logins"
	"example.com/app/worker/daemon/workplace"
)

// TestMain turns the bubblewrap probe off, so a run starts the same way on a computer with it and one without.
func TestMain(m *testing.M) {
	_ = os.Setenv("DAEMON_NO_SANDBOX", "1")
	os.Exit(m.Run())
}

// newRunner is that of a computer linked to b, with its state and work under a temp folder.
func newRunner(t *testing.T, b *linktest.Broker) *Runner {
	t.Helper()
	l, dir, log := b.Link(t), t.TempDir(), slog.New(slog.DiscardHandler)
	cfg := workplace.Config{Dir: filepath.Join(dir, "state"), WorkDir: filepath.Join(dir, "work"), Self: "/opt/daemon/daemon"}
	places := workplace.New(cfg, log, logins.New(cfg.Dir, nil, log, l), desktops.New(desktops.Config{}, log, l), l)
	return New(Config{IdleAfter: func() time.Duration { return time.Hour }}, log, places, l)
}

// assigned is an assignment of a run of harness on a thread.
func assigned(id, harness string) *pb.RunAssigned {
	return &pb.RunAssigned{Run: &pb.Run{Id: id, Harness: harness}, Thread: &pb.Thread{Id: "th_" + id, Title: "A thread", Goal: "do it"}}
}
