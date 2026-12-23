package keeper

import (
	"os/exec"
	"testing"
)

func ownSession(*exec.Cmd) {}

func full(t *testing.T, _ string) {
	t.Helper()
	t.Skip("a folder that takes no new file is not to be had with a mode here")
}

func room(*testing.T, string) {}
