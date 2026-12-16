package remote

import (
	"context"
	"path"
	"strings"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/seam"
)

// writing are the repository calls that change a repository.
var writing = map[string]bool{
	"github.repo.open": true, "github.repo.merge": true, "github.repo.branch": true, "github.repo.commit": true,
	"github.repo.branch_from": true, "github.repo.close": true,
}

// writes refuses to write repo for host unless Writes lets it.
func (s *Server) writes(ctx context.Context, host, repo string) error {
	if s.Writes == nil || host == "" {
		return nil
	}
	return s.Writes(ctx, host, strings.ToLower(repo))
}

// standToken stands in for a GitHub token host asked for. A write token never leaves the broker: on its way to a
// computer it is one that only reads, and the broker keeps the write one for host's own calls through it.
func (s *Server) standToken(ctx context.Context, host, to string, repos []string, value string) string {
	what := "github token " + strings.Join(repos, " ")
	if to == "" || value == "" {
		return s.stand(ctx, host, to, what, value)
	}
	read, _, _ := s.GitHub.ReadToken(ctx, repos)
	if s.Audit != nil {
		s.Audit(ctx, "machine:"+host, "secret.grant", map[string]string{"what": what + " (reads)", "machine": to})
	}
	return s.Stands.StandOut(host, to, value, read)
}

// pushPermit is a permit for the computer the question is for to push refs (branches) of repo through the broker's
// gate. Only the computer that may write repo grants one.
func (s *Server) pushPermit(ctx context.Context, host, to, repo string, refs []string) (string, error) {
	repo = strings.ToLower(repo)
	switch {
	case s.Permits == nil:
		return "", wire.Errf("unavailable", "this broker has no gate for pushes")
	case to == "":
		return "", wire.Errf("forbidden", "a permit to push is given only to a computer")
	case strings.Count(repo, "/") != 1 || len(refs) == 0:
		return "", wire.Errf("bad_request", "a permit names a repository (owner/name) and its branches")
	}
	for _, ref := range refs {
		if !strings.HasPrefix(ref, "refs/heads/") || path.Clean(ref) != ref {
			return "", wire.Errf("bad_request", "a permit names branches only: %q", ref)
		}
	}
	if err := s.writes(ctx, host, repo); err != nil {
		return "", err
	}
	return s.stand(ctx, host, to, "push permit "+repo+" "+strings.Join(refs, " "), s.Permits.Issue(to, repo, refs)), nil
}

// stateOnly refuses a commit with a file outside the state folder: a project's computer commits only the project's
// own state, and code reaches a repository only through a thread's pushes and the merges of its pull requests.
func stateOnly(changes []seam.FileChange) error {
	for _, c := range changes {
		if p := path.Clean(c.Path); p != c.Path || !strings.HasPrefix(p, stategit.Folder+"/") {
			return wire.Errf("forbidden", "a project's computer commits only under %s/: %q", stategit.Folder, c.Path)
		}
	}
	return nil
}
