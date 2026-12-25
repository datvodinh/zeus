package gitclone

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=seed", "-c", "user.email=seed@example.com"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// A git that was stopped for good, by a power cut say, leaves the lock it held, or the worktree it was making. The clone is
// every later thread's, so it has to be fetched all the same; what is new, or a person's, is left alone.
func TestWhatAStoppedGitLeftDoesNotStopTheFetch(t *testing.T) {
	t.Parallel()
	cases := []struct {
		left, holds string
		age         time.Duration
		fetched     bool
	}{
		{"config.lock", "", 2 * time.Minute, true},
		{"packed-refs.lock", "", 2 * time.Minute, true},
		{"refs/remotes/origin/main.lock", "", 2 * time.Minute, true},
		{"config.lock", "", 0, false},
		{"refs/remotes/origin/main.lock", "", 0, false},
		{"index.lock", "", time.Hour, true},
		{"worktrees/wt/HEAD", strings.Repeat("0", 40) + "\n", 2 * time.Minute, true},
		{"worktrees/wt/HEAD", strings.Repeat("0", 40) + "\n", 0, false},
		{"worktrees/wt/commondir", "", 2 * time.Minute, true},
		{"worktrees/wt/commondir", "", 0, false},
	}
	for _, c := range cases {
		t.Run(c.left+" "+c.age.String(), func(t *testing.T) {
			t.Parallel()
			origin, dir := filepath.Join(t.TempDir(), "origin"), filepath.Join(t.TempDir(), "clone")
			git(t, ".", "init", "-q", "-b", "main", origin)
			git(t, origin, "commit", "-q", "--allow-empty", "-m", "one")
			git(t, origin, "branch", "old")
			if err := Keep(t.Context(), dir, origin, "u", "p"); err != nil {
				t.Fatal(err)
			}
			wt := filepath.Join(t.TempDir(), "wt")
			git(t, dir, "worktree", "add", "-q", "--lock", wt)
			git(t, origin, "commit", "-q", "--allow-empty", "-m", "two")
			git(t, origin, "branch", "-D", "old")

			left := filepath.Join(dir, ".git", c.left)
			if err := os.WriteFile(left, []byte(c.holds), 0o600); err != nil {
				t.Fatal(err)
			}
			at := time.Now().Add(-c.age)
			for _, p := range []string{left, filepath.Dir(left)} {
				if err := os.Chtimes(p, at, at); err != nil {
					t.Fatal(err)
				}
			}
			err := Keep(t.Context(), dir, origin, "u", "p")
			if got := git(t, dir, "log", "-1", "--format=%s", "origin/main") == "two"; got != c.fetched || (err == nil) != c.fetched {
				t.Errorf("fetched: %v (%v), want %v", got, err, c.fetched)
			}
			if _, err := os.Stat(left); strings.HasSuffix(c.left, ".lock") && (err == nil) != (c.age == 0 || c.left == "index.lock") {
				t.Errorf("the lock after it: %v", err)
			}
			if c.fetched {
				git(t, dir, "worktree", "add", "-q", filepath.Join(t.TempDir(), "next"))
			}
			if !strings.HasSuffix(c.left, "HEAD") && c.fetched { // that one was whole
				git(t, wt, "status")
			}
		})
	}
}
