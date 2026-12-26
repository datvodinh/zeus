package claudecode

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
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

// Bug: a step whose hook could not start, or broke off, was run.
// Property: however the hook fails, Claude Code is told to block the step (exit code 2); what an answer says is passed on
// as it is.
func TestAHookThatFailsBlocksTheStep(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("there onFailure says it")
	}
	dir := t.TempDir()
	rapid.Check(t, func(rt *rapid.T) {
		words := rapid.StringMatching(`[a-z '"$;&|\\]{0,12}`).Draw(rt, "words")
		exit := rapid.OneOf(rapid.Just(0), rapid.IntRange(1, 255)).Draw(rt, "exit code")
		cmd, want := []string{"/bin/sh", "-c", `printf %s "$1"; exit $2`, "hook", words, strconv.Itoa(exit)}, 2
		switch rapid.SampledFrom([]string{"it runs", "it is not there", "it is no program", "it is killed"}).Draw(rt, "how") {
		case "it runs":
			if exit == 0 {
				want = 0
			}
		case "it is not there":
			cmd, words = append([]string{filepath.Join(dir, "gone")}, cmd...), ""
		case "it is no program":
			cmd, words = append([]string{dir}, cmd...), ""
		case "it is killed":
			cmd[2] = `printf %s "$1"; kill -9 $$`
		}
		c := exec.Command("sh", "-c", hookEntry(cmd, runtime.GOOS)["command"].(string))
		out, err := c.Output()
		if code := c.ProcessState.ExitCode(); code != want || string(out) != words {
			rt.Fatalf("%q exits with %d and says %q, want %d and %q: %v", cmd, code, out, want, words, err)
		}
	})
}
