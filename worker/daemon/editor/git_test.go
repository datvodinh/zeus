//go:build !windows

package editor

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
)

// gitIn runs git in dir with the editor session's environment.
func gitIn(t *testing.T, env []string, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// gitOK runs git and stops the test when it fails.
func gitOK(t *testing.T, env []string, dir string, args ...string) {
	t.Helper()
	out, err := gitIn(t, env, dir, args...)
	must(t, out, err)
}

func must(t *testing.T, out string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

// treeSession is a thread's worktree on branch thread/th_a, a bare origin, and an editor session that shows the tree.
func treeSession(t *testing.T, busy *atomic.Bool) (tree, origin string, env []string) {
	t.Helper()
	return gatedSession(t, busy, nil)
}

// gatedSession is treeSession whose pushes go to broker's gate.
func gatedSession(t *testing.T, busy *atomic.Bool, broker func() (*http.Client, string, error)) (tree, origin string, env []string) {
	t.Helper()
	root := t.TempDir()
	work, src := filepath.Join(root, "work"), filepath.Join(root, "src")
	origin = filepath.Join(root, "origin.git")
	plain := append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
	gitOK(t, plain, root, "init", "-q", "--bare", "-b", "main", origin)
	gitOK(t, plain, root, "init", "-q", "-b", "main", src)
	gitOK(t, plain, src, "commit", "-q", "--allow-empty", "-m", "base")
	gitOK(t, plain, src, "remote", "add", "origin", origin)
	gitOK(t, plain, src, "push", "-q", "origin", "main")
	tree = filepath.Join(work, "th_a")
	gitOK(t, plain, src, "worktree", "add", "-q", "-B", "thread/th_a", tree)
	s := New(Config{WorkDir: work, Self: os.Args[0], Busy: func(string) bool { return busy.Load() }, Broker: broker})
	// A short folder of its own, as the service makes: a unix socket's path is at most about a hundred bytes.
	dir, err := os.MkdirTemp("", "ed-") //nolint:usetesting // t.TempDir's path is too long for the socket
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	se := &session{id: "ed_1", dir: dir}
	rep := &pb.EditorReport{}
	if err := s.prepare(t.Context(), se, &pb.EditorStart{Session: "ed_1", Trees: []*pb.EditorTree{{Thread: "th_a", Title: "Fix login"}}}, rep); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(se.release)
	if !rep.Workspace || rep.Folder != filepath.Join(dir, workspaceName) {
		t.Fatalf("report = %v", rep)
	}
	env = append(gitEnv(os.Args[0], se.git.Path(), filepath.Join(dir, "hooks"), se.gate), plain[len(os.Environ()):]...)
	return tree, origin, env
}

func remoteHas(t *testing.T, origin, ref string) bool {
	t.Helper()
	return exec.Command("git", "--git-dir", origin, "rev-parse", "--verify", "-q", ref).Run() == nil
}

func TestTheEditorCommitsOnlyWhenTheAgentIsIdle(t *testing.T) {
	t.Parallel()
	var busy atomic.Bool
	busy.Store(true)
	tree, _, env := treeSession(t, &busy)
	_ = os.WriteFile(filepath.Join(tree, "a.txt"), []byte("mine"), 0o600)
	gitOK(t, env, tree, "add", "a.txt")
	out, err := gitIn(t, env, tree, "commit", "-q", "-m", "mine")
	if err == nil || !strings.Contains(out, `"Fix login" is working in this folder`) {
		t.Fatalf("a commit went in while the agent works: %v %s", err, out)
	}
	busy.Store(false)
	gitOK(t, env, tree, "commit", "-q", "-m", "mine")
}

func TestTheEditorPushesOnlyTheThreadsBranch(t *testing.T) {
	t.Parallel()
	var busy atomic.Bool
	tree, origin, env := treeSession(t, &busy)
	gitOK(t, env, tree, "commit", "-q", "--allow-empty", "-m", "mine")
	gitOK(t, env, tree, "push", "-q", "origin", "thread/th_a")
	if !remoteHas(t, origin, "refs/heads/thread/th_a") {
		t.Fatal("the thread's branch did not reach origin")
	}
	before, _ := exec.Command("git", "--git-dir", origin, "rev-parse", "main").Output()
	for _, ref := range []string{"HEAD:main", "HEAD:refs/heads/integration", "HEAD:thread/th_b"} {
		out, err := gitIn(t, env, tree, "push", "-q", "origin", ref)
		if err == nil || !strings.Contains(out, "push only to thread/th_a") {
			t.Errorf("push %s: %v %s", ref, err, out)
		}
	}
	after, _ := exec.Command("git", "--git-dir", origin, "rev-parse", "main").Output()
	if !bytes.Equal(before, after) || remoteHas(t, origin, "refs/heads/integration") || remoteHas(t, origin, "refs/heads/thread/th_b") {
		t.Fatal("a refused push reached origin")
	}
}

// A push to the repository on its git host goes to the broker's gate through the session's own proxy, with the permit
// git's credential helper got.
func TestASessionsPushGoesToTheGate(t *testing.T) {
	t.Parallel()
	var seen atomic.Value
	broker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.Store(r.Method + " " + r.URL.RequestURI() + " " + r.Header.Get("Authorization"))
		http.Error(w, "refused at the gate", http.StatusForbidden)
	}))
	t.Cleanup(broker.Close)
	var busy atomic.Bool
	tree, _, env := gatedSession(t, &busy, func() (*http.Client, string, error) { return broker.Client(), broker.URL, nil })
	gitOK(t, env, tree, "remote", "set-url", "origin", "https://github.example/acme/web.git")
	helper := `!f() { test "$1" = get && echo username=x-push-permit && echo password=permit-1; }; f`
	out, err := gitIn(t, env, tree, "-c", "credential.helper=", "-c", "credential.helper="+helper, "push", "origin", "thread/th_a")
	if err == nil || !strings.Contains(out, "refused at the gate") {
		t.Fatalf("push: %v %s", err, out)
	}
	if got, _ := seen.Load().(string); got != "GET /v1/push/acme/web/info/refs?service=git-receive-pack Bearer permit-1" {
		t.Fatalf("the gate saw %q", got)
	}
}

func TestTheRepositorysOwnHooksStillRun(t *testing.T) {
	t.Parallel()
	var busy atomic.Bool
	tree, _, env := treeSession(t, &busy)
	common, err := gitIn(t, env, tree, "rev-parse", "--path-format=absolute", "--git-common-dir")
	must(t, common, err)
	own := filepath.Join(strings.TrimSpace(common), "hooks", "pre-commit")
	_ = os.MkdirAll(filepath.Dir(own), 0o700)
	if err := os.WriteFile(own, []byte("#!/bin/sh\necho the repository says no >&2\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := gitIn(t, env, tree, "commit", "-q", "--allow-empty", "-m", "mine")
	if err == nil || !strings.Contains(out, "the repository says no") {
		t.Fatalf("the repository's own hook did not run: %v %s", err, out)
	}
}

func TestTheSessionsCredentialIsAskedForItsOwnSession(t *testing.T) {
	t.Parallel()
	var asked *pb.GitCredentialGet
	s := New(Config{Call: func(_ context.Context, req *pb.Request) (*pb.Response, error) {
		asked = req.GetGitCredentialGet()
		return &pb.Response{Result: &pb.Response_GitCredential{GitCredential: &pb.GitCredential{Username: "x", Password: "tok"}}}, nil
	}})
	q, _ := json.Marshal(&pb.GitCredentialGet{Run: "r_other", Project: "p_other", Host: "github.com", Path: "acme/web.git"})
	res := s.handle(&session{id: "ed_1"})(t.Context(), toolsock.Request{Op: "git_credential", Args: q})
	if asked.GetEditorSession() != "ed_1" || asked.GetRun() != "" || asked.GetProject() != "" || asked.GetPath() != "acme/web.git" {
		t.Fatalf("asked %v", asked)
	}
	if !strings.Contains(res.Text, "tok") {
		t.Fatalf("answer %v", res)
	}
}
