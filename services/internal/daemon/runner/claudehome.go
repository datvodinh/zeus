package runner

import (
	"os"
	"path/filepath"
	"regexp"
)

// machineClaudeDir is where Claude Code keeps this machine's own sign-in and sessions. Every Claude Code run here
// uses it: the daemon brings no sign-in of its own, so a run never gets a config folder apart from the machine's.
func machineClaudeDir() string {
	if v := os.Getenv("CLAUDE_CONFIG_DIR"); v != "" {
		return v
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(h, ".claude")
}

var notWord = regexp.MustCompile(`[^a-zA-Z0-9]`)

// carryClaudeSession: Claude Code keeps a session in its config folder, filed by its work folder. When a thread
// resumes in another work folder, or its session is in a folder the daemon gave an earlier run (from), the session
// is copied to where this run looks for it, so the thread continues instead of failing to resume.
func carryClaudeSession(to string, from []string, cwd, id string) {
	if to == "" || id == "" || filepath.Base(id) != id {
		return
	}
	if resolved, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = resolved
	}
	dst := filepath.Join(to, "projects", notWord.ReplaceAllString(cwd, "-"), id+".jsonl")
	if _, err := os.Stat(dst); err == nil {
		return
	}
	for _, dir := range append([]string{to}, from...) {
		if dir == "" {
			continue
		}
		found, _ := filepath.Glob(filepath.Join(dir, "projects", "*", id+".jsonl"))
		for _, src := range found {
			b, err := os.ReadFile(src)
			if err != nil {
				continue
			}
			if os.MkdirAll(filepath.Dir(dst), 0o700) == nil && os.WriteFile(dst, b, 0o600) == nil {
				return
			}
		}
	}
}
