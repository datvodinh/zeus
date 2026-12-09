package checkpoint

import (
	"path/filepath"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func byPath(out *pb.ChangedFiles) map[string]*pb.ChangedFile {
	m := map[string]*pb.ChangedFile{}
	for _, f := range out.Files {
		m[f.Path] = f
	}
	return m
}

func TestWorkOfAFolderThatIsNotAGitWorktreeIsNotOK(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, "a.txt", "x")
	out, ok, err := Work(dir, "t1", Scanner{})
	if out != nil || ok || err != nil {
		t.Fatalf("Work = %v, %v, %v", out, ok, err)
	}
}

func TestWorkListsUncommittedChangesAgainstTheBase(t *testing.T) {
	t.Parallel()
	body := strings.Repeat("line\n", 20)
	dir, head := repo(t, map[string]string{"keep.go": "package a\n", "edit.go": "one\ntwo\n", "gone.go": "bye\n", "old name.go": body})
	gitRun(t, dir, "checkout", "-q", "-b", "thread/t1")
	write(t, dir, "edit.go", "one\nTWO\nthree\n")
	write(t, dir, "added/new.go", "fresh\n")
	write(t, dir, "logo.bin", "\x00\x01\x02\x00binary")
	write(t, dir, ".env", "TOKEN=1\n")
	gitRun(t, dir, "rm", "-q", "gone.go")
	gitRun(t, dir, "mv", "old name.go", "new name.go")
	out, ok, err := Work(dir, "t1", Scanner{})
	if err != nil || !ok {
		t.Fatalf("Work: ok=%v err=%v", ok, err)
	}
	if out.Base != head || out.Branch != "thread/t1" || out.Pushed {
		t.Fatalf("base %q branch %q pushed %v", out.Base, out.Branch, out.Pushed)
	}
	files := byPath(out)
	if len(files) != 5 || out.Total != 5 {
		t.Fatalf("%d files (total %d), want 5: %v", len(files), out.Total, out.Files)
	}
	if f := files["edit.go"]; f == nil || f.Status != "modified" || f.Additions != 2 || f.Deletions != 1 || !strings.Contains(f.Patch, "+TWO") {
		t.Errorf("edit.go: %v", f)
	}
	if f := files["added/new.go"]; f == nil || f.Status != "added" || f.Additions != 1 || f.Patch != "@@ -0,0 +1 @@\n+fresh" {
		t.Errorf("added/new.go: %v", f)
	}
	if f := files["gone.go"]; f == nil || f.Status != "removed" || f.Deletions != 1 {
		t.Errorf("gone.go: %v", f)
	}
	if f := files["new name.go"]; f == nil || f.Status != "renamed" || f.OldPath != "old name.go" {
		t.Errorf("new name.go: %v", f)
	}
	if f := files["logo.bin"]; f == nil || !f.Binary || f.Patch != "" {
		t.Errorf("logo.bin: %v", f)
	}
	if files[".env"] != nil {
		t.Error("a file named as a secret is in the changes")
	}
	if out.Additions != 3 || out.Deletions != 2 {
		t.Errorf("totals +%d -%d, want +3 -2", out.Additions, out.Deletions)
	}
}

func TestWorkOfAnUntouchedWorktreeHasNoFiles(t *testing.T) {
	t.Parallel()
	dir, head := repo(t, map[string]string{"a.go": "x\n"})
	out, ok, err := Work(dir, "t1", Scanner{})
	if err != nil || !ok {
		t.Fatalf("Work: ok=%v err=%v", ok, err)
	}
	if len(out.Files) != 0 || out.Total != 0 || out.Base != head || out.Pushed {
		t.Fatalf("out = %v", out)
	}
}

func TestWorkComparesAgainstTheBaseFileNotTheLastCommit(t *testing.T) {
	t.Parallel()
	dir, base := repo(t, map[string]string{"a.go": "x\n"})
	if err := writeBase(dir, base); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "committed.go", "c\n")
	commit(t, dir, "the thread's own commit")
	write(t, dir, "loose.go", "l\n")
	out, _, err := Work(dir, "t1", Scanner{})
	if err != nil {
		t.Fatal(err)
	}
	files := byPath(out)
	if out.Base != base || files["committed.go"] == nil || files["loose.go"] == nil {
		t.Fatalf("base %q files %v: want both the committed and the uncommitted file", out.Base, out.Files)
	}
}

func TestWorkIsPushedOnlyWhenARemoteBranchHoldsACleanHead(t *testing.T) {
	t.Parallel()
	dir, base := repo(t, map[string]string{"a.go": "x\n"})
	if err := writeBase(dir, base); err != nil {
		t.Fatal(err)
	}
	origin := filepath.Join(t.TempDir(), "origin.git")
	gitRun(t, dir, "init", "-q", "--bare", origin)
	gitRun(t, dir, "remote", "add", "origin", origin)
	write(t, dir, "b.go", "y\n")
	commit(t, dir, "work")
	pushedNow := func() bool {
		t.Helper()
		out, _, err := Work(dir, "t1", Scanner{})
		if err != nil {
			t.Fatal(err)
		}
		return out.Pushed
	}
	if pushedNow() {
		t.Fatal("pushed before anything was pushed")
	}
	gitRun(t, dir, "push", "-q", "origin", "HEAD:refs/heads/thread/t1")
	gitRun(t, dir, "fetch", "-q", "origin")
	if !pushedNow() {
		t.Fatal("not pushed though origin has the head and nothing is uncommitted")
	}
	write(t, dir, "c.go", "z\n")
	if pushedNow() {
		t.Fatal("pushed with an uncommitted file")
	}
}

func TestWorkFailsOnARepositoryWithoutACommit(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q")
	if _, ok, err := Work(dir, "t1", Scanner{}); !ok || err == nil {
		t.Fatalf("ok=%v err=%v, want a git worktree and an error", ok, err)
	}
}
