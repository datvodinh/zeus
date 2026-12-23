package runner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
)

// Bug: a run told to stop while it started went on: its program was started all the same, and nobody ended it.
// Property: whenever a run is told to stop, it is over soon, it has not failed, and its program is gone.
func TestARunEndsWheneverItIsToldTo(t *testing.T) {
	needsShell(t)
	t.Parallel()
	var d *Runner
	var at atomic.Value
	b := &linktest.Broker{Answer: func(req *pb.Request) (*pb.Response, error) {
		for when, run := range map[string]string{"its lease": req.GetLeaseGet().GetRun(), "its acceptance": req.GetRunAccept().GetRun()} {
			if run != "" && at.Load() == when {
				d.Cancel(run, "paused")
			}
		}
		return nil, nil
	}}
	d = newRunner(t, b)
	work, n := t.TempDir(), 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		id := fmt.Sprintf("told-%d", n)
		when := rapid.SampledFrom([]string{"once", "its lease", "its acceptance", "later"}).Draw(rt, "when")
		at.Store(when)
		a := assigned(id, "script")
		a.Prompt = "echo $$ > " + filepath.Join(work, id) + "; exec sleep 600"
		d.Start(t.Context(), a)
		switch when {
		case "later":
			time.Sleep(time.Duration(rapid.IntRange(1, 30).Draw(rt, "ms")) * time.Millisecond)
			d.Cancel(id, "paused")
		case "once":
			d.Cancel(id, "paused")
		}
		var fin *pb.RunFinish
		for end := time.Now().Add(5 * time.Second); fin == nil; time.Sleep(time.Millisecond) {
			for _, req := range b.All() {
				if f := req.GetRunFinish(); f.GetRun() == id {
					fin = f
				}
			}
			if time.Now().After(end) {
				rt.Fatal("it goes on")
			}
		}
		if fin.GetState() != "finished" || fin.GetError() != "" {
			rt.Fatalf("it ended as %v", fin)
		}
		raw, err := os.ReadFile(filepath.Join(work, id))
		if err != nil {
			return // its program never ran
		}
		pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
		if err != nil {
			return
		}
		if p, err := os.FindProcess(pid); err == nil && !errors.Is(p.Signal(syscall.Signal(0)), os.ErrProcessDone) {
			rt.Fatalf("its program goes on as %d", pid)
		}
	})
	gone(t, d)
}
