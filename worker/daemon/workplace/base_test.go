package workplace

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

// worktree is the place of a thread on checkout, with its worktree made.
func worktree(t *testing.T, checkout, base string) *Place {
	t.Helper()
	d := &Places{log: slog.New(slog.DiscardHandler), cfg: Config{WorkDir: filepath.Join(t.TempDir(), "work"), Repos: fixed(map[string]string{"web": checkout})}}
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	a.BaseBranch = base
	return inFolder(t, d.Open(a, Stream{}))
}

// inFolder makes the folder its thread works in, as a start does before anything else.
func inFolder(t *testing.T, p *Place) *Place {
	t.Helper()
	if err := p.Folder(t.Context()); err != nil {
		t.Fatal(err)
	}
	return p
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
			p := worktree(t, checkout, c.base)
			started := git(t, p.cwd, "rev-parse", "HEAD")
			if !c.origin {
				git(t, checkout, "remote", "remove", "origin")
			}
			if err := p.FromBase(t.Context(), opened(t, p)); err != nil {
				t.Fatal(err)
			}
			if head, base := git(t, p.cwd, "rev-parse", "HEAD"), read(t, checkpoint.BaseFile(p.cwd)); head != started || base != started+"\n" {
				t.Fatalf("the worktree went from %s to %s, its base file holds %q", started, head, base)
			}
		})
	}
}

// Only the stay that makes a thread's worktree moves it to its base branch: a later one finds work in it.
func TestALaterStayLeavesTheWorktreeWhereItIs(t *testing.T) {
	t.Parallel()
	p := worktree(t, cloned(t), "")
	if err := p.FromBase(t.Context(), opened(t, p)); err != nil {
		t.Fatal(err)
	}
	started := git(t, p.cwd, "rev-parse", "HEAD")
	write(t, filepath.Join(p.cwd, "work.txt"), "in progress")
	p.a.BaseBranch = "integration"
	later := inFolder(t, p.d.Open(p.a, Stream{}))
	if err := later.FromBase(t.Context(), opened(t, later)); err != nil {
		t.Fatal(err)
	}
	if head := git(t, later.cwd, "rev-parse", "HEAD"); head != started || read(t, filepath.Join(later.cwd, "work.txt")) != "in progress" {
		t.Fatalf("the worktree went from %s to %s, or its work is gone", started, head)
	}
}
