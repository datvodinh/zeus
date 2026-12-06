package runner

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"example.com/app/services/internal/daemon/checkpoint"
)

// baseTimeout bounds the fetch of a thread's base branch.
const baseTimeout = 2 * time.Minute

// startFromBase moves a thread's new worktree to the head of its base branch on origin: the project's integration
// branch, which threads start from and merge into (ADR 0009). git fetches with the run's own credentials, through
// this daemon. A checkout with no origin, or an origin without the branch, keeps the HEAD it started on.
func (r *run) startFromBase(ctx context.Context) {
	branch := r.a.GetBaseBranch()
	if !r.fresh || branch == "" || r.cwd == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, baseTimeout)
	defer cancel()
	r.mu.Lock()
	env := os.Environ()
	for k, v := range r.env {
		env = append(env, k+"="+v)
	}
	r.mu.Unlock()
	git := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", r.cwd}, args...)...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	if out, err := git("fetch", "-q", "origin", branch); err != nil {
		r.d.log.Info("base branch not fetched; the thread starts from the checkout", "run", r.id, "branch", branch, "why", out)
		return
	}
	if out, err := git("reset", "-q", "--hard", "FETCH_HEAD"); err != nil {
		r.d.log.Warn("base branch", "run", r.id, "branch", branch, "err", out)
		return
	}
	if head, err := git("rev-parse", "HEAD"); err == nil {
		_ = os.WriteFile(checkpoint.BaseFile(r.cwd), []byte(head+"\n"), 0o600)
	}
}
