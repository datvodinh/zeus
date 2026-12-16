package github

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"path"
	"strings"

	"example.com/app/shared/seam"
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
	if err := r.checkBases(ctx, head.Tree.SHA, changes); err != nil {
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

// ListFiles is every file under prefix on branch, with its git blob SHA. Only the folder that holds prefix is
// listed whole, so a big repository's other folders do not count against GitHub's limit.
func (r *Repo) ListFiles(ctx context.Context, branch, prefix string) (map[string]string, error) {
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	// A branch name with a slash is not a tree id GitHub takes: its commit is.
	if err := r.get(ctx, &ref, "/git/ref/heads/%s", escapeRef(branch)); err != nil {
		return nil, err
	}
	dir := strings.TrimSuffix(prefix, "/")
	if !strings.HasSuffix(prefix, "/") {
		dir = path.Dir(prefix)
	}
	if dir == "." {
		dir = ""
	}
	files, err := r.filesIn(ctx, ref.Object.SHA, dir)
	if err != nil {
		return nil, err
	}
	for p := range files {
		if !strings.HasPrefix(p, prefix) {
			delete(files, p)
		}
	}
	return files, nil
}

// Blob is the bytes of the blob sha.
func (r *Repo) Blob(ctx context.Context, sha string) ([]byte, error) {
	var b struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := r.get(ctx, &b, "/git/blobs/%s", url.PathEscape(sha)); err != nil {
		return nil, err
	}
	if b.Encoding != "base64" {
		return nil, errors.New("a blob GitHub did not answer in base64: " + sha)
	}
	return base64.StdEncoding.DecodeString(strings.ReplaceAll(b.Content, "\n", ""))
}

type treeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
}

// tree lists a tree, or a commit's, one level or all of it.
func (r *Repo) tree(ctx context.Context, sha string, recursive bool) ([]treeEntry, error) {
	var t struct {
		Tree      []treeEntry `json:"tree"`
		Truncated bool        `json:"truncated"`
	}
	query := ""
	if recursive {
		query = "?recursive=1"
	}
	if err := r.get(ctx, &t, "/git/trees/%s%s", url.PathEscape(sha), query); err != nil {
		return nil, err
	}
	if t.Truncated {
		return nil, errors.New("the repository's tree is too big for GitHub to list whole")
	}
	return t.Tree, nil
}

// filesIn is every file under dir of a tree (or a commit's), its whole path to its blob SHA: none when the tree
// has no such folder.
func (r *Repo) filesIn(ctx context.Context, root, dir string) (map[string]string, error) {
	sha := root
	if dir != "" {
		for seg := range strings.SplitSeq(dir, "/") {
			entries, err := r.tree(ctx, sha, false)
			if err != nil {
				return nil, err
			}
			sha = ""
			for _, e := range entries {
				if e.Path == seg && e.Type == "tree" {
					sha = e.SHA
					break
				}
			}
			if sha == "" {
				return map[string]string{}, nil
			}
		}
	}
	entries, err := r.tree(ctx, sha, true)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, e := range entries {
		if e.Type == "blob" {
			if dir != "" {
				e.Path = dir + "/" + e.Path
			}
			out[e.Path] = e.SHA
		}
	}
	return out, nil
}

// checkBases refuses changes made from a version of their file the tree no longer has (ErrStale).
func (r *Repo) checkBases(ctx context.Context, tree string, changes []seam.FileChange) error {
	have := map[string]string{}
	listed := map[string]bool{}
	for _, c := range changes {
		if c.Base == "" {
			continue
		}
		top, _, nested := strings.Cut(c.Path, "/")
		if !nested {
			top = ""
		}
		if !listed[top] {
			listed[top] = true
			files, err := r.filesIn(ctx, tree, top)
			if err != nil {
				return err
			}
			maps.Copy(have, files)
		}
		now, ok := have[c.Path]
		if !ok {
			now = seam.NoFile
		}
		if now != c.Base {
			return fmt.Errorf("%w: %s", seam.ErrStale, c.Path)
		}
	}
	return nil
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
