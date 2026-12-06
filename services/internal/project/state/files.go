package state

import (
	"context"
	"crypto/sha1" //nolint:gosec // git names a blob by its SHA-1; this is that name, not a security check
	"encoding/hex"
	"fmt"
	"strings"

	"example.com/app/services/internal/common/secrets"
	"example.com/app/services/internal/common/stategit"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/seam"
)

// BlobSHA is the name git gives a file with this body: what ListFiles answers for it.
func BlobSHA(body []byte) string {
	h := sha1.New() //nolint:gosec // see the import
	_, _ = fmt.Fprintf(h, "blob %d\x00", len(body))
	_, _ = h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// Slug is a file name from a title: lower case words and dashes, at most 48 characters; empty when it has no letter
// or digit.
func Slug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 48 {
		s = strings.Trim(s[:48], "-")
	}
	return s
}

// Listing is the files under a folder of .zeus/ at the integration branch's head, path to blob SHA, and the paths
// with a write still waiting, taken before the head was read: a file not at the head that waits is not gone.
type Listing struct {
	Files   map[string]string
	Waiting map[string]bool
}

// List reads the files under prefix (a path under .zeus/) at the head of the project's integration branch.
func (s *Service) List(ctx context.Context, project, prefix string) (Listing, error) {
	out := Listing{Waiting: map[string]bool{}}
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return out, err
	}
	if pr.Repository == "" {
		return out, ErrNoRepository
	}
	rows, err := s.q.PendingStateChanges(ctx, project)
	if err != nil {
		return out, err
	}
	for _, c := range rows {
		out.Waiting[c.Path] = true
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	r, err := s.host.Repo(ctx, pr.Repository)
	if err != nil {
		return out, err
	}
	out.Files, err = r.ListFiles(ctx, stategit.IntegrationBranch, prefix)
	return out, err
}

// Proposal is a change to .zeus/ offered as a pull request into the integration branch, for the coordinator to merge
// or close: what a worker proposes for memory (D7).
type Proposal struct {
	Branch, Path, Message, Title, Body string
	File                               []byte
}

// Propose opens a pull request with the file on its own branch, made from the integration branch, and answers its
// number. A file that holds a secret is refused.
func (s *Service) Propose(ctx context.Context, project string, p Proposal) (int, error) {
	if err := s.checkPath(p.Path); err != nil {
		return 0, err
	}
	if secrets.Match(p.File) {
		return 0, wire.Errf("secret_in_state", "%s holds what looks like a secret: state is committed to git, so it is refused", p.Path)
	}
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return 0, wire.Errf("not_found", "no such project")
	}
	if pr.Repository == "" {
		return 0, ErrNoRepository
	}
	ctx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	r, err := s.host.Repo(ctx, pr.Repository)
	if err != nil {
		return 0, err
	}
	if err := r.BranchFrom(ctx, p.Branch, stategit.IntegrationBranch); err != nil {
		return 0, err
	}
	if _, err := r.Commit(ctx, p.Branch, p.Message, []seam.FileChange{{Path: p.Path, Body: p.File}}); err != nil {
		return 0, err
	}
	op, err := r.Open(ctx, seam.NewPull{Head: p.Branch, Base: stategit.IntegrationBranch, Title: p.Title, Body: strings.TrimSpace(p.Body)})
	if err != nil {
		return 0, err
	}
	return op.Number, nil
}

// Close closes a proposal's pull request without merging it.
func (s *Service) Close(ctx context.Context, project string, number int) error {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil || pr.Repository == "" {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	r, err := s.host.Repo(ctx, pr.Repository)
	if err != nil {
		return err
	}
	return r.Close(ctx, number)
}
