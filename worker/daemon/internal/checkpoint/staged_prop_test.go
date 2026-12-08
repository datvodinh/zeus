package checkpoint

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Bug: a thread's changes, read while the agent was writing files, could include a file that holds secrets (.env)
// with its contents. The files to check were listed before the work folder was staged, so a file written between
// the two was staged without being checked (found by forge TestThreadChanges with the project on its computer).
// Property: whatever files appear while the commit is made, and whenever, no file whose name says it holds secrets
// is in the commit.
func TestNoSecretNamedFileIsInTheCommitWhateverIsWrittenMeanwhile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "work")
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# web\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "seed")
	n := 0
	rapid.Check(t, func(t *rapid.T) {
		n++
		names := rapid.SliceOfN(rapid.SampledFrom([]string{".env", ".env.local", "id_rsa", "deploy.pem", "secrets.yaml", "notes.txt", "main.go"}), 1, 6).Draw(t, "names")
		gap := time.Duration(rapid.IntRange(0, 2000).Draw(t, "gap")) * time.Microsecond
		sub := fmt.Sprintf("d%d", n)
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
			t.Fatal(err)
		}
		stop, done := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			for i := range 40 {
				select {
				case <-stop:
					return
				case <-time.After(gap):
				}
				name := filepath.Join(dir, sub, strconv.Itoa(i), names[i%len(names)])
				_ = os.MkdirAll(filepath.Dir(name), 0o700)
				_ = os.WriteFile(name, []byte("x=1\n"), 0o600)
			}
		}()
		{
			wip, _, err := WIPCommit(dir, "th_prop", Scanner{})
			if err != nil {
				close(stop)
				<-done
				t.Fatalf("commit: %v", err)
			}
			tree, err := git(dir, nil, "ls-tree", "-r", "--name-only", wip)
			if err != nil {
				close(stop)
				<-done
				t.Fatalf("tree: %v", err)
			}
			for rel := range strings.SplitSeq(tree, "\n") {
				if rel != "" && NameSecret(rel) {
					close(stop)
					<-done
					t.Fatalf("%s is in the commit", rel)
				}
			}
		}
		close(stop)
		<-done
		_ = os.RemoveAll(filepath.Join(dir, sub))
	})
}
