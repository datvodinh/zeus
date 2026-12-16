package remote

import (
	"context"

	"example.com/app/shared/seam"
)

// repoFake notes each call with the repository and the token it was made with.
type repoFake struct {
	c           *control
	repo, token string
}

func (r *repoFake) note(format string, args ...any) {
	r.c.note("["+r.repo+" "+r.token+"] "+format, args...)
}

func (r *repoFake) Open(_ context.Context, p seam.NewPull) (seam.Opened, error) {
	r.note("open %s>%s %q %q draft=%v", p.Head, p.Base, p.Title, p.Body, p.Draft)
	return seam.Opened{Number: 7, URL: "https://github.com/o/r/pull/7"}, r.c.err
}

func (r *repoFake) Pull(_ context.Context, n int) (*seam.Pull, error) {
	r.note("pull %d", n)
	if r.c.err != nil {
		return nil, r.c.err
	}
	return &seam.Pull{Number: n, Title: "Fix", State: "open", Additions: 3, Head: seam.Branch{Ref: "fix", SHA: "abc"}}, nil
}

func (r *repoFake) Files(_ context.Context, n, page int) ([]seam.File, error) {
	r.note("files %d page %d", n, page)
	return []seam.File{{Path: "b.go", OldPath: "a.go", Status: "renamed", Patch: "@@"}}, r.c.err
}

func (r *repoFake) Checks(_ context.Context, sha string) ([]seam.Check, error) {
	r.note("checks %s", sha)
	return []seam.Check{{Name: "ci", State: "failed", Detail: "lint", URL: "u"}}, r.c.err
}

func (r *repoFake) Merge(_ context.Context, n int, sha string) error {
	r.note("merge %d %s", n, sha)
	return r.c.err
}

func (r *repoFake) CanPush(context.Context) (bool, error) {
	r.note("can_push")
	return true, r.c.err
}

func (r *repoFake) DefaultBranch(context.Context) (string, error) {
	r.note("default_branch")
	return "main", r.c.err
}

func (r *repoFake) Branch(_ context.Context, branch string) error {
	r.note("branch %s", branch)
	return r.c.err
}

func (r *repoFake) Ahead(_ context.Context, base, head string) (int, error) {
	r.note("ahead %s %s", base, head)
	return 4, r.c.err
}

func (r *repoFake) OpenPull(_ context.Context, head, base string) (int, error) {
	r.note("open_pull %s %s", head, base)
	return 9, r.c.err
}

func (r *repoFake) ReadFile(_ context.Context, branch, path string) ([]byte, bool, error) {
	r.note("read %s %s", branch, path)
	if path == "missing" {
		return nil, false, r.c.err
	}
	return []byte{0, 1, 0xff}, true, r.c.err
}

func (r *repoFake) Commit(_ context.Context, branch, message string, changes []seam.FileChange) (string, error) {
	for _, ch := range changes {
		r.note("commit %s %q %s %q delete=%v base=%s", branch, message, ch.Path, ch.Body, ch.Delete, ch.Base)
	}
	return "sha1", r.c.err
}

func (r *repoFake) Blob(_ context.Context, sha string) ([]byte, error) {
	r.note("blob %s", sha)
	return []byte{0xff, 0, 1}, r.c.err
}

func (r *repoFake) ListFiles(_ context.Context, branch, prefix string) (map[string]string, error) {
	r.note("list %s %s", branch, prefix)
	return map[string]string{prefix + "a": "blob1"}, r.c.err
}

func (r *repoFake) BranchFrom(_ context.Context, branch, from string) error {
	r.note("branch_from %s %s", branch, from)
	return r.c.err
}

func (r *repoFake) Close(_ context.Context, n int) error {
	r.note("close %d", n)
	return r.c.err
}
