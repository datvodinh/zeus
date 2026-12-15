package codehost

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// bare is the bare repository of owner/name on the host.
func (g *Host) bare(repo string) string {
	return filepath.Join(g.Root, filepath.FromSlash(repo)+".git")
}

// branchSHA is the commit a branch of a repository on the host points at, or "" when it has no such branch.
func (g *Host) branchSHA(repo, branch string) string {
	cmd := exec.Command("git", "rev-parse", "--verify", "-q", "refs/heads/"+branch)
	cmd.Dir = g.bare(repo)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// mergeBranches merges head into base in a repository on the host, as GitHub's merge button does. conflict is set
// when git cannot merge them by itself. A push that lost to another push into base (a state write) merges again,
// as GitHub's merge is one step.
func (g *Host) mergeBranches(repo, head, base, message string) (conflict bool, err error) {
	for range 5 {
		var moved bool
		conflict, moved, err = g.mergeOnce(repo, head, base, message)
		if !moved {
			return conflict, err
		}
	}
	return false, err
}

func (g *Host) mergeOnce(repo, head, base, message string) (conflict, moved bool, err error) {
	work, err := os.MkdirTemp("", "codehost-merge-")
	if err != nil {
		return false, false, err
	}
	defer func() { _ = os.RemoveAll(work) }()
	run := func(args ...string) (string, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run("clone", "-q", "-b", base, g.bare(repo), "."); err != nil {
		return false, false, fmt.Errorf("clone: %s", out)
	}
	if _, err := run("-c", "user.name=GitHub", "-c", "user.email=noreply@github.com", "merge", "--no-ff", "-q", "-m", message, "origin/"+head); err != nil {
		return true, false, nil
	}
	if out, err := run("push", "-q", "origin", base); err != nil {
		return false, strings.Contains(out, "rejected"), fmt.Errorf("push: %s", out)
	}
	return false, false, nil
}

// addGit answers GitHub's branch, compare and pull request list calls from the bare repositories.
// allowed is the repository a request names, answered 404 when the host has no such bare repository or the token
// does not reach it.
func (g *Host) allowed(w http.ResponseWriter, r *http.Request) (string, bool) {
	repo := r.PathValue("o") + "/" + r.PathValue("r")
	if _, err := os.Stat(g.bare(repo)); err != nil || !g.tokenFor(r, repo) {
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		return "", false
	}
	return repo, true
}

func addGit(g *Host, mux *http.ServeMux) {
	allowed := g.allowed
	mux.HandleFunc("GET /repos/{o}/{r}/git/ref/{ref...}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := allowed(w, r)
		if !ok {
			return
		}
		sha := g.branchSHA(repo, strings.TrimPrefix(r.PathValue("ref"), "heads/"))
		if sha == "" {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ref": "refs/" + r.PathValue("ref"), "object": map[string]string{"sha": sha}})
	})
	mux.HandleFunc("POST /repos/{o}/{r}/git/refs", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := allowed(w, r)
		if !ok {
			return
		}
		var in struct {
			Ref string `json:"ref"`
			SHA string `json:"sha"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if g.branchSHA(repo, strings.TrimPrefix(in.Ref, "refs/heads/")) != "" {
			http.Error(w, `{"message":"Reference already exists"}`, http.StatusUnprocessableEntity)
			return
		}
		gitRun(g.t, g.bare(repo), "update-ref", in.Ref, in.SHA)
		g.Mu.Lock()
		g.Branches = append(g.Branches, repo+" "+strings.TrimPrefix(in.Ref, "refs/heads/"))
		g.Mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"ref": in.Ref, "object": map[string]string{"sha": in.SHA}})
	})
	mux.HandleFunc("GET /repos/{o}/{r}/compare/{range...}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := allowed(w, r)
		if !ok {
			return
		}
		base, head, found := strings.Cut(r.PathValue("range"), "...")
		if !found || g.branchSHA(repo, base) == "" || g.branchSHA(repo, head) == "" {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		n, _ := strconv.Atoi(strings.TrimSpace(gitOut(g.t, g.bare(repo), "rev-list", "--count", base+".."+head)))
		_ = json.NewEncoder(w).Encode(map[string]any{"ahead_by": n, "status": "ahead"})
	})
	mux.HandleFunc("GET /repos/{o}/{r}/pulls", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := allowed(w, r)
		if !ok {
			return
		}
		q := r.URL.Query()
		_, head, _ := strings.Cut(q.Get("head"), ":")
		out := []map[string]any{}
		g.API.Mu.Lock()
		for id, f := range g.API.ByID {
			name, num, _ := strings.Cut(id, "#")
			if name == repo && !f.Merged && !f.Closed && (head == "" || f.Head == head) && (q.Get("base") == "" || f.Base == q.Get("base")) {
				n, _ := strconv.Atoi(num)
				out = append(out, map[string]any{"number": n})
			}
		}
		g.API.Mu.Unlock()
		_ = json.NewEncoder(w).Encode(out)
	})
}
