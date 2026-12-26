package codehost

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// addRepos is the App's view of its installation: where it is installed, the repositories it reaches, and making
// one in the organization.
func addRepos(g *Host, mux *http.ServeMux, owner string) {
	mux.HandleFunc("GET /app/installations", func(w http.ResponseWriter, r *http.Request) {
		if !g.appAuth(r) {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		if r.URL.Query().Get("page") != "" && r.URL.Query().Get("page") != "1" {
			_, _ = fmt.Fprint(w, `[]`)
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 77, "account": map[string]string{"login": owner, "type": "Organization"}}})
	})
	mux.HandleFunc("GET /installation/repositories", func(w http.ResponseWriter, r *http.Request) {
		if !g.tokenFor(r, owner+"/*") {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		var list []map[string]any
		if r.URL.Query().Get("page") == "" || r.URL.Query().Get("page") == "1" {
			for _, name := range g.Repos() {
				list = append(list, map[string]any{"full_name": name, "private": true, "archived": false})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"total_count": len(list), "repositories": list})
	})
	mux.HandleFunc("POST /orgs/{org}/repos", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("org") != owner || !g.tokenFor(r, owner+"/*") {
			http.Error(w, `{"message":"Resource not accessible by integration"}`, http.StatusForbidden)
			return
		}
		var in struct {
			Name string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if _, err := os.Stat(filepath.Join(g.Root, owner, in.Name+".git")); err == nil {
			http.Error(w, `{"message":"Repository creation failed: name already exists on this account"}`, http.StatusUnprocessableEntity)
			return
		}
		g.NewRepo(in.Name)
		g.Mu.Lock()
		g.Made = append(g.Made, owner+"/"+in.Name)
		g.Mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"full_name": owner + "/" + in.Name, "private": true})
	})
}

// NewRepo makes owner/name on the host with one commit on main, as GitHub's "add a README" does.
func (g *Host) NewRepo(name string) string {
	bare := filepath.Join(g.Root, g.Owner, name+".git")
	gitRun(g.t, "", "init", "-q", "--bare", "-b", "main", bare)
	gitRun(g.t, bare, "config", "http.receivepack", "true")
	seed := g.t.TempDir()
	gitRun(g.t, seed, "init", "-q", "-b", "main")
	_ = os.WriteFile(filepath.Join(seed, "README.md"), []byte("# "+name+"\n"), 0o600)
	gitRun(g.t, seed, "add", ".")
	gitRun(g.t, seed, "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "first")
	gitRun(g.t, seed, "push", "-q", bare, "main")
	return g.Owner + "/" + name
}

// Commit adds a commit with this message to main of owner/name on the host, as a person pushing from elsewhere.
func (g *Host) Commit(repo, message string) {
	g.CommitTo(repo, "main", message)
}

// CommitTo adds a commit with this message to a branch of owner/name on the host that is there already.
func (g *Host) CommitTo(repo, branch, message string) {
	g.PutFile(repo, branch, "CHANGES.md", message+"\n", message)
}

// PutFile commits a file with this body to a branch of owner/name on the host, as a person pushing from elsewhere.
func (g *Host) PutFile(repo, branch, path, body, message string) {
	g.push(repo, branch, message, func(work string) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(work, path)), 0o700)
		_ = os.WriteFile(filepath.Join(work, path), []byte(body), 0o600)
		gitRun(g.t, work, "add", ".")
	})
}

// RemoveFile commits the removal of a file from a branch of owner/name on the host.
func (g *Host) RemoveFile(repo, branch, path, message string) {
	g.push(repo, branch, message, func(work string) { gitRun(g.t, work, "rm", "-q", path) })
}

// push commits what change does to a branch. It begins anew, as a person would, when a commit of the project came first.
func (g *Host) push(repo, branch, message string, change func(work string)) {
	g.t.Helper()
	for tries := 5; ; tries-- {
		work := g.t.TempDir()
		gitRun(g.t, "", "clone", "-q", "-b", branch, g.bare(repo), work)
		change(work)
		gitRun(g.t, work, "-c", "user.name=someone", "-c", "user.email=someone@example.com", "commit", "-q", "-m", message)
		out, err := git(work, "push", "-q", "origin", branch)
		if err == nil {
			return
		}
		if tries == 1 {
			g.t.Fatalf("push to %s of %s: %v\n%s", branch, repo, err, out)
		}
	}
}

// Repos are the repositories on the host, owner/name.
func (g *Host) Repos() []string {
	var out []string
	owners, _ := os.ReadDir(g.Root)
	for _, o := range owners {
		repos, _ := os.ReadDir(filepath.Join(g.Root, o.Name()))
		for _, r := range repos {
			if name, ok := strings.CutSuffix(r.Name(), ".git"); ok {
				out = append(out, o.Name()+"/"+name)
			}
		}
	}
	sort.Strings(out)
	return out
}

// HasBranch is whether a repository on the host has branch.
func (g *Host) HasBranch(repo, branch string) bool { return g.branchSHA(repo, branch) != "" }

// Log is the one-line log of a branch in a repository on the host, newest first.
func (g *Host) Log(repo, branch string) string {
	return gitOut(g.t, filepath.Join(g.Root, filepath.FromSlash(repo)+".git"), "log", "--format=%s", branch)
}

// Head is the last commit of a branch, in git log's format (as "%an %s").
func (g *Host) Head(repo, branch, format string) string {
	return strings.TrimSpace(gitOut(g.t, g.bare(repo), "log", "-1", "--format="+format, branch))
}

// Show is a file as a branch of a repository on the host has it.
func (g *Host) Show(repo, branch, file string) string {
	return gitOut(g.t, g.bare(repo), "show", branch+":"+file)
}

func gitRun(t testing.TB, dir string, args ...string) {
	t.Helper()
	gitOut(t, dir, args...)
}

func gitOut(t testing.TB, dir string, args ...string) string {
	t.Helper()
	out, err := git(dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// File is a file as a branch of a repository on the host has it; ok is false when it has no such file.
func (g *Host) File(repo, branch, path string) (body string, ok bool) {
	out, err := exec.Command("git", "-C", g.bare(repo), "cat-file", "blob", branch+":"+path).Output()
	return string(out), err == nil
}

// Tree is every file path on a branch of a repository on the host under prefix.
func (g *Host) Tree(repo, branch, prefix string) []string {
	var out []string
	for p := range strings.SplitSeq(strings.TrimSpace(gitOut(g.t, g.bare(repo), "ls-tree", "-r", "--name-only", branch)), "\n") {
		if p != "" && strings.HasPrefix(p, prefix) {
			out = append(out, p)
		}
	}
	return out
}
