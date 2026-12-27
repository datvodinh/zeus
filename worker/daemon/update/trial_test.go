package update

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common"
)

// standIn puts a copy of this test binary where a downloaded release would be; role is how it behaves when started.
func (f *fixture) standIn(t *testing.T, role string) Release {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.Open(self)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = src.Close() }()
	path := f.self + ".new"
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o700)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		t.Fatal(err)
	}
	if err := dst.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv(roleVar, role)
	t.Setenv(dirVar, f.dir)
	t.Cleanup(func() { _ = os.WriteFile(filepath.Join(f.dir, "stop"), nil, 0o600) })
	return Release{path: path, version: "1.3.0"}
}

func (f *fixture) selfIsCurrent(t *testing.T) {
	const want = "the current daemon"
	t.Helper()
	if b, _ := os.ReadFile(f.self); string(b) != want {
		t.Fatalf("the daemon binary holds %.40q, want %q", b, want)
	}
}

func skipOnWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in daemon may still run when the test ends, and Windows cannot remove a running binary from the temp dir")
	}
}

func TestTrialRollsBackAndNeverRetriesAVersionThatDoesNotTake(t *testing.T) {
	skipOnWindows(t)
	cases := []struct {
		name, role  string
		healthAfter time.Duration
	}{
		{"the new version exits", "exit", 30 * time.Second},
		{"the new version never connects", "hang", 300 * time.Millisecond},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, nil)
			f.u.healthAfter = c.healthAfter
			rel := f.standIn(t, c.role)
			if err := f.u.Trial(ctx(t), rel); err != nil {
				t.Fatalf("Trial = %v, want nil after a rollback", err)
			}
			f.selfIsCurrent(t)
			if fileExists(f.self+".old") || fileExists(rel.path) {
				t.Fatal("the rollback left files beside the binary")
			}
			if !slices.Equal(refused(f.dir), []string{"1.3.0"}) {
				t.Fatalf("refused = %v, want the version that failed", refused(f.dir))
			}
			f.dl.body = newBinary
			f.u.Offer(ctx(t), f.offer(t, "1.3.0", goodFiles()))
			if f.taken() {
				t.Fatal("the version that failed was offered and taken again")
			}
		})
	}
}

// A trial that ends for a reason outside the new version says nothing of it, so the version may be tried again.
func TestTrialRollsBackAndMayRetryAVersionThatHadNoChance(t *testing.T) {
	skipOnWindows(t)
	for name, spoil := range map[string]func(f *fixture, stop func()){
		"the daemon is stopped":           func(_ *fixture, stop func()) { stop() },
		"the broker is away":              func(f *fixture, _ func()) { f.dl.srv.Close() },
		"a proxy stands before no broker": func(f *fixture, _ func()) { f.dl.asked = http.StatusBadGateway },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, nil)
			f.u.healthAfter = time.Second
			rel := f.standIn(t, "hang")
			tctx, cancel := context.WithCancel(ctx(t))
			defer cancel()
			spoil(f, cancel)
			if err := f.u.Trial(tctx, rel); err != nil {
				t.Fatalf("Trial = %v, want nil after a rollback", err)
			}
			f.selfIsCurrent(t)
			if got := refused(f.dir); len(got) != 0 {
				t.Fatalf("refused = %v, want none", got)
			}
		})
	}
}

// A service manager stops the daemon and the trial at once, and the trial may be gone before the daemon hears of it.
func TestATrialThatEndsAsTheDaemonIsStoppedIsNotRefused(t *testing.T) {
	skipOnWindows(t)
	f := newFixture(t, nil)
	rel := f.standIn(t, "exit")
	tctx, cancel := context.WithTimeout(ctx(t), stopGrace/2)
	defer cancel()
	if err := f.u.Trial(tctx, rel); err != nil {
		t.Fatalf("Trial = %v, want nil after a rollback", err)
	}
	f.selfIsCurrent(t)
	if got := refused(f.dir); len(got) != 0 {
		t.Fatalf("refused = %v, want none", got)
	}
}

func TestABrokerIsAwayAfterRequestsInARowOrAtTheEnd(t *testing.T) {
	probeEvery = time.Millisecond
	t.Cleanup(func() { probeEvery = time.Second })
	for said, want := range map[string]bool{
		"yyyy": false, "ynynyny": false, "ynnyny": false, "ynnnyyy": true, "yyyn": true, "n": true,
	} {
		wctx, stop := context.WithCancel(ctx(t))
		var b brokerWatch
		at := 0
		b.run(wctx, func(context.Context) bool {
			if at == len(said) { // the trial is over: a request it breaks off counts for nothing
				stop()
				return false
			}
			at++
			return said[at-1] == 'y'
		})
		stop()
		if b.was() != want {
			t.Errorf("%s: away is %v", said, b.was())
		}
	}
}

func TestTrialRollsBackADownloadThatCannotBeStarted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("what makes a file executable differs on Windows")
	}
	t.Parallel()
	f := newFixture(t, nil)
	path := f.self + ".new"
	if err := os.WriteFile(path, []byte("not a program"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := f.u.Trial(ctx(t), Release{path: path, version: "1.3.0"}); err != nil {
		t.Fatalf("Trial = %v, want nil after a rollback", err)
	}
	f.selfIsCurrent(t)
	if !slices.Equal(refused(f.dir), []string{"1.3.0"}) {
		t.Fatalf("refused = %v", refused(f.dir))
	}
}

func TestTrialFailsAndKeepsTheCurrentBinaryWhenTheSwapCannotBeMade(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	err := f.u.Trial(ctx(t), Release{path: filepath.Join(t.TempDir(), "missing"), version: "1.3.0"})
	if err == nil || !strings.Contains(err.Error(), "swap in the new binary") {
		t.Fatalf("Trial = %v", err)
	}
	f.selfIsCurrent(t)
	if len(refused(f.dir)) != 0 {
		t.Fatal("a version that was never started was marked refused")
	}
	if err := os.Remove(f.self); err != nil {
		t.Fatal(err)
	}
	err = f.u.Trial(ctx(t), Release{path: filepath.Join(t.TempDir(), "missing"), version: "1.3.0"})
	if err == nil || !strings.Contains(err.Error(), "keep the current binary") {
		t.Fatalf("Trial without a current binary = %v", err)
	}
}

func TestTrialIgnoresAHealthyMarkLeftByAnotherVersion(t *testing.T) {
	skipOnWindows(t)
	f := newFixture(t, nil)
	f.u.healthAfter = 500 * time.Millisecond
	rel := f.standIn(t, "hang")
	if err := os.WriteFile(filepath.Join(f.dir, "update-healthy"), []byte("1.3.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := f.u.Trial(ctx(t), rel); err != nil {
		t.Fatalf("Trial = %v, want a rollback: the mark was there before the trial began", err)
	}
	f.selfIsCurrent(t)
}

// aside are the files that could not be removed.
func (f *fixture) aside() []string {
	left, _ := filepath.Glob(f.self + ".old.*")
	return left
}

// Two updates after an agent's keeper was started, the file that it runs from is in the way, and Windows does not remove
// it. A folder with something in it cannot be removed anywhere.
func TestAFileThatCannotBeRemovedDoesNotStopAnUpdate(t *testing.T) {
	skipOnWindows(t)
	f := newFixture(t, nil)
	old := f.self + ".old"
	if err := os.MkdirAll(filepath.Join(old, "in use"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := f.u.Trial(ctx(t), f.standIn(t, "healthy")); !errors.Is(err, ErrUpdated) {
		t.Fatalf("Trial = %v", err)
	}
	if b, _ := os.ReadFile(old); string(b) != "the current daemon" {
		t.Errorf("the last version is not beside the new one: %.40q", b)
	}
	if len(f.aside()) != 1 {
		t.Errorf("aside are %q", f.aside())
	}
}

func TestTheFileOfAProgramIsRemovedOnceItHasEnded(t *testing.T) {
	f := newFixture(t, nil)
	runs := f.standIn(t, "hang").path
	cmd := exec.Command(runs)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	f.u.clear(runs)
	if fileExists(runs) {
		t.Error("it is still in the way")
	}
	if err := os.WriteFile(filepath.Join(f.dir, "stop"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Error(err)
	}
	f.u.clear(runs)
	if len(f.aside()) > 0 {
		t.Errorf("%q is left", f.aside())
	}
}

func TestMarkHealthyWritesOnlyWhenThisDaemonIsTheVersionOnTrial(t *testing.T) {
	cases := []struct {
		trial string
		want  bool
	}{{common.Version, true}, {"9.9.9", false}, {"", false}}
	for _, c := range cases {
		f := newFixture(t, nil)
		t.Setenv(trialEnv, c.trial)
		f.u.MarkHealthy()
		b, err := os.ReadFile(filepath.Join(f.dir, "update-healthy"))
		if got := err == nil; got != c.want {
			t.Errorf("trial of %q: mark written = %v, want %v", c.trial, got, c.want)
		}
		if c.want && strings.TrimSpace(string(b)) != common.Version {
			t.Errorf("the mark holds %q", b)
		}
	}
}
