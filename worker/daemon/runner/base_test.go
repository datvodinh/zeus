package runner

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
)

// cloned is a checkout of a new origin whose branch integration is one commit ahead of main; it returns the
// checkout and that commit.
func cloned(t *testing.T) (checkout, ahead string) {
	t.Helper()
	origin := gitRepo(t)
	checkout = filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "clone", "-q", origin, checkout)
	git(t, origin, "checkout", "-q", "-b", "integration")
	write(t, filepath.Join(origin, "merged.txt"), "merged work")
	git(t, origin, "add", ".")
	git(t, origin, "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "merged")
	ahead = git(t, origin, "rev-parse", "HEAD")
	git(t, origin, "checkout", "-q", "main")
	return checkout, ahead
}

// worktree is a run of a thread on checkout with its worktree made.
func worktree(t *testing.T, checkout, base string) *run {
	t.Helper()
	d := &Runner{runs: map[string]*run{}, log: slog.New(slog.DiscardHandler), cfg: Config{WorkDir: filepath.Join(t.TempDir(), "work"), Repos: map[string]string{"web": checkout}}}
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	a.BaseBranch = base
	r := newRun(d, a)
	dir, err := r.workdir()
	if err != nil {
		t.Fatal(err)
	}
	r.cwd = dir
	return r
}

func TestANewWorktreeStartsAtTheHeadOfItsBaseBranchOnOrigin(t *testing.T) {
	t.Parallel()
	checkout, ahead := cloned(t)
	r := worktree(t, checkout, "integration")
	r.startFromBase(t.Context())
	if head := git(t, r.cwd, "rev-parse", "HEAD"); head != ahead {
		t.Fatalf("the worktree is at %s, want the head of integration on origin %s", head, ahead)
	}
	if got := git(t, r.cwd, "rev-parse", "--abbrev-ref", "HEAD"); got != "thread/th_r1" {
		t.Fatalf("the worktree moved to branch %q", got)
	}
	if read(t, filepath.Join(r.cwd, "merged.txt")) != "merged work" {
		t.Fatal("the worktree does not hold what the base branch holds")
	}
	if base := strings.TrimSpace(read(t, checkpoint.BaseFile(r.cwd))); base != ahead {
		t.Fatalf("the base file holds %q, want %q: a checkpoint carries only what came after it", base, ahead)
	}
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
			checkout, _ := cloned(t)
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

func TestTheBaseBranchIsFetchedWithTheRunsOwnGitSettings(t *testing.T) {
	t.Parallel()
	checkout, _ := cloned(t)
	r := worktree(t, checkout, "integration")
	started := git(t, r.cwd, "rev-parse", "HEAD")
	empty := filepath.Join(t.TempDir(), "nowhere")
	if err := os.MkdirAll(empty, 0o700); err != nil {
		t.Fatal(err)
	}
	r.env = map[string]string{"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "url." + empty + ".insteadOf", "GIT_CONFIG_VALUE_0": git(t, checkout, "remote", "get-url", "origin")}
	r.startFromBase(t.Context())
	if head := git(t, r.cwd, "rev-parse", "HEAD"); head != started {
		t.Fatalf("the fetch ignored the run's git settings: the worktree moved to %s", head)
	}
}
