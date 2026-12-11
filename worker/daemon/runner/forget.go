package runner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Forget removes the folders a deleted project's threads left on this computer: each thread's own folder (a
// worktree leaves its repository's list too) and the copy of the project's files. A run of it that is still here
// keeps its folder; the broker stopped it, and it is gone at the next Forget or by hand.
func (d *Runner) Forget(project string) {
	if !plainName(project) {
		return
	}
	root := filepath.Join(d.cfg.WorkDir, "projects", project)
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	running := map[string]bool{}
	d.mu.Lock()
	for _, r := range d.runs {
		running[r.a.GetThread().GetId()] = true
	}
	d.mu.Unlock()
	busy := false
	for _, e := range entries {
		thread := strings.TrimSuffix(e.Name(), ".sync.json")
		if !plainName(thread) {
			continue
		}
		if running[thread] {
			busy = true
			continue
		}
		_ = os.RemoveAll(filepath.Join(root, e.Name()))
		if e.IsDir() {
			_ = os.RemoveAll(filepath.Join(d.cfg.WorkDir, thread))
		}
	}
	if !busy {
		_ = os.RemoveAll(root)
	}
	for _, src := range d.cfg.Repos {
		if _, err := os.Stat(filepath.Join(src, ".git")); err == nil {
			_ = exec.Command("git", "-C", src, "worktree", "prune").Run()
		}
	}
	d.log.Info("a deleted project's folders were removed", "project", project)
}

// plainName is an id that names one folder: not empty, no separator, not a dot.
func plainName(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, `/\`)
}
