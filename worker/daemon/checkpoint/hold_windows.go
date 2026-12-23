//go:build windows

package checkpoint

import (
	"os"
	"os/exec"
)

// A program on Windows cannot hand an open file on to the ones it starts, so there nothing waits for them.
func hold(*os.File) bool { return true }

func inherit(*exec.Cmd, *os.File) {}
