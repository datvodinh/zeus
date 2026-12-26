package checkpoint

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// cloned makes an origin with one commit and a clone of it, and returns both and the commit.
func cloned(t *testing.T) (clone, base string) {
	t.Helper()
	seed, base := repo(t, map[string]string{"a.go": "one\n"})
	origin := filepath.Join(t.TempDir(), "origin.git")
	gitRun(t, seed, "clone", "-q", "--bare", seed, origin)
	clone = filepath.Join(t.TempDir(), "clone")
	gitRun(t, seed, "clone", "-q", origin, clone)
	return clone, base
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
	clone, _ := cloned(t)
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
	got, err := Restore(bytes.NewReader(buf.Bytes()), dir, clone, "t1", "ck_1")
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
	clone, base := cloned(t)
	var buf bytes.Buffer
	if err := Pushed(Meta{Kind: "git", Base: base, Branch: "thread/t1", Pushed: "wip/never-pushed"}, &buf); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(bytes.NewReader(buf.Bytes()), filepath.Join(t.TempDir(), "worktree"), clone, "t1", "ck_1"); err == nil {
		t.Fatal("no error")
	}
}

func TestFreshFailsWhenTheCheckoutIsNotARepository(t *testing.T) {
	t.Parallel()
	if err := Fresh(filepath.Join(t.TempDir(), "worktree"), t.TempDir(), "t1", "", ""); err == nil {
		t.Fatal("no error")
	}
}
