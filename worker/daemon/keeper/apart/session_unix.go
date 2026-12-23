//go:build !windows

package apart

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"syscall"
)

func detached(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Start()
}

// Lock takes a file for as long as this process lives, or until it is closed. Nobody has it when it is nil.
func Lock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
		return f, nil
	}
	_ = f.Close()
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil, nil
	}
	return nil, err
}

// peer is the process at the other end of a unix socket, or 0.
func peer(c net.Conn, of func(fd int) (int, error)) (pid int) {
	u, ok := c.(*net.UnixConn)
	if !ok {
		return 0
	}
	if raw, err := u.SyscallConn(); err == nil {
		_ = raw.Control(func(fd uintptr) { pid, _ = of(int(fd)) })
	}
	return pid
}
