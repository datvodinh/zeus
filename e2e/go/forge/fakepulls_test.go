package forge

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// fakePull is a pull request on the fake GitHub; a test changes it as a person on GitHub would.
type fakePull struct {
	title, head, base, sha string
	draft, closed, merged  bool
	files                  []map[string]any
	runs                   []map[string]any
	statuses               []map[string]any
	mergeError             int
}

// fakePulls answers GitHub's pull request, files, checks and merge calls.
type fakePulls struct {
	g *fakeGitHub

	mu     sync.Mutex
	byID   map[string]*fakePull
	merges []map[string]any
	reads  int
	// noChecks: the app may not read checks (GitHub refuses the token).
	noChecks bool
	// squashOnly: the repository allows no merge commits.
	squashOnly bool
}

func addPulls(g *fakeGitHub, mux *http.ServeMux) *fakePulls {
	p := &fakePulls{g: g, byID: map[string]*fakePull{}}
	allowed := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		repo := r.PathValue("o") + "/" + r.PathValue("r")
		if !g.tokenFor(r, repo) {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return "", false
		}
		return repo, true
	}
	at := func(w http.ResponseWriter, r *http.Request) *fakePull {
		repo, ok := allowed(w, r)
		if !ok {
			return nil
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		p.reads++
		if f := p.byID[repo+"#"+r.PathValue("n")]; f != nil {
			c := *f
			return &c
		}
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		return nil
	}
	mux.HandleFunc("GET /repos/{o}/{r}/pulls/{n}", func(w http.ResponseWriter, r *http.Request) {
		f := at(w, r)
		if f == nil {
			return
		}
		n, _ := strconv.Atoi(r.PathValue("n"))
		add, del := 0, 0
		for _, x := range f.files {
			add += x["additions"].(int)
			del += x["deletions"].(int)
		}
		state := "open"
		if f.closed || f.merged {
			state = "closed"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"number": n, "title": f.title, "html_url": fmt.Sprintf("%s/%s/%s/pull/%d", g.srv.URL, r.PathValue("o"), r.PathValue("r"), n),
			"state": state, "draft": f.draft, "merged": f.merged, "additions": add, "deletions": del, "changed_files": len(f.files),
			"head": map[string]string{"ref": f.head, "sha": f.sha}, "base": map[string]string{"ref": f.base, "sha": "base0"},
		})
	})
	mux.HandleFunc("GET /repos/{o}/{r}/pulls/{n}/files", func(w http.ResponseWriter, r *http.Request) {
		f := at(w, r)
		if f == nil {
			return
		}
		per, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		from := min((page-1)*per, len(f.files))
		_ = json.NewEncoder(w).Encode(f.files[from:min(from+per, len(f.files))])
	})
	commit := func(w http.ResponseWriter, r *http.Request) *fakePull {
		if _, ok := allowed(w, r); !ok {
			return nil
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		for _, f := range p.byID {
			if f.sha == r.PathValue("sha") {
				c := *f
				return &c
			}
		}
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		return nil
	}
	mux.HandleFunc("GET /repos/{o}/{r}/commits/{sha}/check-runs", func(w http.ResponseWriter, r *http.Request) {
		if f := commit(w, r); f != nil {
			_ = json.NewEncoder(w).Encode(map[string]any{"total_count": len(f.runs), "check_runs": append([]map[string]any{}, f.runs...)})
		}
	})
	mux.HandleFunc("GET /repos/{o}/{r}/commits/{sha}/status", func(w http.ResponseWriter, r *http.Request) {
		if f := commit(w, r); f != nil {
			_ = json.NewEncoder(w).Encode(map[string]any{"state": "pending", "statuses": append([]map[string]any{}, f.statuses...)})
		}
	})
	mux.HandleFunc("PUT /repos/{o}/{r}/pulls/{n}/merge", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := allowed(w, r)
		if !ok {
			return
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		p.mu.Lock()
		defer p.mu.Unlock()
		f := p.byID[repo+"#"+r.PathValue("n")]
		switch {
		case f.mergeError != 0:
			http.Error(w, `{"message":"Required review is missing"}`, f.mergeError)
			return
		case in["sha"] != f.sha:
			http.Error(w, `{"message":"Head branch was modified"}`, http.StatusConflict)
			return
		}
		f.merged = true
		in["repo"], in["number"] = repo, r.PathValue("n")
		p.merges = append(p.merges, in)
		_, _ = fmt.Fprint(w, `{"merged":true}`)
	})
	return p
}

// put sets a pull request; change edits one.
func (p *fakePulls) put(id string, f fakePull) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.byID[id] = &f
}

func (p *fakePulls) change(id string, f func(*fakePull)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	f(p.byID[id])
}

func run(name, status, conclusion, title string) map[string]any {
	return map[string]any{"name": name, "status": status, "conclusion": conclusion, "html_url": "https://ci.example.com/" + name, "output": map[string]any{"title": title}}
}

func file(path, status string, add, del int, patch string) map[string]any {
	m := map[string]any{"filename": path, "status": status, "additions": add, "deletions": del, "changes": add + del}
	if patch != "" {
		m["patch"] = patch
	}
	return m
}

func repoAllows(p *fakePulls) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.squashOnly {
		return `{"default_branch":"main","allow_merge_commit":false,"allow_squash_merge":true}`
	}
	return `{"default_branch":"main","allow_merge_commit":true,"allow_squash_merge":true}`
}

func asksChecks(perms map[string]string) bool {
	_, ok := perms["checks"]
	return ok && !strings.Contains(perms["checks"], "write")
}
