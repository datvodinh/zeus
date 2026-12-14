package claudecode

import (
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// Bug: on Windows the hook was one POSIX-quoted string; with no Git Bash Claude Code ran it in PowerShell, which
// cannot parse it, and every tool call was blocked.
// Property: on Windows the hook names the program and its arguments as given, with no quoting, and blocks on failure.
func TestOnWindowsTheHookCarriesItsArgumentsUnquoted(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		cmd := rapid.SliceOfN(rapid.String(), 1, 6).Draw(rt, "command")
		h := hookEntry(cmd, "windows")
		args, _ := h["args"].([]string)
		if h["command"] != cmd[0] || !slices.Equal(args, cmd[1:]) || h["onFailure"] != "block" {
			rt.Fatalf("hook %v does not run %q as given, failing closed", h, cmd)
		}
	})
}
