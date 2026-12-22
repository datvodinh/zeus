package claudecode

import (
	"time"

	"example.com/app/worker/daemon/harness"
)

// hookLimit is when Claude Code stops waiting for the hook, in seconds. It then runs the step as if the hook had
// allowed it, so the hook's own wait has to end first, with a no.
const hookLimit = int((harness.HookWait + time.Minute) / time.Second)

// hookEntry is the PreToolUse hook that runs cmd. On Windows Claude Code runs a hook string in PowerShell when Git
// Bash is missing, which cannot parse POSIX quoting: there it is a program and its arguments, run without a shell.
// Elsewhere it stays one shell command, which every Claude Code version reads.
func hookEntry(cmd []string, goos string) map[string]any {
	if goos == "windows" {
		return map[string]any{
			"type": "command", "command": cmd[0], "args": append([]string{}, cmd[1:]...),
			"onFailure": "block", "timeout": hookLimit,
		}
	}
	return map[string]any{"type": "command", "command": shellJoin(cmd), "timeout": hookLimit}
}
