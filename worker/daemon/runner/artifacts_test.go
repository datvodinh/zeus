package runner

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/toolsock"
)

func TestAWorktreeLeavesArtifactDraftsOutOfItsCommits(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	keepArtifactsOut(dir)
	write(t, filepath.Join(dir, "artifacts", "q4-plan", "index.md"), "# Q4\n")
	if st := git(t, dir, "status", "--porcelain", "--untracked-files=all"); st != "" {
		t.Fatalf("git sees the drafts: %q", st)
	}

	own := gitRepo(t)
	write(t, filepath.Join(own, "artifacts", "build.txt"), "the repository's own\n")
	git(t, own, "add", ".")
	git(t, own, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "own artifacts")
	keepArtifactsOut(own)
	if _, err := os.Stat(filepath.Join(own, "artifacts", ".gitignore")); !os.IsNotExist(err) {
		t.Fatal("a repository's own artifacts/ folder was hidden from git")
	}
}

// artifactRoute is the project's artifacts route as a run meets it: what it got, answering one version.
type artifactRoute struct {
	mu    sync.Mutex
	query []string
	files []artifact.File
}

func (a *artifactRoute) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.query = append(a.query, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
	if r.Method == http.MethodPut {
		a.files, _ = artifact.ReadTar(r.Body)
		_ = json.NewEncoder(w).Encode(map[string]any{"artifact": "q4-plan", "version": 1})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"artifacts": []any{}})
}

func TestArtifactToolsReachTheProjectOverTheMachinesLink(t *testing.T) {
	t.Parallel()
	route := &artifactRoute{}
	d := newRunner(t, &broker{http: route}, Config{})
	r := newRun(d, assigned("r1", "claude-code"))
	r.cwd = t.TempDir()
	r.known = [][]byte{[]byte("the-runs-own-token-value")}
	write(t, filepath.Join(r.cwd, "artifacts", "q4-plan", "index.md"), "# Q4\n")
	write(t, filepath.Join(r.cwd, "artifacts", "leak", "index.md"), "# Leak\nthe-runs-own-token-value\n")

	res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: "artifact_publish", Args: json.RawMessage(`{"path":"artifacts/q4-plan","kind":"doc","title":"Q4 plan"}`)})
	if res.Error != "" || !strings.Contains(res.Text, `"q4-plan"`) {
		t.Fatalf("publish answered %+v", res)
	}
	res = r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: "artifact_publish", Args: json.RawMessage(`{"path":"artifacts/leak","kind":"doc","title":"Leak"}`)})
	if !strings.Contains(res.Error, "index.md line 2 holds the value of a connection") || strings.Contains(res.Error, "the-runs-own-token-value") {
		t.Fatalf("a publish with the run's value answered %+v", res)
	}
	if res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: "artifact_list", Args: json.RawMessage(`{}`)}); res.Error != "" || !strings.Contains(res.Text, "artifacts") {
		t.Fatalf("list answered %+v", res)
	}
	route.mu.Lock()
	defer route.mu.Unlock()
	if len(route.query) != 2 || !strings.HasPrefix(route.query[0], "PUT /v1/artifacts/r1?") || route.query[1] != "GET /v1/artifacts/r1?" || len(route.files) != 1 {
		t.Fatalf("the project got %v with %d files", route.query, len(route.files))
	}
}
