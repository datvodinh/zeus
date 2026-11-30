package github

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"example.com/app/services/internal/seam"
)

// Pull reads one pull request.
func (r *Repo) Pull(ctx context.Context, n int) (*seam.Pull, error) {
	out := &seam.Pull{}
	if err := r.get(ctx, out, "/pulls/%d", n); err != nil {
		return nil, err
	}
	return out, nil
}

// Files is a page (from 1) of what a pull request changes.
func (r *Repo) Files(ctx context.Context, n, page int) ([]seam.File, error) {
	var out []seam.File
	err := r.get(ctx, &out, "/pulls/%d/files?per_page=%d&page=%d", n, seam.FilesPage, page)
	return out, err
}

// Checks lists the check runs and commit statuses on a commit, as passed, failed, running or skipped.
func (r *Repo) Checks(ctx context.Context, sha string) ([]seam.Check, error) {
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
	out := make([]seam.Check, 0, len(runs.Runs))
	for _, c := range runs.Runs {
		out = append(out, seam.Check{Name: c.Name, State: checkState(c.Status, c.Conclusion), Detail: c.Output.Title, URL: c.URL})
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
		out = append(out, seam.Check{Name: st.Context, State: state, Detail: st.Description, URL: st.URL})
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
