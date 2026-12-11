package update

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// running reports whether the process whose pid the stand-in wrote is still there.
func running(t *testing.T, dir string) bool {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "pid"))
	if err != nil {
		t.Fatalf("the stand-in wrote no pid: %v", err)
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// Windows has no signal 0, but there FindProcess opens the process and fails when it is gone.
	return runtime.GOOS == "windows" || p.Signal(syscall.Signal(0)) == nil
}

// Under a service manager the healthy trial is stopped and Run ends with ErrRestart (the daemon exits 75): the
// manager then starts the new binary, already in place, as the only daemon. The old binary stays as .old.
func TestUnderAServiceAHealthyTrialExits75(t *testing.T) {
	skipOnWindows(t)
	f := newFixture(t, nil)
	f.u.UnderService = true
	rel := f.standIn(t, "healthy")
	start := time.Now()
	if err := f.u.Trial(ctx(t), rel); !errors.Is(err, ErrRestart) {
		t.Fatalf("Trial = %v, want ErrRestart", err)
	}
	if time.Since(start) > 9*time.Second {
		t.Fatal("the trial was not asked to stop: Trial waited for the kill")
	}
	if running(t, f.dir) {
		t.Fatal("the trial still runs beside the daemon the manager will start")
	}
	if b, _ := os.ReadFile(f.self + ".old"); string(b) != "the current daemon" {
		t.Fatal("the previous binary was not kept as .old")
	}
	if st, err := os.Stat(f.self); err != nil || st.Size() < 1<<20 {
		t.Fatalf("the new binary is not in place: %v", err)
	}
	if len(refused(f.dir)) != 0 {
		t.Fatalf("a version that took was marked refused: %v", refused(f.dir))
	}
}

// Under a service manager a trial that fails rolls back as it does without one, and the daemon keeps running.
func TestUnderAServiceAFailedTrialRollsBack(t *testing.T) {
	skipOnWindows(t)
	for _, role := range []string{"exit", "hang"} {
		t.Run(role, func(t *testing.T) {
			f := newFixture(t, nil)
			f.u.UnderService = true
			f.u.healthAfter = 300 * time.Millisecond
			rel := f.standIn(t, role)
			if err := f.u.Trial(ctx(t), rel); err != nil {
				t.Fatalf("Trial = %v, want nil after a rollback", err)
			}
			f.selfIsCurrent(t)
			if !slices.Equal(refused(f.dir), []string{"1.3.0"}) {
				t.Fatalf("refused = %v", refused(f.dir))
			}
		})
	}
}
