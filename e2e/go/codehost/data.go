package codehost

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Bot is who the App's commits are by, as GitHub writes a GitHub App's commits.
const Bot = "app[bot]"

// gitIn runs git in a bare repository with extra environment and stdin.
func (g *Host) gitIn(repo, stdin string, env []string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.bare(repo)
	cmd.Env = append(append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"), env...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// pushes is whether the request's token may push to repo.
func (g *Host) pushes(r *http.Request, repo string) bool {
	g.Mu.Lock()
	defer g.Mu.Unlock()
	return !g.ReadOnly[strings.TrimPrefix(r.Header.Get("Authorization"), "token ")] && !g.NoPush[repo]
}

// addData answers GitHub's contents and Git Data calls (file reads, trees, commits, moving a branch) from the bare
// repositories, so the App's commits are real commits.
func addData(g *Host, mux *http.ServeMux) {
	answer := func(w http.ResponseWriter, status int, v any) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, status int, message string) {
		answer(w, status, map[string]string{"message": message})
	}
	mux.HandleFunc("GET /repos/{o}/{r}/contents/{path...}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := g.allowed(w, r)
		if !ok {
			return
		}
		ref := r.URL.Query().Get("ref")
		if ref == "" {
			ref = "main"
		}
		raw, err := exec.Command("git", "-C", g.bare(repo), "cat-file", "blob", ref+":"+r.PathValue("path")).Output()
		if err != nil {
			fail(w, http.StatusNotFound, "Not Found")
			return
		}
		answer(w, http.StatusOK, map[string]string{"type": "file", "encoding": "base64", "content": base64.StdEncoding.EncodeToString(raw)})
	})
	mux.HandleFunc("GET /repos/{o}/{r}/git/commits/{sha}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := g.allowed(w, r)
		if !ok {
			return
		}
		tree, err := g.gitIn(repo, "", nil, "rev-parse", r.PathValue("sha")+"^{tree}")
		if err != nil {
			fail(w, http.StatusNotFound, "Not Found")
			return
		}
		answer(w, http.StatusOK, map[string]any{"sha": r.PathValue("sha"), "tree": map[string]string{"sha": tree}})
	})
	mux.HandleFunc("POST /repos/{o}/{r}/git/trees", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := g.allowed(w, r)
		if !ok {
			return
		}
		var in struct {
			BaseTree string           `json:"base_tree"`
			Tree     []map[string]any `json:"tree"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			fail(w, http.StatusBadRequest, "Problems parsing JSON")
			return
		}
		idx := filepath.Join(g.t.TempDir(), "index")
		env := []string{"GIT_INDEX_FILE=" + idx}
		if _, err := g.gitIn(repo, "", env, "read-tree", in.BaseTree); err != nil {
			fail(w, http.StatusUnprocessableEntity, "base_tree is not a tree")
			return
		}
		for _, e := range in.Tree {
			path, _ := e["path"].(string)
			if content, has := e["content"].(string); has {
				blob, err := g.gitIn(repo, content, nil, "hash-object", "-w", "--stdin")
				if err == nil {
					_, err = g.gitIn(repo, "", env, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+path)
				}
				if err != nil {
					fail(w, http.StatusUnprocessableEntity, "bad tree entry "+path)
					return
				}
			} else if _, err := g.gitIn(repo, "0 "+strings.Repeat("0", 40)+"\t"+path+"\n", env, "update-index", "--index-info"); err != nil {
				// A bare repository has no work tree, so --force-remove refuses; mode 0 removes the entry.
				fail(w, http.StatusUnprocessableEntity, "bad tree entry "+path)
				return
			}
		}
		tree, err := g.gitIn(repo, "", env, "write-tree")
		if err != nil {
			fail(w, http.StatusUnprocessableEntity, "tree not written")
			return
		}
		answer(w, http.StatusCreated, map[string]string{"sha": tree})
	})
	mux.HandleFunc("POST /repos/{o}/{r}/git/commits", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := g.allowed(w, r)
		if !ok {
			return
		}
		var in struct {
			Message string   `json:"message"`
			Tree    string   `json:"tree"`
			Parents []string `json:"parents"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			fail(w, http.StatusBadRequest, "Problems parsing JSON")
			return
		}
		args := []string{"commit-tree", in.Tree, "-F", "-"}
		for _, p := range in.Parents {
			args = append(args, "-p", p)
		}
		who := []string{"GIT_AUTHOR_NAME=" + Bot, "GIT_AUTHOR_EMAIL=bot@example.com", "GIT_COMMITTER_NAME=" + Bot, "GIT_COMMITTER_EMAIL=bot@example.com"}
		sha, err := g.gitIn(repo, in.Message, who, args...)
		if err != nil {
			fail(w, http.StatusUnprocessableEntity, "commit not made")
			return
		}
		answer(w, http.StatusCreated, map[string]string{"sha": sha})
	})
	mux.HandleFunc("GET /repos/{o}/{r}/git/trees/{ref...}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := g.allowed(w, r)
		if !ok {
			return
		}
		args := []string{"ls-tree", r.PathValue("ref")}
		if r.URL.Query().Get("recursive") != "" {
			args = []string{"ls-tree", "-r", "-t", r.PathValue("ref")}
		}
		out, err := g.gitIn(repo, "", nil, args...)
		if err != nil {
			fail(w, http.StatusNotFound, "Not Found")
			return
		}
		tree := []map[string]string{}
		for l := range strings.SplitSeq(out, "\n") {
			meta, path, found := strings.Cut(l, "\t")
			if f := strings.Fields(meta); found && len(f) == 3 {
				tree = append(tree, map[string]string{"path": path, "type": f[1], "sha": f[2], "mode": f[0]})
			}
		}
		answer(w, http.StatusOK, map[string]any{"tree": tree, "truncated": false})
	})
	mux.HandleFunc("GET /repos/{o}/{r}/git/blobs/{sha}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := g.allowed(w, r)
		if !ok {
			return
		}
		raw, err := exec.Command("git", "-C", g.bare(repo), "cat-file", "blob", r.PathValue("sha")).Output()
		if err != nil {
			fail(w, http.StatusNotFound, "Not Found")
			return
		}
		answer(w, http.StatusOK, map[string]any{"sha": r.PathValue("sha"), "size": len(raw), "encoding": "base64", "content": base64.StdEncoding.EncodeToString(raw)})
	})
	mux.HandleFunc("PATCH /repos/{o}/{r}/pulls/{n}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := g.allowed(w, r)
		if !ok {
			return
		}
		var in struct {
			State string `json:"state"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		g.API.Mu.Lock()
		defer g.API.Mu.Unlock()
		f := g.API.ByID[repo+"#"+r.PathValue("n")]
		if f == nil {
			fail(w, http.StatusNotFound, "Not Found")
			return
		}
		if in.State == "closed" {
			f.Closed = true
		}
		answer(w, http.StatusOK, map[string]any{"number": r.PathValue("n"), "state": in.State})
	})
	mux.HandleFunc("PATCH /repos/{o}/{r}/git/refs/{ref...}", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := g.allowed(w, r)
		if !ok {
			return
		}
		if !g.pushes(r, repo) {
			fail(w, http.StatusForbidden, "Resource not accessible by integration")
			return
		}
		var in struct {
			SHA   string `json:"sha"`
			Force bool   `json:"force"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		branch := strings.TrimPrefix(r.PathValue("ref"), "heads/")
		now := g.branchSHA(repo, branch)
		if now == "" {
			fail(w, http.StatusUnprocessableEntity, "Reference does not exist")
			return
		}
		if _, err := g.gitIn(repo, "", nil, "merge-base", "--is-ancestor", now, in.SHA); err != nil && !in.Force {
			fail(w, http.StatusUnprocessableEntity, "Update is not a fast forward")
			return
		}
		if _, err := g.gitIn(repo, "", nil, "update-ref", "refs/heads/"+branch, in.SHA, now); err != nil {
			fail(w, http.StatusUnprocessableEntity, "Update is not a fast forward")
			return
		}
		answer(w, http.StatusOK, map[string]any{"ref": "refs/heads/" + branch, "object": map[string]string{"sha": in.SHA}})
	})
}
