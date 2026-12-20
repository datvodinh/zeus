package runner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"sync"
	"time"
)

// bridgeAddr is where a sandboxed script finds the egress proxy: a TCP listener inside the sandbox that forwards to
// the proxy's unix socket, bound in from the host. The sandbox has no other network.
const (
	bridgeAddr = "127.0.0.1:3128"
	sockInside = "/tmp/.egress.sock"
)

var (
	probeOnce sync.Once
	bwrapPath string
)

// SandboxBin is the bubblewrap binary when it can make a network-less sandbox here, else "".
func SandboxBin() string {
	probeOnce.Do(func() {
		if runtime.GOOS != "linux" || os.Getenv("DAEMON_NO_SANDBOX") != "" {
			return
		}
		p, err := exec.LookPath("bwrap")
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if exec.CommandContext(ctx, p, "--unshare-net", "--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc", "true").Run() == nil {
			bwrapPath = p
		}
	})
	return bwrapPath
}

// sandboxPrefix is the command a sandboxed script runs under: the file system read-only, the home folder, the state
// folder and /tmp hidden, the run's folder, the configured checkouts and the run's own clone visible, no network but
// the egress bridge.
func (r *run) sandboxPrefix(cwd, sock string) []string {
	args := []string{
		SandboxBin(), "--die-with-parent", "--unshare-net", "--unshare-pid", "--unshare-ipc", "--new-session",
		"--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc",
	}
	hide := map[string]bool{}
	if h, err := os.UserHomeDir(); err == nil && h != "/" {
		hide[h] = true
	}
	if abs, err := filepath.Abs(r.d.cfg.Dir); err == nil {
		hide[abs] = true
	}
	hidden := make([]string, 0, len(hide))
	for h := range hide {
		hidden = append(hidden, h)
	}
	sort.Strings(hidden)
	for _, h := range hidden {
		args = append(args, "--tmpfs", h)
	}
	args = append(args, "--tmpfs", "/tmp", "--dir", "/tmp/home", "--setenv", "HOME", "/tmp/home")
	repos := make([]string, 0, len(r.d.cfg.Repos)+1)
	for _, p := range r.d.cfg.Repos {
		repos = append(repos, p)
	}
	// A worktree's .git points into the checkout it came from, which may be this computer's own clone.
	if r.src != "" && !slices.Contains(repos, r.src) {
		repos = append(repos, r.src)
	}
	sort.Strings(repos)
	for _, p := range repos {
		args = append(args, "--ro-bind-try", p, p)
	}
	args = append(args, "--bind", cwd, cwd, "--chdir", cwd, "--bind", sock, sockInside,
		"--ro-bind", r.d.cfg.Self, "/tmp/.daemon",
		"--", "/tmp/.daemon", "egress-bridge", "--listen", bridgeAddr, "--to", sockInside, "--")
	return args
}

// netPrefix runs an agent with the whole file system as it is but no network of its own: the egress bridge inside
// its namespace forwards to the run's proxy socket, and unix sockets (agent tools, hooks, credentials) still work.
func (r *run) netPrefix(sock string) []string {
	return []string{
		SandboxBin(), "--die-with-parent", "--unshare-net", "--dev-bind", "/", "/",
		"--", r.d.cfg.Self, "egress-bridge", "--listen", bridgeAddr, "--to", sock, "--",
	}
}
