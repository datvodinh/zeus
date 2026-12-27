package stack

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

var (
	buildOnce sync.Once
	errBuild  error
	binDir    string
)

// programs are what the tests start. The broker checks its HTTP against proto/openapi (apicheck.go).
var programs = []struct{ dir, pkg, out, tags, ldflags string }{
	{"broker", "./cmd/broker", "broker", "apicheck", ""},
	// A broker that starts without OpenBao, as releases before connectors P4 did: it makes their data folders.
	{"broker", "./cmd/broker", "broker-files", "apicheck", "-X main.keysInFiles=1"},
	{"worker/daemon", "./cmd/daemon", "daemon", "", ""},
	{"broker", "./cmd/media", "media", "", ""},
	{"worker/daemon", "./cmd/release", "release", "", ""},
	{"e2e/go", "./fakes/claude", "claude", "", ""},
	{"e2e/go", "./fakes/codex", "codex", "", ""},
	{"e2e/go", "./fakes/acp", "opencode", "", ""},
	{"e2e/go", "./fakes/acp", "gemini", "", ""},
	{"e2e/go", "./fakes/acp", "grok", "", ""},
	// A stand-in for an editor server, under the two names the daemon tells apart.
	{"e2e/go", "./fakes/editor", "openvscode-server", "", ""},
	{"e2e/go", "./fakes/editor", "code-server", "", ""},
	// A stand-in for the remote desktop's capture helper.
	{"e2e/go", "./fakes/capture", "capture-helper", "", ""},
}

// Bin returns a built binary path (broker, daemon, claude).
func Bin(t testing.TB, name string) string {
	buildOnce.Do(build)
	if errBuild != nil {
		t.Fatalf("build: %v", errBuild)
	}
	return filepath.Join(binDir, name)
}

// sweepBins removes the binaries of test processes that ended: no package here has an end of its own to do it at.
func sweepBins() {
	dirs, _ := filepath.Glob(filepath.Join(os.TempDir(), "e2e-bin-*-*"))
	for _, d := range dirs {
		var pid int
		if _, err := fmt.Sscanf(filepath.Base(d), "e2e-bin-%d-", &pid); err == nil && errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			_ = os.RemoveAll(d)
		}
	}
}

func build() {
	sweepBins()
	binDir, errBuild = os.MkdirTemp("", fmt.Sprintf("e2e-bin-%d-", os.Getpid()))
	if errBuild != nil {
		return
	}
	if shared := os.Getenv("E2E_BIN_DIR"); shared != "" {
		errBuild = linkPrograms(shared, binDir)
	} else {
		errBuild = buildPrograms(binDir)
	}
	if errBuild != nil {
		return
	}
	if errBuild = ensurePostgres(); errBuild == nil {
		errBuild = ensureOpenBao()
	}
}

func buildPrograms(into string) error {
	for _, p := range programs {
		cmd := exec.Command("go", "build", "-tags", p.tags, "-ldflags", p.ldflags, "-o", filepath.Join(into, p.out), p.pkg)
		cmd.Dir = filepath.Join(Root, p.dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s: %w\n%s", p.out, err, out)
		}
	}
	return nil
}

// linkPrograms builds into a folder that every process of one run of the suite shares (tools/verify/suites.mjs), and
// links the programs into this one's own, where a test may put another version of one beside them.
func linkPrograms(shared, into string) error {
	lock, err := os.OpenFile(filepath.Join(shared, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("lock the shared programs: %w", err)
	}
	built := filepath.Join(shared, "built")
	if _, err := os.Stat(built); err != nil {
		if err := buildPrograms(shared); err != nil {
			return err
		}
		if err := os.WriteFile(built, nil, 0o600); err != nil {
			return err
		}
	}
	for _, p := range programs {
		if err := os.Link(filepath.Join(shared, p.out), filepath.Join(into, p.out)); err != nil {
			return err
		}
	}
	return nil
}
