package coordinator

import (
	"context"
	"os"
	"path/filepath"
	"testing"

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
