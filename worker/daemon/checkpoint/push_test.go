package checkpoint

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// cloned makes an origin with one commit and a clone of it, and returns both and the commit.
func cloned(t *testing.T) (origin, clone, base string) {
	t.Helper()
	seed, base := repo(t, map[string]string{"a.go": "one\n"})
	origin = filepath.Join(t.TempDir(), "origin.git")
	gitRun(t, seed, "clone", "-q", "--bare", seed, origin)
	clone = filepath.Join(t.TempDir(), "clone")
	gitRun(t, seed, "clone", "-q", origin, clone)
	return origin, clone, base
}

func TestPushWIPPutsTheWorkOnOriginUnderTheBranchWithoutSecrets(t *testing.T) {
	t.Parallel()
	origin, clone, base := cloned(t)
	write(t, clone, "new.go", "n\n")
	write(t, clone, ".env", "TOKEN=1\n")
	m, err := PushWIP(clone, "t1", "wip/t1", nil, Scanner{})
	if err != nil {
		t.Fatal(err)
	}
	if m.Pushed != "wip/t1" || m.Base != base || !slices.Equal(m.Dropped, []string{".env"}) {
		t.Fatalf("meta %+v", m)
	}
	if got := gitRun(t, origin, "rev-parse", "refs/heads/wip/t1"); got != m.WIP {
		t.Fatalf("origin's branch is %s, want %s", got, m.WIP)
	}
	if tree := gitRun(t, origin, "ls-tree", "-r", "--name-only", "wip/t1"); tree != "a.go\nnew.go" {
		t.Fatalf("origin's branch holds %q", tree)
	}
}

func TestPushWIPFailsWithoutAnOrigin(t *testing.T) {
	t.Parallel()
	dir, _ := repo(t, map[string]string{"a.go": "one\n"})
	m, err := PushWIP(dir, "t1", "wip/t1", nil, Scanner{})
	if err == nil || m.Pushed != "" {
		t.Fatalf("meta %+v err %v", m, err)
	}
}

func TestAPushedArchiveHoldsOnlyItsMetaAndRestoresFromOrigin(t *testing.T) {
	t.Parallel()
	_, clone, _ := cloned(t)
	write(t, clone, "a.go", "one\ntwo\n")
	m, err := PushWIP(clone, "t1", "wip/t1", nil, Scanner{})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Pushed(m, &buf); err != nil {
		t.Fatal(err)
	}
	if got := names(t, buf.Bytes()); !slices.Equal(got, []string{"meta.json"}) {
		t.Fatalf("entries %v", got)
	}
	dir := filepath.Join(t.TempDir(), "worktree")
	got, err := Restore(&buf, dir, clone, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Pushed != "wip/t1" || read(t, dir, "a.go") != "one\ntwo\n" {
		t.Fatalf("meta %+v, a.go %q", got, read(t, dir, "a.go"))
	}
	if status := gitRun(t, dir, "status", "--porcelain"); !strings.Contains(status, "M a.go") {
		t.Fatalf("the work is not uncommitted again: %q", status)
	}
}

func TestRestoreOfAPushedArchiveFailsWhenOriginLostTheBranch(t *testing.T) {
	t.Parallel()
	_, clone, base := cloned(t)
	var buf bytes.Buffer
	if err := Pushed(Meta{Kind: "git", Base: base, Branch: "thread/t1", Pushed: "wip/never-pushed"}, &buf); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(&buf, filepath.Join(t.TempDir(), "worktree"), clone, "t1"); err == nil {
		t.Fatal("no error")
	}
}

func TestFreshStartsTheThreadsBranchFromOriginsDefaultBranch(t *testing.T) {
	t.Parallel()
	_, clone, base := cloned(t)
	write(t, clone, "local.go", "only here\n")
	commit(t, clone, "a local commit origin does not have")
	dir := filepath.Join(t.TempDir(), "worktree")
	if err := Fresh(dir, clone, "t1"); err != nil {
		t.Fatal(err)
	}
	if got := gitRun(t, dir, "rev-parse", "HEAD"); got != base {
		t.Fatalf("the worktree starts at %s, want origin's %s", got, base)
	}
	if got := gitRun(t, dir, "symbolic-ref", "--short", "HEAD"); got != "thread/t1" {
		t.Fatalf("the worktree is on %q", got)
	}
	if strings.TrimSpace(read(t, filepath.Dir(dir), "worktree.base")) != base {
		t.Fatal("the base file does not hold the start commit")
	}
}

func TestFreshWithoutAnOriginStartsFromTheCheckoutsHead(t *testing.T) {
	t.Parallel()
	src, head := repo(t, map[string]string{"a.go": "one\n"})
	dir := filepath.Join(t.TempDir(), "worktree")
	if err := Fresh(dir, src, "t1"); err != nil {
		t.Fatal(err)
	}
	if got := gitRun(t, dir, "rev-parse", "HEAD"); got != head || read(t, dir, "a.go") != "one\n" {
		t.Fatalf("the worktree starts at %s, want %s", got, head)
	}
}

func TestFreshFailsWhenTheCheckoutIsNotARepository(t *testing.T) {
	t.Parallel()
	if err := Fresh(filepath.Join(t.TempDir(), "worktree"), t.TempDir(), "t1"); err == nil {
		t.Fatal("no error")
	}
}

func TestDiscardRemovesAWorktreeAndAPlainFolder(t *testing.T) {
	t.Parallel()
	src, _ := repo(t, map[string]string{"a.go": "one\n"})
	dir := filepath.Join(t.TempDir(), "worktree")
	if err := Fresh(dir, src, "t1"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "dirty.go", "uncommitted\n")
	Discard(dir, src)
	if exists(dir, "") {
		t.Fatal("the worktree folder is still there")
	}
	if list := gitRun(t, src, "worktree", "list"); strings.Contains(list, "worktree") && strings.Count(list, "\n") > 0 {
		t.Fatalf("the checkout still lists the worktree: %q", list)
	}
	plain := filepath.Join(t.TempDir(), "plain")
	write(t, plain, "a.txt", "x")
	Discard(plain, "")
	if exists(plain, "") {
		t.Fatal("the plain folder is still there")
	}
}
