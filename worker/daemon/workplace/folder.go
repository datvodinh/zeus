package workplace

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/doors"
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

// folder makes ready what the agent works in: a git worktree of the named repo per thread, or a plain folder per
// thread. A new worktree is whole after FromBase, and the project's files are there after SyncDown.
func (p *Place) folder(ctx context.Context) (err error) {
	if p.cwd, err = p.workdir(ctx); err != nil {
		return err
	}
	if p.files == nil {
		p.files = p.projectFiles()
	}
	return nil
}

// workdir: a thread that comes from another computer gets its work restored from the checkpoint first, unless an earlier
// stay did that here: the work since then is in no checkpoint yet.
func (p *Place) workdir(ctx context.Context) (string, error) {
	base := filepath.Join(p.d.cfg.WorkDir, p.a.Thread.Id)
	src, start, err := p.source(ctx)
	if err != nil {
		return "", err
	}
	p.src = src
	hasRepo := src != ""
	if hasRepo {
		if _, err := os.Stat(filepath.Join(src, ".git")); err != nil {
			return src, nil //nolint:nilerr // not a git checkout: work in the folder itself
		}
	}
	if ck := p.a.Checkpoint; ck != nil && !p.script() && !checkpoint.Holds(base, ck.Id) {
		_ = os.MkdirAll(filepath.Dir(base), 0o700)
		p.restoreErr, err = p.restore(ctx, base, start)
		if err != nil {
			return "", err
		}
		keepArtifactsOut(base)
		return base, nil
	}
	if !hasRepo {
		return base, os.MkdirAll(base, 0o700)
	}
	p.making, err = checkpoint.Make(base, src, p.a.Thread.Id, start)
	if err != nil {
		return "", err
	}
	keepArtifactsOut(base)
	return base, nil
}

// source is the checkout a thread's worktree comes from and the commit it starts on ("" for HEAD): the -repo one,
// else this computer's own clone, made or fetched with the stay's read token. "" with no repository or no remote
// for it (no GitHub App): the thread works in a plain folder.
func (p *Place) source(ctx context.Context) (string, string, error) {
	began := time.Now()
	repo := p.a.Thread.GetNeeds().GetRepo()
	if repo == "" {
		return "", "", nil
	}
	if src, ok := p.d.repos()[repo]; ok {
		return src, "", nil
	}
	dir := clonePath(filepath.Join(p.d.cfg.WorkDir, clonesDir), repo)
	if dir == "" {
		return "", "", fmt.Errorf("the thread's repository %q is not owner/name", repo)
	}
	res, err := p.d.call(ctx, &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &pb.GitCredentialGet{Run: p.id, Path: repo}}})
	if err != nil {
		return "", "", fmt.Errorf("no credential to clone %s: %w", repo, err)
	}
	c, fetched := res.GetGitCredential(), false
	if c.GetUrl() != "" && c.GetPassword() != "" {
		clone, _ := p.d.clones.LoadOrStore(dir, gitclone.NewShared())
		err = clone.(*gitclone.Shared).Fresh(ctx, began, func() error {
			ctx, cancel := context.WithTimeout(ctx, cloneTimeout)
			defer cancel()
			return gitclone.Keep(ctx, dir, c.Url, c.Username, c.Password, "--no-checkout")
		})
		fetched = err == nil
	}
	switch made := exists(filepath.Join(dir, ".git")); {
	case ctx.Err() != nil:
		return "", "", ctx.Err()
	case !made && err != nil:
		return "", "", fmt.Errorf("could not clone %s: %w", repo, err)
	case !made:
		p.d.log.Warn("the broker gave no remote for the thread's repository: it works in a plain folder", "run", p.id, "repo", repo)
		return "", "", nil
	case err != nil:
		p.d.log.Warn("the thread's repository was not fetched; it starts from the clone this computer has", "run", p.id, "repo", repo, "err", err)
	}
	has := func(ref string) bool {
		_, err := gitclone.Run(func() *exec.Cmd {
			return exec.Command("git", "-C", dir, "rev-parse", "-q", "--verify", "refs/remotes/"+ref)
		})
		return err == nil
	}
	if base := "origin/" + p.a.GetBaseBranch(); fetched && p.a.GetBaseBranch() != "" && has(base) {
		p.based = true
		return dir, base, nil
	}
	// A clone made without a checkout keeps the default branch it was made on as HEAD; origin's moves with each fetch.
	if has("origin/HEAD") {
		return dir, "origin/HEAD", nil
	}
	return dir, "", nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Behind says that the folder is still to be moved to its base branch, for which FromBase needs doors.
func (p *Place) Behind() bool { return p.making != nil && !p.based && p.a.GetBaseBranch() != "" }

// FromBase moves a thread's new worktree to the head of its base branch, fetched from origin with the agent's own
// credentials through its doors, unless it started there, and says it is whole. A checkout with no origin, or an origin
// without the branch, keeps the HEAD it started on.
func (p *Place) FromBase(ctx context.Context, d *doors.Doors) error {
	if p.making == nil {
		return nil
	}
	defer p.making.Leave()
	if p.Behind() {
		if err := p.moveToBase(ctx, p.a.GetBaseBranch(), d); err != nil {
			return err
		}
	}
	head, err := p.git("rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("the thread's folder has no commit to start from: %w", err)
	}
	return p.making.Done(head, "")
}

// git gives what a git in the agent's folder prints.
func (p *Place) git(args ...string) (string, error) {
	return gitclone.Run(func() *exec.Cmd { return exec.Command("git", append([]string{"-C", p.cwd}, args...)...) })
}

func (p *Place) moveToBase(ctx context.Context, branch string, d *doors.Doors) error {
	ctx, cancel := context.WithTimeout(ctx, baseTimeout)
	defer cancel()
	env := baseEnv(os.Environ(), d.Env(), d.Proxy())
	git := func(args ...string) error {
		_, err := gitclone.Run(func() *exec.Cmd {
			cmd := p.making.Command(ctx, p.cwd, args...)
			cmd.Env = env
			return cmd
		})
		return err
	}
	if err := git("fetch", "-q", "origin", branch); err != nil {
		p.d.log.Info("base branch not fetched; the thread starts from the checkout", "run", p.id, "branch", branch, "why", err)
		return nil
	}
	if err := git("reset", "-q", "--hard", "FETCH_HEAD"); err != nil {
		return fmt.Errorf("the thread's folder could not start from %s: %w", branch, err)
	}
	return nil
}

// baseEnv is the environment of the fetch: this computer's, then the agent's, then the agent's proxy as this computer
// reaches it. An agent in a network namespace points at the bridge, which exists only inside the namespace.
func baseEnv(host []string, agent, proxy map[string]string) []string {
	env := slices.Clone(host)
	for k, v := range agent {
		env = append(env, k+"="+v)
	}
	for k, v := range proxy {
		env = append(env, k+"="+v)
	}
	return env
}
