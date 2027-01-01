package forge

import (
	"context"
	"errors"
	"strings"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Repository checks that a project may keep its work and state in repo: the broker has a GitHub App, and the App
// reaches the repository and may push to it. With makeIt it first makes the repository, private, through the App.
func (s *Service) Repository(ctx context.Context, repo string, makeIt bool) error {
	if _, _, ok := s.gh.App(); !ok {
		return wire.Errf("no_github_app", "this server has no GitHub App: a project keeps its work and its state in a GitHub repository, so set one up first")
	}
	if makeIt {
		owner, name, _ := strings.Cut(repo, "/")
		err := s.gh.MakeRepository(ctx, owner, name)
		if errors.Is(err, seam.ErrRepositoryExists) {
			return wire.Errf("repository_exists", "%s exists on GitHub already: name it instead of making it", repo)
		}
		if err != nil {
			return wire.Errf("repository_unreachable", "could not make %s: %v", repo, err)
		}
	}
	// GitHub mints contents write only where the App may push, and leaves `permissions` out of a repository read
	// with an installation token: the token and the branch written with it are the check.
	if _, _, err := s.gh.AppToken(ctx, []string{repo}); err != nil {
		return wire.Errf("repository_unreachable", "the GitHub App cannot push to %s: give it write access on GitHub (%v)", repo, err)
	}
	if err := s.startIntegration(ctx, repo); err != nil {
		return wire.Errf("repository_unreachable", "the GitHub App cannot write to %s: %v", repo, err)
	}
	return nil
}

// Readable checks that a project's agents can be given repo to read: the App reaches it for this workspace.
func (s *Service) Readable(ctx context.Context, repo string) error {
	if _, _, ok := s.gh.App(); !ok {
		return wire.Errf("no_github_app", "this server has no GitHub App: agents read a private repository through it, so set one up first")
	}
	if _, _, err := s.gh.ReadToken(ctx, []string{repo}); err != nil {
		return wire.Errf("repository_unreachable", "the GitHub App cannot read %s: give it access on GitHub (%v)", repo, err)
	}
	return nil
}

// Repositories is what New Project lists: the repositories the App reaches for this workspace. The broker marks
// the ones a project has already, since it alone sees every project.
func (s *Service) Repositories(ctx context.Context) (*pb.Repositories, error) {
	if _, _, ok := s.gh.App(); !ok {
		return &pb.Repositories{}, nil
	}
	repos, owners, err := s.gh.Repositories(ctx)
	if err != nil {
		return nil, err
	}
	out := &pb.Repositories{App: true, Owners: owners}
	for _, r := range repos {
		out.Repositories = append(out.Repositories, &pb.Repository{Name: repoName(r.Name), Private: r.Private})
	}
	return out, nil
}

// projectCredential is the credential for a project's own clone, kept by the computer that runs its coordinator
// and by its standby. Those computers alone get it, and only for the project's one repository.
func (s *Service) projectCredential(ctx context.Context, d *computers.Machine, project string) (*pb.GitCredential, error) {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return nil, wire.Missing(err, "no such project")
	}
	if d.ID == "" || (pr.CoordinatorMachine != d.ID && pr.CoordinatorStandby != d.ID) {
		s.host.Audit(ctx, "machine:"+d.ID, "git.credential_refused", map[string]string{"project": project})
		return &pb.GitCredential{}, nil
	}
	webURL, _, ok := s.gh.App()
	if !ok || pr.Repository == "" {
		return &pb.GitCredential{}, nil
	}
	value, expires, err := s.gh.ReadToken(ctx, []string{pr.Repository})
	if err != nil {
		s.logger.Warn("github token", "repo", pr.Repository, "err", err)
		return &pb.GitCredential{}, nil
	}
	s.host.Audit(ctx, "machine:"+d.ID, "git.credential", map[string]string{"project": project, "repo": pr.Repository})
	return &pb.GitCredential{
		Username: "x-access-token", Password: value, ExpiresMs: expires.UnixMilli(),
		Url: strings.TrimRight(webURL, "/") + "/" + pr.Repository + ".git",
	}, nil
}
