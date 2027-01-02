package projects

import (
	"context"
	"slices"

	"example.com/app/shared/common/text"
	"example.com/app/shared/common/who"
	"example.com/app/shared/db/gen/store"
)

// newReadable are the repositories of a settings save the project's agents may not read yet, each in its one spelling
// and once. One that is no repository, or that the GitHub App does not read for this workspace, refuses the save.
func (s *Service) newReadable(ctx context.Context, pr store.Project, named []string) ([]string, error) {
	out := []string{}
	for _, n := range named {
		repo := RepositoryName(n)
		if repo == "" {
			return nil, bad("a repository is owner/name, not %q", n)
		}
		if repo == pr.Repository || slices.Contains(pr.Readable, repo) || slices.Contains(out, repo) {
			continue
		}
		if err := s.host.Readable(ctx, repo); err != nil {
			return nil, err
		}
		out = append(out, repo)
	}
	return out, nil
}

// setReadable adds the repositories newReadable checked and takes back the removed ones.
func (s *Service) setReadable(ctx context.Context, who who.Identity, pr *store.Project, added, named []string) error {
	var removed []string
	for _, n := range named {
		if repo := RepositoryName(n); slices.Contains(pr.Readable, repo) {
			removed = append(removed, repo)
		}
	}
	if len(added)+len(removed) == 0 {
		return nil
	}
	row, err := s.q.SetProjectReadable(ctx, store.SetProjectReadableParams{ID: pr.ID, Added: added, Removed: text.NonNil(removed)})
	if err != nil {
		return err
	}
	pr.Readable = row.Readable
	for _, repo := range added {
		s.host.Audit(ctx, who.UserID, "project.readable.add", map[string]string{"project": pr.ID, "repo": repo})
	}
	for _, repo := range removed {
		s.host.Audit(ctx, who.UserID, "project.readable.remove", map[string]string{"project": pr.ID, "repo": repo})
	}
	if len(added) > 0 {
		s.host.ReadableSet(ctx, who, pr.ID, pr.Readable)
	}
	return nil
}
