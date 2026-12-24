//go:build windows

package checkpoint

import (
	"os"
	"os/exec"
)

// A program on Windows cannot hand an open file on to the ones it starts, so there nothing waits for them.
func hold(*os.File) bool { return true }

func inherit(*exec.Cmd, *os.File) {}

// unmark removes f. Windows removes no file that is open.
func unmark(f *os.File) error {
	_ = f.Close()
	return os.Remove(f.Name())
}
