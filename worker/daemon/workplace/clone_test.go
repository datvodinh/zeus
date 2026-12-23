package workplace

import (
	"path/filepath"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
)

// remoteAt is a broker that answers a run's clone request with remote, and nothing for any other credential.
func remoteAt(remote string) *linktest.Broker {
	return &linktest.Broker{Answer: func(req *pb.Request) (*pb.Response, error) {
		if g := req.GetGitCredentialGet(); g != nil && g.Host == "" && remote != "" {
			c := &pb.GitCredential{Username: "x-access-token", Password: "read-token", Url: remote}
			return &pb.Response{Ok: true, Result: &pb.Response_GitCredential{GitCredential: c}}, nil
		}
		return &pb.Response{Ok: true, Result: &pb.Response_GitCredential{GitCredential: &pb.GitCredential{}}}, nil
	}}
}

// commit adds a commit to the repository in dir and returns it.
func commit(t *testing.T, dir, line string) string {
	t.Helper()
	write(t, filepath.Join(dir, line+".txt"), line)
	git(t, dir, "add", ".")
	git(t, dir, "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", line)
	return git(t, dir, "rev-parse", "HEAD")
}

// A computer paired with no -repo still gives a thread in a repository a worktree of it: its own clone, made with
// the run's credential and fetched for each new thread, so a later thread starts from what origin has then.
func TestAThreadInARepositoryThisComputerHasNoCheckoutOfWorksInItsOwnClone(t *testing.T) {
	t.Parallel()
	origin := gitRepo(t)
	b := remoteAt(origin)
	d := newPlaces(t, b, Config{})
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "Acme/Web"}
	p := d.Open(a, Stream{})
	dir, err := p.workdir(t.Context())
	if err != nil || dir != filepath.Join(d.cfg.WorkDir, "th_r1") || p.making == nil {
		t.Fatalf("workdir = %q, %v, new %v", dir, err, p.making != nil)
	}
	if want := filepath.Join(d.cfg.WorkDir, "repos", "acme", "web"); p.src != want {
		t.Fatalf("the worktree came from %q, want this computer's clone %q", p.src, want)
	}
	if got := git(t, dir, "rev-parse", "--abbrev-ref", "HEAD"); got != "thread/th_r1" {
		t.Fatalf("the worktree is on %q", got)
	}
	if got := git(t, dir, "rev-parse", "HEAD"); got != git(t, origin, "rev-parse", "HEAD") {
		t.Fatalf("the worktree starts on %s, want origin's head", got)
	}
	asked := b.Await(t, "the clone's credential", func(req *pb.Request) bool { return req.GetGitCredentialGet() != nil }).GetGitCredentialGet()
	if asked.Run != "r1" || asked.Path != "Acme/Web" || asked.Host != "" || asked.Protocol != "" {
		t.Fatalf("the credential asked: %v", asked)
	}
	if cfg := git(t, p.src, "config", "--list", "--local"); strings.Contains(cfg, "read-token") || strings.Contains(cfg, "extraheader") {
		t.Fatalf("the clone's config keeps the token:\n%s", cfg)
	}

	moved := commit(t, origin, "later")
	b2 := assigned("r2", "codex")
	b2.Thread.Needs = &pb.Needs{Repo: "acme/web"}
	dir2, err := d.Open(b2, Stream{}).workdir(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir2, "rev-parse", "HEAD"); got != moved {
		t.Fatalf("a later thread starts on %s, want origin's new head %s", got, moved)
	}
}

// A clone that cannot be made fails the run with why, rather than starting the agent in an empty folder. A broker
// with no remote for the repository (an older project side, or no GitHub App) leaves the plain folder.
func TestAThreadWhoseRepositoryCannotBeClonedSaysWhy(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, remote, repo, want string
	}{
		{"the remote refuses", filepath.Join(t.TempDir(), "missing"), "acme/web", "could not clone acme/web: "},
		{"a name that is not owner/name", "", "../../etc", `the thread's repository "../../etc" is not owner/name`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a := assigned("r1", "codex")
			a.Thread.Needs = &pb.Needs{Repo: c.repo}
			dir, err := newPlaces(t, remoteAt(c.remote), Config{}).Open(a, Stream{}).workdir(t.Context())
			if err == nil || !strings.HasPrefix(err.Error(), c.want) {
				t.Fatalf("workdir = %q, %v, want %q", dir, err, c.want)
			}
		})
	}
	t.Run("no remote", func(t *testing.T) {
		t.Parallel()
		a := assigned("r1", "codex")
		a.Thread.Needs = &pb.Needs{Repo: "acme/web"}
		p := newPlaces(t, remoteAt(""), Config{}).Open(a, Stream{})
		dir, err := p.workdir(t.Context())
		if err != nil || p.src != "" || p.making != nil || dir != filepath.Join(p.d.cfg.WorkDir, "th_r1") {
			t.Fatalf("workdir = %q, %v, src %q", dir, err, p.src)
		}
	})
}

// A clone this computer has already keeps serving when a later fetch fails: the thread starts from what it has.
func TestAThreadStartsFromTheCloneThisComputerHasWhenTheFetchFails(t *testing.T) {
	t.Parallel()
	origin := gitRepo(t)
	b := remoteAt(origin)
	d := newPlaces(t, b, Config{})
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "acme/web"}
	if _, err := d.Open(a, Stream{}).workdir(t.Context()); err != nil {
		t.Fatal(err)
	}
	head := git(t, origin, "rev-parse", "HEAD")
	b.Answers(remoteAt(filepath.Join(t.TempDir(), "gone")).Answer)
	two := assigned("r2", "codex")
	two.Thread.Needs = &pb.Needs{Repo: "acme/web"}
	dir, err := d.Open(two, Stream{}).workdir(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir, "rev-parse", "HEAD"); got != head {
		t.Fatalf("the thread starts on %s, want the clone's %s", got, head)
	}
}
