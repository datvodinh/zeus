package github

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"example.com/app/services/internal/seam"
)

// ReadFile is a file as branch has it; found is false when the branch has no such file.
func (r *Repo) ReadFile(ctx context.Context, branch, path string) (body []byte, found bool, err error) {
	var f struct {
		Type     string `json:"type"`
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	err = r.get(ctx, &f, "/contents/%s?%s", escapeRef(path), url.Values{"ref": {branch}}.Encode())
	if ge, ok := errors.AsType[*seam.GitHubError](err); ok && ge.Status == http.StatusNotFound {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if f.Type != "file" || f.Encoding != "base64" {
		return nil, false, errors.New("not a file GitHub answers whole: " + path)
	}
	body, err = base64.StdEncoding.DecodeString(strings.ReplaceAll(f.Content, "\n", ""))
	return body, err == nil, err
}

// Commit puts changes on branch as one commit on its head, by the App: a tree on the head's, a commit, and the ref
// moved forward only. ErrMoved when the branch moved meanwhile; the caller commits again.
func (r *Repo) Commit(ctx context.Context, branch, message string, changes []seam.FileChange) (string, error) {
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := r.get(ctx, &ref, "/git/ref/heads/%s", escapeRef(branch)); err != nil {
		return "", err
	}
	var head struct {
		Tree struct {
			SHA string `json:"sha"`
		} `json:"tree"`
	}
	if err := r.get(ctx, &head, "/git/commits/%s", ref.Object.SHA); err != nil {
		return "", err
	}
	entries := make([]map[string]any, 0, len(changes))
	for _, c := range changes {
		e := map[string]any{"path": c.Path, "mode": "100644", "type": "blob"}
		if c.Delete {
			e["sha"] = nil
		} else {
			e["content"] = string(c.Body)
		}
		entries = append(entries, e)
	}
	var tree, commit struct {
		SHA string `json:"sha"`
	}
	base := "/repos/" + r.name + "/git/"
	if err := r.app.do(ctx, http.MethodPost, base+"trees", r.auth, map[string]any{"base_tree": head.Tree.SHA, "tree": entries}, &tree); err != nil {
		return "", err
	}
	if err := r.app.do(ctx, http.MethodPost, base+"commits", r.auth,
		map[string]any{"message": message, "tree": tree.SHA, "parents": []string{ref.Object.SHA}}, &commit); err != nil {
		return "", err
	}
	err := r.app.do(ctx, http.MethodPatch, base+"refs/heads/"+escapeRef(branch), r.auth, map[string]any{"sha": commit.SHA, "force": false}, nil)
	if ge, ok := errors.AsType[*seam.GitHubError](err); ok && ge.Status == http.StatusUnprocessableEntity {
		return "", seam.ErrMoved
	}
	return commit.SHA, err
}

// ListFiles is every file under prefix on branch, with its git blob SHA.
func (r *Repo) ListFiles(ctx context.Context, branch, prefix string) (map[string]string, error) {
	var tree struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
			SHA  string `json:"sha"`
		} `json:"tree"`
		Truncated bool `json:"truncated"`
	}
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	// A branch name with a slash is not a tree id GitHub takes: its commit is.
	if err := r.get(ctx, &ref, "/git/ref/heads/%s", escapeRef(branch)); err != nil {
		return nil, err
	}
	if err := r.get(ctx, &tree, "/git/trees/%s?recursive=1", ref.Object.SHA); err != nil {
		return nil, err
	}
	if tree.Truncated {
		return nil, errors.New("the repository's tree is too big for GitHub to list whole")
	}
	out := map[string]string{}
	for _, e := range tree.Tree {
		if e.Type == "blob" && strings.HasPrefix(e.Path, prefix) {
			out[e.Path] = e.SHA
		}
	}
	return out, nil
}

// BranchFrom makes branch at the head of from, unless it is there already.
func (r *Repo) BranchFrom(ctx context.Context, branch, from string) error {
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := r.get(ctx, &ref, "/git/ref/heads/%s", escapeRef(from)); err != nil {
		return err
	}
	err := r.app.do(ctx, http.MethodPost, "/repos/"+r.name+"/git/refs", r.auth,
		map[string]any{"ref": "refs/heads/" + branch, "sha": ref.Object.SHA}, nil)
	if ge, ok := errors.AsType[*seam.GitHubError](err); ok && ge.Status == http.StatusUnprocessableEntity {
		return nil
	}
	return err
}

// Close closes a pull request without merging it.
func (r *Repo) Close(ctx context.Context, n int) error {
	return r.app.do(ctx, http.MethodPatch, fmt.Sprintf("/repos/%s/pulls/%d", r.name, n), r.auth, map[string]any{"state": "closed"}, nil)
}
