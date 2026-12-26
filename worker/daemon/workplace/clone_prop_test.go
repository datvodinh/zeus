package workplace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a computer paired without -repo ran every thread in its project's repository in an empty folder, though
// the project and the thread both named the repository. Property: whatever checkouts the computer names, a thread
// in a repository the broker gives a remote for works in a worktree of it on the thread's branch, at origin's head.
func TestAThreadInARepositoryAlwaysWorksInACheckoutOfIt(t *testing.T) {
	t.Parallel()
	origin := gitRepo(t)
	head := git(t, origin, "rev-parse", "HEAD")
	checkout := filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "clone", "-q", origin, checkout)
	computers := map[[2]bool]*Places{}
	for _, own := range []bool{false, true} {
		for _, other := range []bool{false, true} {
			repos := map[string]string{}
			if own {
				repos["acme/web"] = checkout
			}
			if other {
				repos["acme/docs"] = t.TempDir()
			}
			computers[[2]bool{own, other}] = newPlaces(t, remoteAt(origin), Config{Repos: fixed(repos)})
		}
	}
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		d := computers[[2]bool{rapid.Bool().Draw(rt, "-repo acme/web"), rapid.Bool().Draw(rt, "-repo acme/docs")}]
		n++
		a := assigned(fmt.Sprintf("r%d", n), "codex")
		a.Thread.Needs = &pb.Needs{Repo: rapid.SampledFrom([]string{"acme/web", "Acme/Web", "acme/web.git", "/acme/web/"}).Draw(rt, "repo")}
		p := d.Open(a, Stream{})
		defer p.Close()
		dir, err := p.workdir(t.Context())
		if err != nil {
			rt.Fatalf("workdir: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			rt.Fatalf("%s is not a git checkout", dir)
		}
		if got := git(t, dir, "rev-parse", "--abbrev-ref", "HEAD"); got != "thread/"+a.Thread.Id {
			rt.Fatalf("the worktree is on %q", got)
		}
		if got := git(t, dir, "rev-parse", "HEAD"); got != head {
			rt.Fatalf("the worktree starts on %s, want origin's head %s", got, head)
		}
	})
}

// Whatever a thread names as its repository, this computer's clone of it is two folders under the clones' root,
// or there is none.
func TestAClonesFolderNeverLeavesTheClonesRoot(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "repos")
	part := rapid.StringMatching(`[A-Za-z0-9._\-/\\]{0,12}`)
	rapid.Check(t, func(rt *rapid.T) {
		repo := part.Draw(rt, "owner") + rapid.SampledFrom([]string{"/", "", "//", "/../"}).Draw(rt, "sep") + part.Draw(rt, "name")
		dir := clonePath(root, repo)
		if dir == "" {
			return
		}
		owner := filepath.Dir(dir)
		if filepath.Dir(owner) != root || strings.HasPrefix(filepath.Base(owner), ".") || strings.HasPrefix(filepath.Base(dir), ".") {
			rt.Fatalf("clonePath(%q) = %q, not two folders under %q", repo, dir, root)
		}
	})
}
