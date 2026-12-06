package github

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"example.com/app/services/internal/seam"
)

// DefaultBranch is the repository's default branch.
func (r *Repo) DefaultBranch(ctx context.Context) (string, error) {
	var repo struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := r.get(ctx, &repo, ""); err != nil {
		return "", err
	}
	return repo.DefaultBranch, nil
}

// Branch makes branch from the head of the default branch, unless it is there already.
func (r *Repo) Branch(ctx context.Context, branch string) error {
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	err := r.get(ctx, &ref, "/git/ref/heads/%s", escapeRef(branch))
	if err == nil {
		return nil
	}
	if ge, ok := errors.AsType[*seam.GitHubError](err); !ok || ge.Status != http.StatusNotFound {
		return err
	}
	base, err := r.DefaultBranch(ctx)
	if err != nil {
		return err
	}
	if err := r.get(ctx, &ref, "/git/ref/heads/%s", escapeRef(base)); err != nil {
		return err
	}
	err = r.app.do(ctx, http.MethodPost, "/repos/"+r.name+"/git/refs", r.auth,
		map[string]any{"ref": "refs/heads/" + branch, "sha": ref.Object.SHA}, nil)
	// Made by someone else meanwhile.
	if ge, ok := errors.AsType[*seam.GitHubError](err); ok && ge.Status == http.StatusUnprocessableEntity {
		return nil
	}
	return err
}

// Ahead is how many commits head has that base does not.
func (r *Repo) Ahead(ctx context.Context, base, head string) (int, error) {
	var c struct {
		AheadBy int `json:"ahead_by"`
	}
	err := r.get(ctx, &c, "/compare/%s...%s", escapeRef(base), escapeRef(head))
	return c.AheadBy, err
}

// OpenPull is the number of the open pull request from head into base, or 0 when there is none.
func (r *Repo) OpenPull(ctx context.Context, head, base string) (int, error) {
	owner, _, _ := strings.Cut(r.name, "/")
	var pulls []struct {
		Number int `json:"number"`
	}
	q := url.Values{"state": {"open"}, "head": {owner + ":" + head}, "base": {base}}
	if err := r.get(ctx, &pulls, "/pulls?%s", q.Encode()); err != nil {
		return 0, err
	}
	if len(pulls) == 0 {
		return 0, nil
	}
	return pulls[0].Number, nil
}

// escapeRef escapes each part of a branch name for a URL path, keeping its slashes.
func escapeRef(ref string) string {
	parts := strings.Split(ref, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}
