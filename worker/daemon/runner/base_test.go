package runner

import (
	"log/slog"
	"path/filepath"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
)

// cloned is a checkout of a new origin whose branch integration is one commit ahead of main.
func cloned(t *testing.T) string {
	t.Helper()
	origin := gitRepo(t)
	checkout := filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "clone", "-q", origin, checkout)
	git(t, origin, "checkout", "-q", "-b", "integration")
	write(t, filepath.Join(origin, "merged.txt"), "merged work")
	git(t, origin, "add", ".")
	git(t, origin, "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "merged")
	git(t, origin, "checkout", "-q", "main")
	return checkout
}

// worktree is a run of a thread on checkout with its worktree made.
func worktree(t *testing.T, checkout, base string) *run {
	t.Helper()
	d := &Runner{runs: map[string]*run{}, log: slog.New(slog.DiscardHandler), cfg: Config{WorkDir: filepath.Join(t.TempDir(), "work"), Repos: map[string]string{"web": checkout}}}
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	a.BaseBranch = base
	r := newRun(d, a)
	dir, err := r.workdir(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	r.cwd = dir
	return r
}

func TestAWorktreeKeepsTheHeadItStartedOn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		base   string
		change func(t *testing.T, r *run, checkout string)
	}{
		{"with no base branch", "", nil},
		{"when origin has no such branch", "no-such-branch", nil},
		{"when a run before it made the worktree", "integration", func(_ *testing.T, r *run, _ string) { r.fresh = false }},
		{"when the checkout has no origin", "integration", func(t *testing.T, _ *run, checkout string) { git(t, checkout, "remote", "remove", "origin") }},
		{"when the run has no folder", "integration", func(_ *testing.T, r *run, _ string) { r.cwd = "" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkout := cloned(t)
			r := worktree(t, checkout, c.base)
			dir := r.cwd
			started, base := git(t, dir, "rev-parse", "HEAD"), read(t, checkpoint.BaseFile(dir))
			write(t, filepath.Join(dir, "work.txt"), "in progress")
			if c.change != nil {
				c.change(t, r, checkout)
			}
			r.startFromBase(t.Context())
			if head := git(t, dir, "rev-parse", "HEAD"); head != started {
				t.Fatalf("the worktree moved from %s to %s", started, head)
			}
			if read(t, checkpoint.BaseFile(dir)) != base || read(t, filepath.Join(dir, "work.txt")) != "in progress" {
				t.Fatal("the base file or the work in the folder changed")
			}
		})
	}
}
