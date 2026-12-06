package projects

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
)

// RepositoryName is owner/name in lower case, or "" when r is not one: a GitHub repository by its full name, with
// or without ".git" and slashes around it.
func RepositoryName(r string) string {
	r = strings.ToLower(strings.Trim(strings.TrimSuffix(strings.TrimSpace(r), ".git"), "/"))
	owner, name, ok := strings.Cut(r, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") || strings.ContainsAny(r, " \t\n:@") {
		return ""
	}
	return r
}

// freeRepository is the repository a new project names, in its one spelling: required, owner/name, and no other
// project's here (the broker checks the projects other computers hold).
func (s *Service) freeRepository(ctx context.Context, named string) (string, error) {
	if strings.TrimSpace(named) == "" {
		return "", wire.Errf("repository_required", "a project needs one GitHub repository: name one or make one")
	}
	repo := RepositoryName(named)
	if repo == "" {
		return "", bad("a repository is owner/name, not %q", named)
	}
	other, err := s.q.ProjectByRepository(ctx, repo)
	if err == nil {
		return "", wire.Errf("repository_taken", "%s belongs to another project (%s): a repository belongs to one project", repo, other)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return repo, nil
}

// takeRepository gives a project that has none the repository named. A project that has one keeps it, and old is
// updated to what is stored.
func (s *Service) takeRepository(ctx context.Context, old *store.Project, named string) error {
	if strings.TrimSpace(named) == "" {
		return nil
	}
	if old.Repository != "" {
		if RepositoryName(named) == old.Repository {
			return nil
		}
		return wire.Errf("repository_fixed", "%s keeps its repository %s", old.Name, old.Repository)
	}
	repo, err := s.freeRepository(ctx, named)
	if err != nil {
		return err
	}
	if err := s.host.Repository(ctx, repo, false); err != nil {
		return err
	}
	pr, err := s.q.SetProjectRepository(ctx, store.SetProjectRepositoryParams{ID: old.ID, Repository: repo})
	if err != nil {
		return err
	}
	*old = pr
	return nil
}
