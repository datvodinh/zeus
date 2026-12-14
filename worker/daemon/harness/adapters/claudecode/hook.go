package claudecode

// hookEntry is the PreToolUse hook that runs cmd. On Windows Claude Code runs a hook string in PowerShell when Git
// Bash is missing, which cannot parse POSIX quoting: there it is a program and its arguments, run without a shell.
// Elsewhere it stays one shell command, which every Claude Code version reads.
func hookEntry(cmd []string, goos string) map[string]any {
	if goos == "windows" {
		return map[string]any{
			"type": "command", "command": cmd[0], "args": append([]string{}, cmd[1:]...),
			"onFailure": "block", "timeout": 1800,
		}
	}
	return map[string]any{"type": "command", "command": shellJoin(cmd), "timeout": 1800}
}
