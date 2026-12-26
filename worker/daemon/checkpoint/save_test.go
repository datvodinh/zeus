package checkpoint

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWIPCommitIsFlatOnTheBaseWhenTheBranchsOwnCommitsHoldASecret(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, file, content string
		flat                bool
	}{
		{"a clean commit keeps its history", "ok.go", "fine\n", false},
		{"a commit with a known value", "config.txt", "password hunter2-long-value\n", true},
		{"a commit of a file named as a secret", "deploy.pem", "x\n", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir, base := repo(t, map[string]string{"a.go": "one\n"})
			if err := writeBase(dir, base); err != nil {
				t.Fatal(err)
			}
			write(t, dir, c.file, c.content)
			head := commit(t, dir, "the thread's commit")
			wip, m, err := WIPCommit(dir, "t1", Scanner{Known: [][]byte{[]byte("hunter2-long-value")}})
			if err != nil {
				t.Fatal(err)
			}
			want := head
			if c.flat {
				want = base
			}
			if m.Flat != c.flat || gitRun(t, dir, "rev-parse", wip+"^") != want {
				t.Fatalf("flat=%v parent=%s, want flat=%v parent=%s", m.Flat, gitRun(t, dir, "rev-parse", wip+"^"), c.flat, want)
			}
			if c.flat {
				if tree := gitRun(t, dir, "ls-tree", "-r", "--name-only", wip); tree != "a.go" {
					t.Fatalf("the flat commit holds %q", tree)
				}
			}
		})
	}
}

// writing checks a file as a Scanner does after writing it anew: an agent writing the moment the commit is made.
type writing struct{ Scanner }

func (w writing) File(p, rel string) bool {
	_ = os.WriteFile(p, []byte("x=2\n"), 0o600)
	return w.Scanner.File(p, rel)
}

// Bug: a file named as a secret that was written again between staging and its removal made the checkpoint fail, as
// git refused to drop staged content that matched neither the file nor HEAD (TestNoSecretNamedFileIsInTheCommit...).
func TestWIPCommitLeavesOutASecretFileWrittenAgainAsItIsChecked(t *testing.T) {
	t.Parallel()
	dir, _ := repo(t, map[string]string{"README.md": "# web\n"})
	write(t, dir, ".env", "x=1\n")
	write(t, dir, "main.go", "package main\n")
	wip, m, err := wipCommit(dir, "t1", writing{})
	if err != nil {
		t.Fatal(err)
	}
	if tree := gitRun(t, dir, "ls-tree", "-r", "--name-only", wip); tree != "README.md\nmain.go" || !slices.Equal(m.Dropped, []string{".env"}) {
		t.Fatalf("the commit holds %q, dropped %v", tree, m.Dropped)
	}
}

func TestARebaseIsOnNoBranchUntilItIsOver(t *testing.T) {
	dir, seed := repo(t, map[string]string{"a.txt": "a"})
	write(t, dir, "a.txt", "theirs")
	theirs := commit(t, dir, "theirs")
	gitRun(t, dir, "checkout", "-q", "-b", "thread/t1", seed)
	write(t, dir, "a.txt", "ours")
	commit(t, dir, "ours")
	if !OnBranch(dir) {
		t.Error("it is on its branch")
	}
	if _, err := git(dir, who, "rebase", theirs); err == nil || OnBranch(dir) {
		t.Errorf("it is in the middle of a rebase (%v), and on a branch: %v", err, OnBranch(dir))
	}
	if gitRun(t, dir, "rebase", "--abort"); !OnBranch(dir) {
		t.Error("the rebase is over, and it is on no branch")
	}
}

func TestWIPCommitFailsOutsideARepository(t *testing.T) {
	t.Parallel()
	if _, _, err := WIPCommit(t.TempDir(), "t1", Scanner{}); err == nil {
		t.Fatal("no error")
	}
}

func TestSaveAndRestoreOfAPlainFolderCarryItsFilesWithoutSecrets(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "work")
	write(t, dir, "notes.txt", "hello")
	write(t, dir, "deep/er/data.json", "{}")
	write(t, dir, "empty.txt", "")
	write(t, dir, ".env", "TOKEN=1")
	write(t, dir, "sub/id_rsa", "key")
	write(t, dir, ".git/config", "not carried")
	var buf bytes.Buffer
	m, err := Save(dir, "t1", "", 7, Scanner{}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(m.Dropped)
	if m.Kind != "files" || !slices.Equal(m.Dropped, []string{".env", "sub/id_rsa"}) {
		t.Fatalf("meta %+v", m)
	}
	if got := names(t, buf.Bytes()); got[0] != "meta.json" {
		t.Fatalf("the archive starts with %q, not meta.json", got[0])
	}
	out := filepath.Join(t.TempDir(), "restored")
	write(t, out, "stale.txt", "from an earlier stay")
	got, err := Restore(bytes.NewReader(buf.Bytes()), out, "", "t1", "ck_1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != "files" || got.Line != 7 || m.Line != 7 || !slices.Equal(got.Dropped, m.Dropped) {
		t.Fatalf("restored meta %+v", got)
	}
	if read(t, out, "notes.txt") != "hello" || read(t, out, "deep/er/data.json") != "{}" || read(t, out, "empty.txt") != "" {
		t.Fatal("the files did not come back as they were")
	}
	for _, rel := range []string{".env", "sub/id_rsa", ".git/config", "stale.txt"} {
		if exists(out, rel) {
			t.Errorf("%s is in the restored folder", rel)
		}
	}
}

func TestSaveOfAMissingFolderFails(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if _, err := Save(filepath.Join(t.TempDir(), "missing"), "t1", "", 7, Scanner{}, &buf); err == nil {
		t.Fatal("no error")
	}
}
