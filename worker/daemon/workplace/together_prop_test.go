package workplace

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
)

// Bug: of the threads that started in one moment on a computer some failed with "could not lock config file", and some
// started from old work, as a git gives up at once when another one changes the same checkout. Property: however many
// start together, and whoever else makes worktrees there meanwhile, each has one at the head of its base branch.
func TestThreadsThatStartTogetherAllStartFromTheirBaseBranch(t *testing.T) {
	t.Parallel()
	origin := gitRepo(t)
	checkout := filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "clone", "-q", origin, checkout)
	b := remoteAt(origin)
	b.HTTP = http.NotFoundHandler()
	places := newPlaces(t, b, Config{Repos: fixed(map[string]string{"acme/named": checkout})})
	places.log = slog.New(slog.NewTextHandler(t.Output(), nil))
	threads := 0
	var others sync.WaitGroup
	ctx, enough := context.WithCancel(t.Context())
	defer others.Wait()
	defer enough()
	others.Go(func() {
		for dir := filepath.Join(t.TempDir(), "other"); ctx.Err() == nil; {
			_ = exec.Command("git", "-C", checkout, "worktree", "add", "-q", "--detach", dir).Run()
			_ = exec.Command("git", "-C", checkout, "worktree", "remove", "--force", dir).Run()
		}
	})
	rapid.Check(t, func(rt *rapid.T) {
		repo := rapid.SampledFrom([]string{"acme/named", "acme/web"}).Draw(rt, "repository")
		head := commit(t, origin, fmt.Sprintf("c%d", threads))
		starts := make([]string, rapid.IntRange(2, 5).Draw(rt, "threads"))
		var all sync.WaitGroup
		for k := range starts {
			threads++
			a := assigned(fmt.Sprintf("r%d", threads), "codex")
			a.Thread.Needs, a.BaseBranch = &pb.Needs{Repo: repo}, "main"
			all.Go(func() { starts[k] = startOf(t, places.Open(a, Stream{})) })
		}
		all.Wait()
		for k, at := range starts {
			if at != head {
				rt.Errorf("thread %d of %d starts from %q, want %s", k+1, len(starts), at, head)
			}
		}
	})
}

// startOf is the commit that a new place is ready at, or why it is not.
func startOf(t *testing.T, p *Place) string {
	defer p.Close()
	if err := p.folder(t.Context()); err != nil {
		return err.Error()
	}
	var d *doors.Doors
	if p.Behind() {
		d = opened(t, p)
	}
	if err := p.FromBase(t.Context(), d); err != nil {
		return err.Error()
	}
	at, err := p.git("rev-parse", "HEAD")
	if err != nil {
		return err.Error()
	}
	return at
}
