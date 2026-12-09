package checkpoint

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRestoreRefusesAnArchiveThatIsNotOne(t *testing.T) {
	t.Parallel()
	whole := archive(t, entry{"meta.json", `{"kind":"files"}`}, entry{"files/a.txt", strings.Repeat("a", 4096)})
	cases := map[string][]byte{
		"empty input":                 nil,
		"not gzip":                    []byte("plain text, not an archive"),
		"gzip of something else":      gzipOf(t, "not a tar"),
		"an archive with no entries":  archive(t),
		"meta.json is not first":      archive(t, entry{"files/a.txt", "x"}, entry{"meta.json", `{"kind":"files"}`}),
		"meta.json is not JSON":       archive(t, entry{"meta.json", `{"kind":`}),
		"meta.json is another type":   archive(t, entry{"meta.json", `{"kind":7}`}),
		"cut in the middle of a file": whole[:len(whole)/2],
		"cut inside the gzip header":  whole[:5],
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := Restore(bytes.NewReader(in), filepath.Join(t.TempDir(), "out"), "", "t1"); err == nil {
				t.Fatal("no error")
			}
		})
	}
}

func TestRestoreRefusesAFileThatWouldLandOutsideTheFolder(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"files/../escape.txt", "files/../../escape.txt", "files//abs/escape.txt", "files/a/../../escape.txt"} {
		root := t.TempDir()
		out := filepath.Join(root, "out")
		in := archive(t, entry{"meta.json", `{"kind":"files"}`}, entry{name, "x"})
		_, err := Restore(bytes.NewReader(in), out, "", "t1")
		if err == nil || !strings.Contains(err.Error(), "leaves the folder") {
			t.Errorf("%s: error %v", name, err)
		}
		if exists(root, "escape.txt") {
			t.Errorf("%s: a file was written outside the folder", name)
		}
	}
}

func TestRestoreIgnoresEntriesThatAreNotThisKindsFiles(t *testing.T) {
	t.Parallel()
	out := filepath.Join(t.TempDir(), "out")
	in := archive(t, entry{"meta.json", `{"kind":"files"}`}, entry{"repo.bundle", "x"}, entry{"other.txt", "x"}, entry{"files/kept.txt", "kept"})
	if _, err := Restore(bytes.NewReader(in), out, "", "t1"); err != nil {
		t.Fatal(err)
	}
	if read(t, out, "kept.txt") != "kept" || exists(out, "repo.bundle") || exists(out, "other.txt") {
		t.Fatal("only files/ entries belong in the folder")
	}
}

func TestRestoreOfGitWorkNeedsACheckoutThatHasTheBase(t *testing.T) {
	t.Parallel()
	src, _ := repo(t, map[string]string{"a.go": "one\n"})
	meta := `{"kind":"git","repo":"acme/web","branch":"thread/t1","base":"0123456789abcdef0123456789abcdef01234567"}`
	_, err := Restore(bytes.NewReader(archive(t, entry{"meta.json", meta})), filepath.Join(t.TempDir(), "out"), "", "t1")
	if err == nil || !strings.Contains(err.Error(), "no checkout of acme/web") {
		t.Errorf("no checkout: %v", err)
	}
	_, err = Restore(bytes.NewReader(archive(t, entry{"meta.json", meta})), filepath.Join(t.TempDir(), "out"), src, "t1")
	if err == nil || !strings.Contains(err.Error(), "the base commit 0123456789ab is not on this computer") {
		t.Errorf("unknown base: %v", err)
	}
}

func TestRestoreOfGitWorkWithoutItsBundleFails(t *testing.T) {
	t.Parallel()
	src, base := repo(t, map[string]string{"a.go": "one\n"})
	meta := `{"kind":"git","repo":"acme/web","branch":"thread/t1","base":"` + base + `"}`
	if _, err := Restore(bytes.NewReader(archive(t, entry{"meta.json", meta})), filepath.Join(t.TempDir(), "out"), src, "t1"); err == nil {
		t.Fatal("no error")
	}
}

// The work is saved on one clone and restored into a worktree of another, as when a thread moves computers.
func TestGitWorkSavedOnOneComputerComesBackUncommittedOnAnother(t *testing.T) {
	t.Parallel()
	origin, base := repo(t, map[string]string{"a.go": "one\n", "gone.go": "bye\n"})
	first := filepath.Join(t.TempDir(), "first")
	second := filepath.Join(t.TempDir(), "second")
	gitRun(t, origin, "clone", "-q", origin, first)
	gitRun(t, origin, "clone", "-q", origin, second)
	if err := writeBase(first, base); err != nil {
		t.Fatal(err)
	}
	write(t, first, "committed.go", "c\n")
	gitRun(t, first, "rm", "-q", "gone.go")
	commit(t, first, "the thread's commit")
	write(t, first, "a.go", "one\ntwo\n")
	write(t, first, "loose.go", "l\n")
	write(t, first, ".env", "TOKEN=1\n")
	var buf bytes.Buffer
	saved, err := Save(first, "t1", "acme/web", Scanner{}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "worktree")
	m, err := Restore(&buf, dir, second, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if m.Base != base || m.WIP != saved.WIP || m.Repo != "acme/web" {
		t.Fatalf("meta %+v", m)
	}
	if read(t, dir, "a.go") != "one\ntwo\n" || read(t, dir, "loose.go") != "l\n" || read(t, dir, "committed.go") != "c\n" {
		t.Fatal("the files did not come back as they were")
	}
	if exists(dir, ".env") || exists(dir, "gone.go") {
		t.Fatal("a secret or a removed file came back")
	}
	if got := gitRun(t, dir, "symbolic-ref", "--short", "HEAD"); got != "thread/t1" {
		t.Fatalf("the worktree is on %q", got)
	}
	if got := gitRun(t, dir, "log", "-1", "--format=%s"); got != "the thread's commit" {
		t.Fatalf("the branch head is %q: the thread's own commit must stay and the checkpoint commit must not", got)
	}
	status := gitRun(t, dir, "status", "--porcelain")
	if !strings.Contains(status, "M a.go") || !strings.Contains(status, "?? loose.go") {
		t.Fatalf("the work is not uncommitted again: %q", status)
	}
	if strings.TrimSpace(read(t, filepath.Dir(dir), "worktree.base")) != base {
		t.Fatal("the base file was not written beside the worktree")
	}
	again, ok, err := Work(dir, "t1", Scanner{})
	if err != nil || !ok || again.Total != saved.Files {
		t.Fatalf("the restored work changes %v files (ok=%v err=%v), want %d", again.GetTotal(), ok, err, saved.Files)
	}
}

func TestRestoreReplacesAWorktreeLeftFromAnEarlierStay(t *testing.T) {
	t.Parallel()
	src, _ := repo(t, map[string]string{"a.go": "one\n"})
	write(t, src, "a.go", "newer\n")
	var buf bytes.Buffer
	if _, err := Save(src, "t1", "acme/web", Scanner{}, &buf); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "worktree")
	if err := Fresh(dir, src, "t1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "stale.go", "left behind\n")
	if _, err := Restore(&buf, dir, src, "t1"); err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "a.go") != "newer\n" || exists(dir, "stale.go") {
		t.Fatal("the earlier worktree was not replaced")
	}
}
