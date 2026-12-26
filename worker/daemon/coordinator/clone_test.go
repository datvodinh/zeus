package coordinator

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// credentialFor answers the project's credential request with cred, and counts the asks by project.
func credentialFor(cred func(project string) *pb.GitCredential) func(*pb.Request) (*pb.Response, error) {
	return func(r *pb.Request) (*pb.Response, error) {
		if g := r.GetGitCredentialGet(); g != nil {
			return &pb.Response{Result: &pb.Response_GitCredential{GitCredential: cred(g.Project)}}, nil
		}
		return nil, nil
	}
}

func TestKeepCloneRefusesAProjectNameThatIsNotAPlainFolder(t *testing.T) {
	t.Parallel()
	l, b := connect(t, credentialFor(func(string) *pb.GitCredential { return &pb.GitCredential{Url: "/nowhere", Password: "tok"} }))
	clones := filepath.Join(t.TempDir(), "repos")
	s := New(Config{Home: t.TempDir(), Clones: clones}, quiet(), l)
	for _, p := range []string{"", "..", ".", ".hidden", "a/b", "../up", "/abs", "a/"} {
		s.KeepClone(p, time.Now())
	}
	none := New(Config{Home: t.TempDir()}, quiet(), l)
	none.KeepClone("proj1", time.Now())
	s.Wait()
	none.Wait()
	if len(b.all()) != 0 {
		t.Fatalf("a credential was asked for: %v", b.all())
	}
	if _, err := os.Stat(clones); err == nil {
		t.Fatal("the clones folder was made")
	}
}

func TestForgetCloneRemovesOnlyThatProjectsClone(t *testing.T) {
	t.Parallel()
	clones := t.TempDir()
	for _, p := range []string{"p1", "p2"} {
		if err := os.MkdirAll(filepath.Join(clones, p, ".git"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	s := New(Config{Clones: clones}, quiet(), nil)
	s.ForgetClone("p1")
	s.ForgetClone("..")
	if _, err := os.Stat(filepath.Join(clones, "p1")); !os.IsNotExist(err) {
		t.Fatalf("p1's clone is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(clones, "p2", ".git")); err != nil {
		t.Fatalf("p2's clone went: %v", err)
	}
}
