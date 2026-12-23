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
	return inFolder(t, newRun(d, a))
}

// inFolder makes the folder a run's thread works in, as its start does before anything else.
func inFolder(t *testing.T, r *run) *run {
	t.Helper()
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
		name, base string
		origin     bool
	}{
		{"with no base branch", "", true},
		{"when origin has no such branch", "no-such-branch", true},
		{"when the checkout has no origin", "integration", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkout := cloned(t)
			r := worktree(t, checkout, c.base)
			started := git(t, r.cwd, "rev-parse", "HEAD")
			if !c.origin {
				git(t, checkout, "remote", "remove", "origin")
			}
			if err := r.startFromBase(t.Context()); err != nil {
				t.Fatal(err)
			}
			if head, base := git(t, r.cwd, "rev-parse", "HEAD"), read(t, checkpoint.BaseFile(r.cwd)); head != started || base != started+"\n" {
				t.Fatalf("the worktree went from %s to %s, its base file holds %q", started, head, base)
			}
		})
	}
}

// Only the run that makes a thread's worktree moves it to its base branch: a later one finds work in it.
func TestALaterRunLeavesTheWorktreeWhereItIs(t *testing.T) {
	t.Parallel()
	r := worktree(t, cloned(t), "")
	if err := r.startFromBase(t.Context()); err != nil {
		t.Fatal(err)
	}
	started := git(t, r.cwd, "rev-parse", "HEAD")
	write(t, filepath.Join(r.cwd, "work.txt"), "in progress")
	r.a.BaseBranch = "integration"
	later := inFolder(t, newRun(r.d, r.a))
	if err := later.startFromBase(t.Context()); err != nil {
		t.Fatal(err)
	}
	if head := git(t, later.cwd, "rev-parse", "HEAD"); head != started || read(t, filepath.Join(later.cwd, "work.txt")) != "in progress" {
		t.Fatalf("the worktree went from %s to %s, or its work is gone", started, head)
	}
}
