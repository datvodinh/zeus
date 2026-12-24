package workplace

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"example.com/app/worker/daemon/checkpoint"
)

// Forget removes the folders a deleted project's threads left on this computer: each thread's own folder (a
// worktree leaves its repository's list too), the copy of the project's files and the staging folders. An agent of it
// that is still here keeps its folders; the broker stopped it, and they are gone at the next Forget or by hand.
func (d *Places) Forget(project string) {
	if !plainName(project) {
		return
	}
	here := map[string]bool{}
	d.mu.Lock()
	for _, p := range d.here {
		here[p.a.GetThread().GetId()] = true
	}
	d.mu.Unlock()
	copies := d.forgetIn(filepath.Join(d.cfg.WorkDir, "projects", project), ".sync.json", here)
	staging := d.forgetIn(filepath.Join(d.cfg.WorkDir, "staging", project), ".json", here)
	if !copies && !staging {
		return
	}
	srcs, _ := filepath.Glob(filepath.Join(d.cfg.WorkDir, clonesDir, "*", "*"))
	for _, src := range d.repos() {
		srcs = append(srcs, src)
	}
	for _, src := range srcs {
		if _, err := os.Stat(filepath.Join(src, ".git")); err == nil {
			_ = exec.Command("git", "-C", src, "worktree", "prune").Run()
		}
	}
	d.log.Info("a deleted project's folders were removed", "project", project)
}

// forgetIn removes what root holds of each thread without an agent here: its folder, what is on its way into that and the
// state file named with the suffix state, and with the folder the thread's own; root goes too when nobody uses it. It says
// root was there.
func (d *Places) forgetIn(root, state string, here map[string]bool) bool {
	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}
	busy := false
	for _, e := range entries {
		thread := strings.TrimSuffix(strings.TrimSuffix(e.Name(), state), partsSuffix)
		if !plainName(thread) {
			continue
		}
		if here[thread] {
			busy = true
			continue
		}
		_ = os.RemoveAll(filepath.Join(root, e.Name()))
		if e.IsDir() {
			checkpoint.Discard(filepath.Join(d.cfg.WorkDir, thread), "", thread)
		}
	}
	if !busy {
		_ = os.RemoveAll(root)
	}
	return true
}

// plainName is an id that names one folder: not empty, no separator, not a dot.
func plainName(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, `/\`)
}
