package codehost

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Pull is a pull request on the fake GitHub; a test changes it as a person on GitHub would.
type Pull struct {
	Title      string           `json:"title"`
	Head       string           `json:"head"`
	Base       string           `json:"base"`
	SHA        string           `json:"sha"`
	Draft      bool             `json:"draft"`
	Closed     bool             `json:"closed"`
	Merged     bool             `json:"merged"`
	Files      []map[string]any `json:"files"`
	Runs       []map[string]any `json:"runs"`
	Statuses   []map[string]any `json:"statuses"`
	MergeError int              `json:"mergeError"`
	SlowMS     int              `json:"slowMs"`
	NoPage     int              `json:"noPage"`
}

// Pulls answers GitHub's pull request, files, checks and merge calls.
type Pulls struct {
	g *Host

	Mu     sync.Mutex
	ByID   map[string]*Pull
	Merges []map[string]any
	Reads  int
	// NoChecks: the app may not read checks (GitHub refuses the token).
	NoChecks bool
	// SquashOnly: the repository allows no merge commits.
	SquashOnly bool
}

func addPulls(g *Host, mux *http.ServeMux) *Pulls {
	p := &Pulls{g: g, ByID: map[string]*Pull{}}
	allowed := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		repo := r.PathValue("o") + "/" + r.PathValue("r")
		if !g.tokenFor(r, repo) {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return "", false
		}
		return repo, true
	}
	at := func(w http.ResponseWriter, r *http.Request) *Pull {
		repo, ok := allowed(w, r)
		if !ok {
			return nil
		}
		p.Mu.Lock()
		defer p.Mu.Unlock()
		p.Reads++
		if f := p.ByID[repo+"#"+r.PathValue("n")]; f != nil {
			// A pushed branch moves its pull request's head.
			if g.Git && !f.Merged && !f.Closed {
				if sha := g.branchSHA(repo, f.Head); sha != "" {
					f.SHA = sha
				}
			}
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
		for _, x := range f.Files {
			add += count(x["additions"])
			del += count(x["deletions"])
		}
		state := "open"
		if f.Closed || f.Merged {
			state = "closed"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"number": n, "title": f.Title, "html_url": fmt.Sprintf("%s/%s/%s/pull/%d", g.Srv.URL, r.PathValue("o"), r.PathValue("r"), n),
			"state": state, "draft": f.Draft, "merged": f.Merged, "additions": add, "deletions": del, "changed_files": len(f.Files),
			"head": map[string]string{"ref": f.Head, "sha": f.SHA}, "base": map[string]string{"ref": f.Base, "sha": "base0"},
		})
	})
	mux.HandleFunc("GET /repos/{o}/{r}/pulls/{n}/files", func(w http.ResponseWriter, r *http.Request) {
		f := at(w, r)
		if f == nil {
			return
		}
		files := f.Files
		if g.Git && len(files) == 0 {
			files = g.diffFiles(r.PathValue("o")+"/"+r.PathValue("r"), f.Base, f.Head)
		}
		per, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		time.Sleep(time.Duration(f.SlowMS) * time.Millisecond)
		if page == f.NoPage {
			http.Error(w, `{"message":"Server Error"}`, http.StatusBadGateway)
			return
		}
		from := min((page-1)*per, len(files))
		_ = json.NewEncoder(w).Encode(files[from:min(from+per, len(files))])
	})
	commit := func(w http.ResponseWriter, r *http.Request) *Pull {
		if _, ok := allowed(w, r); !ok {
			return nil
		}
		p.Mu.Lock()
		defer p.Mu.Unlock()
		for _, f := range p.ByID {
			if f.SHA == r.PathValue("sha") {
				c := *f
				return &c
			}
		}
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		return nil
	}
	mux.HandleFunc("GET /repos/{o}/{r}/commits/{sha}/check-runs", func(w http.ResponseWriter, r *http.Request) {
		if f := commit(w, r); f != nil {
			_ = json.NewEncoder(w).Encode(map[string]any{"total_count": len(f.Runs), "check_runs": append([]map[string]any{}, f.Runs...)})
		}
	})
	mux.HandleFunc("GET /repos/{o}/{r}/commits/{sha}/status", func(w http.ResponseWriter, r *http.Request) {
		if f := commit(w, r); f != nil {
			_ = json.NewEncoder(w).Encode(map[string]any{"state": "pending", "statuses": append([]map[string]any{}, f.Statuses...)})
		}
	})
	mux.HandleFunc("PUT /repos/{o}/{r}/pulls/{n}/merge", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := allowed(w, r)
		if !ok {
			return
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		p.Mu.Lock()
		defer p.Mu.Unlock()
		f := p.ByID[repo+"#"+r.PathValue("n")]
		switch {
		case f.MergeError != 0:
			http.Error(w, `{"message":"Required review is missing"}`, f.MergeError)
			return
		case in["sha"] != f.SHA:
			http.Error(w, `{"message":"Head branch was modified"}`, http.StatusConflict)
			return
		}
		if g.Git {
			if sha := g.branchSHA(repo, f.Head); sha != "" && in["sha"] != sha {
				http.Error(w, `{"message":"Head branch was modified"}`, http.StatusConflict)
				return
			}
			conflict, err := g.mergeBranches(repo, f.Head, f.Base, fmt.Sprintf("Merge pull request #%s from %s", r.PathValue("n"), f.Head))
			switch {
			case conflict:
				http.Error(w, `{"message":"Pull Request is not mergeable"}`, http.StatusMethodNotAllowed)
				return
			case err != nil:
				msg, _ := json.Marshal(map[string]string{"message": err.Error()})
				http.Error(w, string(msg), http.StatusInternalServerError)
				return
			}
		}
		f.Merged = true
		in["repo"], in["number"] = repo, r.PathValue("n")
		p.Merges = append(p.Merges, in)
		_, _ = fmt.Fprint(w, `{"merged":true}`)
	})
	return p
}

// Put sets a pull request and Change edits one.
func (p *Pulls) Put(id string, f Pull) {
	p.Mu.Lock()
	defer p.Mu.Unlock()
	p.ByID[id] = &f
}

func (p *Pulls) Change(id string, f func(*Pull)) {
	p.Mu.Lock()
	defer p.Mu.Unlock()
	f(p.ByID[id])
}

// Run is a check run.
func Run(name, status, conclusion, title string) map[string]any {
	return map[string]any{"name": name, "status": status, "conclusion": conclusion, "html_url": "https://ci.example.com/" + name, "output": map[string]any{"title": title}}
}

// File is a changed file.
func File(path, status string, add, del int, patch string) map[string]any {
	m := map[string]any{"filename": path, "status": status, "additions": add, "deletions": del, "changes": add + del}
	if patch != "" {
		m["patch"] = patch
	}
	return m
}

func count(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

// repoAllows is a repository's answer, with perms (its `permissions` member and comma, or nothing) at its end.
func repoAllows(p *Pulls, perms string) string {
	p.Mu.Lock()
	defer p.Mu.Unlock()
	if p.SquashOnly {
		return `{"default_branch":"main","allow_merge_commit":false,"allow_squash_merge":true` + perms + `}`
	}
	return `{"default_branch":"main","allow_merge_commit":true,"allow_squash_merge":true` + perms + `}`
}

func asksChecks(perms map[string]string) bool {
	_, ok := perms["checks"]
	return ok && !strings.Contains(perms["checks"], "write")
}

// diffFiles is what a pull request from head into base changes, as GitHub lists it, read from the bare repository.
func (g *Host) diffFiles(repo, base, head string) []map[string]any {
	out, err := exec.Command("git", "-C", g.bare(repo), "diff", "--name-status", base+"..."+head).Output()
	if err != nil {
		return nil
	}
	var files []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		st, name, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		status := map[string]string{"A": "added", "D": "removed"}[st]
		if status == "" {
			status = "modified"
		}
		files = append(files, map[string]any{"filename": name, "status": status})
	}
	return files
}
