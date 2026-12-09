package runner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// after is the arguments that follow flag at each place it appears, n at a time.
func after(args []string, flag string, n int) [][]string {
	var out [][]string
	for i, a := range args {
		if a == flag && i+n < len(args) {
			out = append(out, args[i+1:i+1+n])
		}
	}
	return out
}

func TestSandboxBinIsEmptyWhereTheSandboxIsTurnedOff(t *testing.T) {
	t.Parallel()
	if got := SandboxBin(); got != "" {
		t.Fatalf("SandboxBin = %q with DAEMON_NO_SANDBOX set", got)
	}
}

func TestSandboxPrefixHidesTheHomeAndStateAndLeavesOnlyTheBridgeAsNetwork(t *testing.T) {
	t.Parallel()
	state := filepath.Join(t.TempDir(), "state")
	d := &Runner{runs: map[string]*run{}, cfg: Config{Dir: state, Self: "/opt/daemon/daemon", Repos: map[string]string{"web": "/src/web", "api": "/src/api"}}}
	r := newRun(d, assigned("r1", "script"))
	args := r.sandboxPrefix("/work/th_r1", "/tmp/ae-r1.sock")
	for _, flag := range []string{"--die-with-parent", "--unshare-net", "--unshare-pid", "--unshare-ipc", "--new-session"} {
		if !slices.Contains(args, flag) {
			t.Errorf("the sandbox runs without %s", flag)
		}
	}
	if got := after(args, "--ro-bind", 2)[0]; got[0] != "/" || got[1] != "/" {
		t.Errorf("the file system is bound %v, want read-only", got)
	}
	var hidden []string
	for _, h := range after(args, "--tmpfs", 1) {
		hidden = append(hidden, h[0])
	}
	want := []string{state, "/tmp"}
	if h, err := os.UserHomeDir(); err == nil && h != "/" {
		want = append(want, h)
	}
	for _, w := range want {
		if !slices.Contains(hidden, w) {
			t.Errorf("%s is not hidden: %v", w, hidden)
		}
	}
	binds := after(args, "--bind", 2)
	if len(binds) != 2 || !slices.Equal(binds[0], []string{"/work/th_r1", "/work/th_r1"}) || !slices.Equal(binds[1], []string{"/tmp/ae-r1.sock", sockInside}) {
		t.Errorf("writable binds = %v, want the run's folder and the proxy socket only", binds)
	}
	if got := after(args, "--ro-bind-try", 2); len(got) != 2 || got[0][0] != "/src/api" || got[1][0] != "/src/web" {
		t.Errorf("checkouts = %v, want both, read-only, in order", got)
	}
	if got := after(args, "--chdir", 1); len(got) != 1 || got[0][0] != "/work/th_r1" {
		t.Errorf("--chdir = %v", got)
	}
	tail := strings.Join(args[slices.Index(args, "--"):], " ")
	if tail != "-- /tmp/.daemon egress-bridge --listen 127.0.0.1:3128 --to /tmp/.egress.sock --" {
		t.Errorf("the sandboxed command starts %q", tail)
	}
	if slices.Index(args, "--tmpfs") > slices.Index(args, "--bind") {
		t.Error("the run's folder is bound before the folders over it are hidden, which would hide it")
	}
}

func TestSandboxPrefixShowsTheTrustFolderOnlyToARunThatTrustsItsProxy(t *testing.T) {
	t.Parallel()
	d := &Runner{runs: map[string]*run{}, cfg: Config{Dir: t.TempDir(), Self: "/opt/daemon/daemon"}}
	r := newRun(d, assigned("r1", "script"))
	if got := after(r.sandboxPrefix("/w", "/s"), "--ro-bind-try", 2); len(got) != 0 {
		t.Fatalf("a run with no connectors is shown %v", got)
	}
	r.trusted = true
	got := after(r.sandboxPrefix("/w", "/s"), "--ro-bind-try", 2)
	if len(got) != 1 || got[0][0] != r.trustDir() || got[0][1] != r.trustDir() {
		t.Fatalf("a run that trusts its proxy is shown %v, want %s", got, r.trustDir())
	}
}

func TestNetPrefixKeepsTheFileSystemAndTakesTheNetworkAway(t *testing.T) {
	t.Parallel()
	d := &Runner{runs: map[string]*run{}, cfg: Config{Self: "/opt/daemon/daemon"}}
	r := newRun(d, assigned("r1", "codex"))
	got := strings.Join(r.netPrefix("/tmp/ae-r1.sock")[1:], " ")
	want := "--die-with-parent --unshare-net --dev-bind / / -- /opt/daemon/daemon egress-bridge --listen 127.0.0.1:3128 --to /tmp/ae-r1.sock --"
	if got != want {
		t.Fatalf("netPrefix = %q, want %q", got, want)
	}
}
