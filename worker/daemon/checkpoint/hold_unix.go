//go:build !windows

package checkpoint

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// hold takes f for this process and those that inherit it; false while another one has it.
func hold(f *os.File) bool {
	return !errors.Is(syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB), syscall.EWOULDBLOCK)
}

func inherit(cmd *exec.Cmd, f *os.File) { cmd.ExtraFiles = append(cmd.ExtraFiles, f) }
