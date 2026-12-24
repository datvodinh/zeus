package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
)

// The session's git runs its hooks on every system: a commit waits for the agent's turn to end, a push goes only to
// the thread's branch, and the repository's own hook still runs, also from a hooks folder it names by its whole path.
func TestTheSessionsHooksHoldOnThisSystem(t *testing.T) {
	t.Parallel()
	tree, origin, dir := t.TempDir(), filepath.Join(t.TempDir(), "origin.git"), t.TempDir()
	var busy atomic.Bool
	busy.Store(true)
	s := New(Config{Busy: func(string) bool { return busy.Load() }})
	se := &session{id: "ses_1", trees: []*pb.EditorTree{{Thread: "th_1", Title: "Fix login"}}, dirs: map[string]string{"th_1": tree}}
	sock, err := toolsock.Listen(t.Context(), filepath.Join(dir, "g"), s.handle(se))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(sock.Close)
	hooks := filepath.Join(dir, "hooks")
	if err := writeHooks(hooks, os.Args[0], sock.Path()); err != nil {
		t.Fatal(err)
	}
	env := append(gitEnv(os.Args[0], sock.Path(), hooks, ""), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	git := func(args ...string) (string, error) {
		c := exec.Command("git", args...)
		c.Dir, c.Env = tree, env
		out, err := c.CombinedOutput()
		return string(out), err
	}
	must := func(args ...string) {
		t.Helper()
		if out, err := git(args...); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	must("init", "-q")
	must("init", "-q", "--bare", origin)
	own := t.TempDir()
	if err := os.WriteFile(filepath.Join(own, "post-commit"), []byte("#!/bin/sh\necho ran > own-hook\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	must("config", "--local", "core.hooksPath", filepath.ToSlash(own))

	if out, err := git("commit", "-q", "--allow-empty", "-m", "one"); err == nil || !strings.Contains(out, "commit when its turn ends") {
		t.Fatalf("a commit in the agent's turn: %v\n%s", err, out)
	}
	busy.Store(false)
	must("commit", "-q", "--allow-empty", "-m", "one")
	if _, err := os.Stat(filepath.Join(tree, "own-hook")); err != nil {
		t.Fatal("the repository's own hook did not run")
	}
	if out, err := git("push", "-q", origin, "HEAD:refs/heads/main"); err == nil || !strings.Contains(out, "push only to thread/th_1") {
		t.Fatalf("a push to main: %v\n%s", err, out)
	}
	must("push", "-q", origin, "HEAD:refs/heads/thread/th_1")
}
