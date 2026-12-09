package checkpoint

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBaseFileIsBesideTheWorktree(t *testing.T) {
	t.Parallel()
	if got := BaseFile("/work/t1"); got != "/work/t1.base" {
		t.Fatalf("BaseFile = %q", got)
	}
}

func TestWIPCommitHoldsTheWorkWithoutTouchingTheBranchIndexOrFiles(t *testing.T) {
	t.Parallel()
	dir, head := repo(t, map[string]string{"a.go": "one\n", ".gitignore": "ignored/\n"})
	write(t, dir, "a.go", "two\n")
	write(t, dir, "new.go", "new\n")
	write(t, dir, "ignored/cache", "c\n")
	write(t, dir, ".env", "TOKEN=1\n")
	write(t, dir, "config.txt", "password hunter2-long-value\n")
	before := gitRun(t, dir, "status", "--porcelain")
	wip, m, err := WIPCommit(dir, "t1", Scanner{Known: [][]byte{[]byte("hunter2-long-value")}})
	if err != nil {
		t.Fatal(err)
	}
	if m.Kind != "git" || m.Branch != "thread/t1" || m.Base != head || m.WIP != wip || m.Flat {
		t.Fatalf("meta %+v", m)
	}
	slices.Sort(m.Dropped)
	if !slices.Equal(m.Dropped, []string{".env", "config.txt"}) {
		t.Fatalf("dropped %v, want the file named as a secret and the one holding a known value", m.Dropped)
	}
	tree := strings.Split(gitRun(t, dir, "ls-tree", "-r", "--name-only", wip), "\n")
	if !slices.Equal(tree, []string{".gitignore", "a.go", "new.go"}) {
		t.Fatalf("the commit holds %v", tree)
	}
	if got := gitRun(t, dir, "show", wip+":a.go"); got != "two" {
		t.Fatalf("the commit holds a.go as %q", got)
	}
	if got := gitRun(t, dir, "rev-parse", wip+"^"); got != head {
		t.Fatalf("the commit's parent is %s, want the branch head", got)
	}
	if gitRun(t, dir, "rev-parse", "HEAD") != head || gitRun(t, dir, "status", "--porcelain") != before {
		t.Fatal("the branch or the index changed")
	}
	if read(t, dir, ".env") != "TOKEN=1\n" {
		t.Fatal("a dropped file was removed from the folder")
	}
}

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
	m, err := Save(dir, "t1", "", Scanner{}, &buf)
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
	got, err := Restore(&buf, out, "", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != "files" || !slices.Equal(got.Dropped, m.Dropped) {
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

func TestSaveOfAGitFolderWithoutARepoNameCarriesItAsFiles(t *testing.T) {
	t.Parallel()
	dir, _ := repo(t, map[string]string{"a.go": "one\n"})
	var buf bytes.Buffer
	m, err := Save(dir, "t1", "", Scanner{}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(t, buf.Bytes()); m.Kind != "files" || !slices.Equal(got, []string{"meta.json", "files/a.go"}) {
		t.Fatalf("kind %q entries %v", m.Kind, got)
	}
}

func TestSaveOfAMissingFolderFails(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if _, err := Save(filepath.Join(t.TempDir(), "missing"), "t1", "", Scanner{}, &buf); err == nil {
		t.Fatal("no error")
	}
}

func TestSaveOfGitWorkPutsMetaThenChangesThenTheBundle(t *testing.T) {
	t.Parallel()
	dir, base := repo(t, map[string]string{"a.go": "one\n"})
	write(t, dir, "a.go", "one\ntwo\n")
	write(t, dir, "b.go", "b\n")
	var buf bytes.Buffer
	m, err := Save(dir, "t1", "acme/web", Scanner{}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(t, buf.Bytes()); !slices.Equal(got, []string{"meta.json", "changes.json", "repo.bundle"}) {
		t.Fatalf("entries %v", got)
	}
	if m.Kind != "git" || m.Repo != "acme/web" || m.Base != base || m.Branch != "thread/t1" || m.Files != 2 || m.Additions != 2 || m.Deletions != 0 {
		t.Fatalf("meta %+v", m)
	}
	if got := gitRun(t, dir, "rev-parse", "refs/checkpoints/t1"); got != m.WIP {
		t.Fatalf("refs/checkpoints/t1 is %s, want the commit %s", got, m.WIP)
	}
}

func TestSaveLeavesNoTemporaryIndexBehind(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	dir, _ := repo(t, map[string]string{"a.go": "one\n"})
	var buf bytes.Buffer
	if _, err := Save(dir, "t1", "acme/web", Scanner{}, &buf); err != nil {
		t.Fatal(err)
	}
	left, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		if strings.HasPrefix(e.Name(), "ck") {
			t.Errorf("%s was left in the temp folder", e.Name())
		}
	}
}
