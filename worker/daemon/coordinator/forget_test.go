package coordinator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestForgetCloneRemovesOnlyThatProjectsClone(t *testing.T) {
	t.Parallel()
	clones := t.TempDir()
	for _, p := range []string{"p1", "p2"} {
		if err := os.MkdirAll(filepath.Join(clones, p, ".git"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	s := &Service{cfg: Config{Clones: clones}}
	s.ForgetClone("p1")
	s.ForgetClone("..")
	if _, err := os.Stat(filepath.Join(clones, "p1")); !os.IsNotExist(err) {
		t.Fatalf("p1's clone is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(clones, "p2", ".git")); err != nil {
		t.Fatalf("p2's clone went: %v", err)
	}
}
