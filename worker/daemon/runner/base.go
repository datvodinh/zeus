package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/utils/gitclone"
)

// baseTimeout bounds the fetch of a thread's base branch.
const baseTimeout = 2 * time.Minute

// cloneTimeout bounds making or fetching this computer's own clone of a thread's repository.
const cloneTimeout = 10 * time.Minute

// clonesDir is the folder under the work folder that holds this computer's own clones, one per repository.
const clonesDir = "repos"

// clonePath is where this computer keeps its own clone of repo (owner/name) under root, or "" when repo is not
// one: whatever a thread names, the folder is two levels under root.
func clonePath(root, repo string) string {
	owner, name, ok := strings.Cut(strings.ToLower(strings.TrimSuffix(strings.Trim(repo, "/"), ".git")), "/")
	if !ok || !plainName(owner) || !plainName(name) || strings.HasPrefix(owner, ".") || strings.HasPrefix(name, ".") {
		return ""
	}
	return filepath.Join(root, owner, name)
}

// source is the checkout a thread's worktree comes from and the commit it starts on ("" for HEAD): the -repo one,
// else this computer's own clone, made or fetched with the run's read token. "" with no repository or no remote
// for it (no GitHub App): the thread works in a plain folder.
func (r *run) source(ctx context.Context) (string, string, error) {
	repo := r.a.Thread.GetNeeds().GetRepo()
	if repo == "" {
		return "", "", nil
	}
	if src, ok := r.d.cfg.Repos[repo]; ok {
		return src, "", nil
	}
	dir := clonePath(filepath.Join(r.d.cfg.WorkDir, clonesDir), repo)
	if dir == "" {
		return "", "", fmt.Errorf("the thread's repository %q is not owner/name", repo)
	}
	res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &pb.GitCredentialGet{Run: r.id, Path: repo}}})
	if err != nil {
		return "", "", fmt.Errorf("no credential to clone %s: %w", repo, err)
	}
	c := res.GetGitCredential()
	_, statErr := os.Stat(filepath.Join(dir, ".git"))
	had := statErr == nil
	if c.GetUrl() == "" || c.GetPassword() == "" {
		if !had {
			r.d.log.Warn("the broker gave no remote for the thread's repository: it works in a plain folder", "run", r.id, "repo", repo)
			return "", "", nil
		}
	} else {
		lock, _ := r.d.clones.LoadOrStore(dir, &sync.Mutex{})
		lock.(*sync.Mutex).Lock()
		cctx, cancel := context.WithTimeout(ctx, cloneTimeout)
		err := gitclone.Keep(cctx, dir, c.Url, c.Username, c.Password, "--no-checkout")
		cancel()
		lock.(*sync.Mutex).Unlock()
		switch {
		case err != nil && !had:
			return "", "", fmt.Errorf("could not clone %s: %w", repo, err)
		case err != nil:
			r.d.log.Warn("the thread's repository was not fetched; it starts from the clone this computer has", "run", r.id, "repo", repo, "err", err)
		}
	}
	// A clone made without a checkout keeps the default branch it was made on as HEAD; origin's moves with each fetch.
	if exec.Command("git", "-C", dir, "rev-parse", "-q", "--verify", "origin/HEAD").Run() == nil {
		return dir, "origin/HEAD", nil
	}
	return dir, "", nil
}

// startFromBase moves a thread's new worktree to the head of its base branch, fetched from origin with the run's own
// credentials through this daemon, and says it is whole. A checkout with no origin, or an origin without the branch,
// keeps the HEAD it started on.
func (r *run) startFromBase(ctx context.Context) error {
	if r.making == nil {
		return nil
	}
	if branch := r.a.GetBaseBranch(); branch != "" {
		if err := r.moveToBase(ctx, branch); err != nil {
			return err
		}
	}
	head, err := exec.Command("git", "-C", r.cwd, "rev-parse", "HEAD").Output()
	if err != nil {
		return fmt.Errorf("the thread's folder has no commit to start from: %w", err)
	}
	return r.making.Done(string(head), "")
}

func (r *run) moveToBase(ctx context.Context, branch string) error {
	ctx, cancel := context.WithTimeout(ctx, baseTimeout)
	defer cancel()
	var proxy map[string]string
	if r.egress != nil {
		proxy = r.egress.Env()
	}
	r.mu.Lock()
	env := baseEnv(os.Environ(), r.env, proxy)
	r.mu.Unlock()
	git := func(args ...string) (string, error) {
		cmd := r.making.Command(ctx, r.cwd, args...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	if out, err := git("fetch", "-q", "origin", branch); err != nil {
		r.d.log.Info("base branch not fetched; the thread starts from the checkout", "run", r.id, "branch", branch, "why", out)
		return nil
	}
	if out, err := git("reset", "-q", "--hard", "FETCH_HEAD"); err != nil {
		return fmt.Errorf("the thread's folder could not start from %s: %s", branch, out)
	}
	return nil
}

// baseEnv is the environment of the fetch: this computer's, then the run's, then the run's proxy as this computer
// reaches it. A run in a network namespace points at the bridge, which exists only inside the namespace.
func baseEnv(host []string, run, proxy map[string]string) []string {
	env := slices.Clone(host)
	for k, v := range run {
		env = append(env, k+"="+v)
	}
	for k, v := range proxy {
		env = append(env, k+"="+v)
	}
	return env
}
