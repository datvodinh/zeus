package claudecode

import (
	"time"

	"example.com/app/worker/daemon/harness"
)

// hookLimit is when Claude Code stops waiting for the hook, in seconds. It then runs the step as if the hook had
// allowed it, so the hook's own wait has to end first, with a no.
const hookLimit = int((harness.HookWait + time.Minute) / time.Second)

// hookEntry is the PreToolUse hook that runs cmd. Claude Code runs a step whose hook failed, unless the hook exits with
// 2, so the shell makes that of every failure. On Windows it would run a hook string in PowerShell when Git Bash is
// missing, which cannot parse POSIX quoting: there it is a program and its arguments, and onFailure says the same.
func hookEntry(cmd []string, goos string) map[string]any {
	if goos == "windows" {
		return map[string]any{
			"type": "command", "command": cmd[0], "args": append([]string{}, cmd[1:]...),
			"onFailure": "block", "timeout": hookLimit,
		}
	}
	return map[string]any{"type": "command", "command": shellJoin(cmd) + " || exit 2", "timeout": hookLimit}
}
