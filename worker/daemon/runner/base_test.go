package runner

import (
	"context"
	"log/slog"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/egress"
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

// A run in a network namespace has its proxy at the bridge address, which exists only inside the namespace. The
// fetch runs on this computer, so it goes through the run's proxy at the address the computer reaches.
func TestTheBaseBranchIsFetchedThroughTheRunsProxyOnThisComputer(t *testing.T) {
	t.Parallel()
	checkout, ahead := cloned(t)
	served := t.TempDir()
	git(t, checkout, "clone", "-q", "--bare", git(t, checkout, "remote", "get-url", "origin"), filepath.Join(served, "web.git"))
	backend := filepath.Join(git(t, "", "--exec-path"), "git-http-backend")
	origin := httptest.NewServer(&cgi.Handler{Path: backend, Env: []string{"GIT_PROJECT_ROOT=" + served, "GIT_HTTP_EXPORT_ALL=1"}})
	t.Cleanup(origin.Close)
	git(t, checkout, "remote", "set-url", "origin", strings.Replace(origin.URL, "127.0.0.1", "localhost", 1)+"/web.git")

	r := worktree(t, checkout, "integration")
	var mu sync.Mutex
	var asked []string
	p, err := egress.Start(func(_ context.Context, host string) (bool, string) {
		mu.Lock()
		defer mu.Unlock()
		asked = append(asked, host)
		return true, ""
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	r.egress = p
	r.env = egress.EnvFor("http://" + bridgeAddr)
	r.startFromBase(t.Context())
	if head := git(t, r.cwd, "rev-parse", "HEAD"); head != ahead {
		t.Fatalf("the worktree is at %s, want the head of integration on origin %s", head, ahead)
	}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Contains(asked, "localhost") {
		t.Fatalf("the fetch did not go through the run's proxy: it asked for %v", asked)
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
