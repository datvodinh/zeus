package doors

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"
)

// Kind is what a program is kept from.
type Kind string

const (
	Free  Kind = ""      // nothing: its environment names the proxy, and a tool can go around it
	Net   Kind = "net"   // the network: the proxy is its one way out
	Files Kind = "files" // that, and every file but its folder and what Show names, which it only reads
)

// Jail is how a program is kept in.
type Jail struct {
	Kind Kind `json:"kind,omitempty"`
	// Hide and Show are folders for Files: hidden beside the home folder, and seen again.
	Hide []string `json:"hide,omitempty"`
	Show []string `json:"show,omitempty"`
}

// bridgeAddr is where a jailed program finds the proxy: a listener in its own network that forwards to the proxy's unix
// socket, bound in from outside.
const (
	bridgeAddr = "127.0.0.1:3128"
	sockInside = "/tmp/.egress.sock"
)

var (
	probeOnce sync.Once
	bwrapPath string
)

// SandboxBin is the bubblewrap binary when it can make a jail without a network here, else "".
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

// prefix is the command that a jailed program runs under.
func (j Jail) prefix(self, cwd, sock string) []string {
	if j.Kind == Files {
		return j.files(self, cwd, sock)
	}
	// The whole file system as it is, so its other sockets (tools, hooks, credentials) still work.
	return []string{
		SandboxBin(), "--die-with-parent", "--unshare-net", "--dev-bind", "/", "/",
		"--", self, "egress-bridge", "--listen", bridgeAddr, "--to", sock, "--",
	}
}

// files has the file system read-only, the home folder, what Hide names and /tmp hidden, and the program's folder and
// what Show names visible.
func (j Jail) files(self, cwd, sock string) []string {
	args := []string{
		SandboxBin(), "--die-with-parent", "--unshare-net", "--unshare-pid", "--unshare-ipc", "--new-session",
		"--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc",
	}
	hidden := make([]string, 0, len(j.Hide)+1)
	if h, err := os.UserHomeDir(); err == nil && h != "/" {
		hidden = append(hidden, h)
	}
	for _, h := range j.Hide {
		if abs, err := filepath.Abs(h); err == nil {
			hidden = append(hidden, abs)
		}
	}
	slices.Sort(hidden)
	for _, h := range slices.Compact(hidden) {
		args = append(args, "--tmpfs", h)
	}
	args = append(args, "--tmpfs", "/tmp", "--dir", "/tmp/home", "--setenv", "HOME", "/tmp/home")
	shown := slices.Sorted(slices.Values(j.Show))
	for _, p := range slices.Compact(shown) {
		args = append(args, "--ro-bind-try", p, p)
	}
	return append(args, "--bind", cwd, cwd, "--chdir", cwd, "--bind", sock, sockInside,
		"--ro-bind", self, "/tmp/.daemon",
		"--", "/tmp/.daemon", "egress-bridge", "--listen", bridgeAddr, "--to", sockInside, "--")
}
