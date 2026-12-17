package checkpoint

import (
	"testing"
)

func TestWorkOfAFolderThatIsNotAGitWorktreeIsNotOK(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, "a.txt", "x")
	out, ok, err := Work(dir, "t1", Scanner{})
	if out != nil || ok || err != nil {
		t.Fatalf("Work = %v, %v, %v", out, ok, err)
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
