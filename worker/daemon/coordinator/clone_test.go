package coordinator

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// origin is a repository with one commit on main.
func origin(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "origin")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q", "-b", "main")
	write(t, filepath.Join(dir, "README.md"), "# project\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "first")
	return dir
}

// credentialFor answers the project's credential request with cred, and counts the asks by project.
func credentialFor(cred func(project string) *pb.GitCredential) func(*pb.Request) (*pb.Response, error) {
	return func(r *pb.Request) (*pb.Response, error) {
		if g := r.GetGitCredentialGet(); g != nil {
			return &pb.Response{Result: &pb.Response_GitCredential{GitCredential: cred(g.Project)}}, nil
		}
		return nil, nil
	}
}

func TestKeepCloneClonesTheProjectsRepositoryThenFetchesIntoIt(t *testing.T) {
	t.Parallel()
	src := origin(t)
	conn, b := connect(t, credentialFor(func(string) *pb.GitCredential {
		return &pb.GitCredential{Url: src, Username: "x-access-token", Password: "tok-secret-value"}
	}))
	clones := filepath.Join(t.TempDir(), "repos")
	s := New(Config{Home: t.TempDir(), Clones: clones}, quiet())
	s.keepClone(context.Background(), conn.Call, "proj1")
	s.WaitClones()
	dir := filepath.Join(clones, "proj1")
	if b, err := os.ReadFile(filepath.Join(dir, "README.md")); err != nil || string(b) != "# project\n" {
		t.Fatalf("clone: %q, %v", b, err)
	}
	if got := b.all(); len(got) != 1 || got[0].GetGitCredentialGet().GetProject() != "proj1" {
		t.Fatalf("the broker was asked %v", got)
	}
	cfg, _ := os.ReadFile(filepath.Join(dir, ".git", "config"))
	if strings.Contains(string(cfg), "tok-secret-value") || strings.Contains(string(cfg), "extraheader") {
		t.Fatalf("the token is in the clone's config:\n%s", cfg)
	}
	es, _ := os.ReadDir(clones)
	if len(es) != 1 {
		t.Fatalf("left beside the clone: %v", es)
	}
	write(t, filepath.Join(src, "second.txt"), "more\n")
	git(t, src, "add", ".")
	git(t, src, "commit", "-q", "-m", "second")
	s.keepClone(context.Background(), conn.Call, "proj1")
	s.WaitClones()
	if got, want := git(t, dir, "rev-parse", "origin/main"), git(t, src, "rev-parse", "HEAD"); got != want {
		t.Fatalf("after the fetch origin/main is %s, want %s", got, want)
	}
}

func TestKeepCloneFollowsARepositoryThatMoved(t *testing.T) {
	t.Parallel()
	first, second := origin(t), origin(t)
	write(t, filepath.Join(second, "moved.txt"), "here\n")
	git(t, second, "add", ".")
	git(t, second, "commit", "-q", "-m", "moved")
	url := first
	conn, _ := connect(t, credentialFor(func(string) *pb.GitCredential { return &pb.GitCredential{Url: url, Password: "tok"} }))
	clones := t.TempDir()
	s := New(Config{Home: t.TempDir(), Clones: clones}, quiet())
	s.keepClone(context.Background(), conn.Call, "p")
	s.WaitClones()
	url = second
	s.keepClone(context.Background(), conn.Call, "p")
	s.WaitClones()
	dir := filepath.Join(clones, "p")
	if got := git(t, dir, "remote", "get-url", "origin"); got != second {
		t.Fatalf("origin is %q, want the new address", got)
	}
	if got, want := git(t, dir, "rev-parse", "origin/main"), git(t, second, "rev-parse", "HEAD"); got != want {
		t.Fatalf("origin/main is %s, want %s", got, want)
	}
}

func TestKeepCloneKeepsNothingWithoutACredential(t *testing.T) {
	t.Parallel()
	src := origin(t)
	creds := map[string]*pb.GitCredential{
		"no-url":      {Password: "tok"},
		"no-password": {Url: src},
		"none":        nil,
	}
	conn, b := connect(t, credentialFor(func(p string) *pb.GitCredential { return creds[p] }))
	clones := filepath.Join(t.TempDir(), "repos")
	s := New(Config{Home: t.TempDir(), Clones: clones}, quiet())
	for p := range creds {
		s.keepClone(context.Background(), conn.Call, p)
	}
	s.WaitClones()
	if len(b.all()) != len(creds) {
		t.Fatalf("the broker was asked %d times", len(b.all()))
	}
	if es, _ := os.ReadDir(clones); len(es) != 0 {
		t.Fatalf("cloned without a credential: %v", es)
	}
}

func TestKeepCloneRefusesAProjectNameThatIsNotAPlainFolder(t *testing.T) {
	t.Parallel()
	conn, b := connect(t, credentialFor(func(string) *pb.GitCredential { return &pb.GitCredential{Url: "/nowhere", Password: "tok"} }))
	clones := filepath.Join(t.TempDir(), "repos")
	s := New(Config{Home: t.TempDir(), Clones: clones}, quiet())
	for _, p := range []string{"", "..", ".", ".hidden", "a/b", "../up", "/abs", "a/"} {
		s.keepClone(context.Background(), conn.Call, p)
	}
	none := New(Config{Home: t.TempDir()}, quiet())
	none.keepClone(context.Background(), conn.Call, "proj1")
	s.WaitClones()
	none.WaitClones()
	if len(b.all()) != 0 {
		t.Fatalf("a credential was asked for: %v", b.all())
	}
	if _, err := os.Stat(clones); err == nil {
		t.Fatal("the clones folder was made")
	}
}

func TestACloneThatFailsLeavesNoFolderThatLooksWhole(t *testing.T) {
	t.Parallel()
	conn, _ := connect(t, credentialFor(func(string) *pb.GitCredential {
		return &pb.GitCredential{Url: filepath.Join(t.TempDir(), "no-such-repo"), Password: "tok"}
	}))
	clones := filepath.Join(t.TempDir(), "repos")
	s := New(Config{Home: t.TempDir(), Clones: clones}, quiet())
	if err := s.clone(context.Background(), conn.Call, "proj1"); err == nil {
		t.Fatal("cloned a repository that is not there")
	}
	if es, _ := os.ReadDir(clones); len(es) != 0 {
		t.Fatalf("left behind: %v", es)
	}
}

func TestCloneFailsWhenTheBrokerRefusesTheCredential(t *testing.T) {
	t.Parallel()
	conn, _ := connect(t, func(*pb.Request) (*pb.Response, error) { return nil, os.ErrPermission })
	s := New(Config{Home: t.TempDir(), Clones: t.TempDir()}, quiet())
	if err := s.clone(context.Background(), conn.Call, "proj1"); err == nil {
		t.Fatal("cloned without the broker's answer")
	}
}
