package kit

import (
	"os"
	"path/filepath"
	"testing"
)

// Origin makes a bare repo with one commit on main (README.md, and .gitignore for build/) and clones of it.
func Origin(t *testing.T, clones ...string) (string, map[string]string) {
	t.Helper()
	root := t.TempDir()
	bare := filepath.Join(root, "web.git")
	GitRun(t, "", "init", "-q", "--bare", "-b", "main", bare)
	seed := filepath.Join(root, "seed")
	GitRun(t, "", "clone", "-q", bare, seed)
	if err := os.WriteFile(filepath.Join(seed, "README.md"), []byte("web\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seed, ".gitignore"), []byte("build/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	GitRun(t, seed, "add", ".")
	GitRun(t, seed, "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "First")
	GitRun(t, seed, "push", "-q", "origin", "main")
	out := map[string]string{}
	for _, c := range clones {
		out[c] = filepath.Join(root, c)
		GitRun(t, "", "clone", "-q", bare, out[c])
	}
	return bare, out
}
