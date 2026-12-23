package doors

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

func TestAFilesJailHidesTheHomeAndStateAndLeavesOnlyTheBridgeAsNetwork(t *testing.T) {
	t.Parallel()
	state := filepath.Join(t.TempDir(), "state")
	j := Jail{Kind: Files, Hide: []string{state}, Show: []string{"/src/web", "/src/api", "/src/web"}}
	args := j.prefix("/opt/daemon/daemon", "/work/th_r1", "/tmp/ae-r1.sock")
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
		t.Errorf("writable binds = %v, want the program's folder and the proxy socket only", binds)
	}
	if got := after(args, "--ro-bind-try", 2); len(got) != 2 || got[0][0] != "/src/api" || got[1][0] != "/src/web" {
		t.Errorf("checkouts = %v, want both once, read-only, in order", got)
	}
	if got := after(args, "--chdir", 1); len(got) != 1 || got[0][0] != "/work/th_r1" {
		t.Errorf("--chdir = %v", got)
	}
	tail := strings.Join(args[slices.Index(args, "--"):], " ")
	if tail != "-- /tmp/.daemon egress-bridge --listen 127.0.0.1:3128 --to /tmp/.egress.sock --" {
		t.Errorf("the sandboxed command starts %q", tail)
	}
	if slices.Index(args, "--tmpfs") > slices.Index(args, "--bind") {
		t.Error("the program's folder is bound before the folders over it are hidden, which would hide it")
	}
}

func TestANetJailKeepsTheFileSystemAndTakesTheNetworkAway(t *testing.T) {
	t.Parallel()
	got := strings.Join(Jail{Kind: Net}.prefix("/opt/daemon/daemon", "/work/th_r1", "/tmp/ae-r1.sock")[1:], " ")
	want := "--die-with-parent --unshare-net --dev-bind / / -- /opt/daemon/daemon egress-bridge --listen 127.0.0.1:3128 --to /tmp/ae-r1.sock --"
	if got != want {
		t.Fatalf("prefix = %q, want %q", got, want)
	}
}
