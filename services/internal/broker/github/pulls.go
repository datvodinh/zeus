package github

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// Pull is a pull request as GitHub has it now.
type Pull struct {
	Number       int    `json:"number"`
	Title        string `json:"title"`
	URL          string `json:"html_url"`
	State        string `json:"state"`
	Draft        bool   `json:"draft"`
	Merged       bool   `json:"merged"`
	Additions    int32  `json:"additions"`
	Deletions    int32  `json:"deletions"`
	ChangedFiles int32  `json:"changed_files"`
	Head         Branch `json:"head"`
	Base         Branch `json:"base"`
}

// Branch is one side of a pull request.
type Branch struct {
	Ref string `json:"ref"`
	SHA string `json:"sha"`
}

// Lifecycle is open, draft, merged or closed.
func (p *Pull) Lifecycle() string {
	switch {
	case p.Merged:
		return "merged"
	case p.State == "closed":
		return "closed"
	case p.Draft:
		return "draft"
	default:
		return "open"
	}
}

// Pull reads one pull request.
func (r *Repo) Pull(ctx context.Context, n int) (*Pull, error) {
	out := &Pull{}
	if err := r.get(ctx, out, "/pulls/%d", n); err != nil {
		return nil, err
	}
	return out, nil
}

// File is one file of a pull request. GitHub leaves the patch out for a binary file and for one that is too large.
type File struct {
	Path      string `json:"filename"`
	OldPath   string `json:"previous_filename"`
	Status    string `json:"status"`
	Additions int32  `json:"additions"`
	Deletions int32  `json:"deletions"`
	Changes   int32  `json:"changes"`
	Patch     string `json:"patch"`
}

// FilesPage is how many files a page of Files holds.
const FilesPage = 50

// Files is a page (from 1) of what a pull request changes.
func (r *Repo) Files(ctx context.Context, n, page int) ([]File, error) {
	var out []File
	err := r.get(ctx, &out, "/pulls/%d/files?per_page=%d&page=%d", n, FilesPage, page)
	return out, err
}

// Check is one check run or commit status on a commit.
type Check struct {
	Name, State, Detail, URL string
}

// Checks lists the check runs and commit statuses on a commit, as passed, failed, running or skipped.
func (r *Repo) Checks(ctx context.Context, sha string) ([]Check, error) {
	var runs struct {
		Runs []struct {
			Name       string `json:"name"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			URL        string `json:"html_url"`
			Output     struct {
				Title string `json:"title"`
			} `json:"output"`
		} `json:"check_runs"`
	}
	if err := r.get(ctx, &runs, "/commits/%s/check-runs?per_page=100&filter=latest", sha); err != nil {
		return nil, err
	}
	out := make([]Check, 0, len(runs.Runs))
	for _, c := range runs.Runs {
		out = append(out, Check{Name: c.Name, State: checkState(c.Status, c.Conclusion), Detail: c.Output.Title, URL: c.URL})
	}
	var combined struct {
		Statuses []struct {
			Context     string `json:"context"`
			State       string `json:"state"`
			Description string `json:"description"`
			URL         string `json:"target_url"`
		} `json:"statuses"`
	}
	if err := r.get(ctx, &combined, "/commits/%s/status?per_page=100", sha); err != nil {
		return nil, err
	}
	for _, st := range combined.Statuses {
		state := "running"
		switch st.State {
		case "success":
			state = "passed"
		case "failure", "error":
			state = "failed"
		}
		out = append(out, Check{Name: st.Context, State: state, Detail: st.Description, URL: st.URL})
	}
	return out, nil
}

func checkState(status, conclusion string) string {
	if status != "completed" {
		return "running"
	}
	switch conclusion {
	case "success":
		return "passed"
	case "neutral", "skipped", "stale":
		return "skipped"
	default:
		return "failed"
	}
}

// Merge merges a pull request whose head is still sha, with the first way the repository allows: a merge commit, a
// squash, a rebase.
func (r *Repo) Merge(ctx context.Context, n int, sha string) error {
	var repo struct {
		Merge  *bool `json:"allow_merge_commit"`
		Squash *bool `json:"allow_squash_merge"`
	}
	if err := r.get(ctx, &repo, ""); err != nil {
		return err
	}
	method := "rebase"
	switch {
	case repo.Merge == nil || *repo.Merge:
		method = "merge"
	case repo.Squash != nil && *repo.Squash:
		method = "squash"
	}
	path := "/repos/" + r.name + "/pulls/" + strconv.Itoa(n) + "/merge"
	return r.app.do(ctx, http.MethodPut, path, r.auth, map[string]any{"sha": strings.TrimSpace(sha), "merge_method": method}, nil)
}
