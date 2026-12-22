package claudecode

import (
	"slices"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/harness"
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

// Bug: a push nobody approved ran after 30 minutes: Claude Code runs a step whose hook ran out of time, and it stopped
// waiting just before the approval was denied.
// Property: whatever the command and the system, Claude Code waits longer than the hook, which refuses the step itself.
func TestClaudeCodeOutwaitsTheHook(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		cmd := rapid.SliceOfN(rapid.String(), 1, 6).Draw(rt, "command")
		goos := rapid.SampledFrom([]string{"linux", "darwin", "windows"}).Draw(rt, "system")
		if s, _ := hookEntry(cmd, goos)["timeout"].(int); float64(s) <= harness.HookWait.Seconds() {
			rt.Fatalf("Claude Code waits %d s on %s, and the hook %s", s, goos, harness.HookWait)
		}
	})
}
