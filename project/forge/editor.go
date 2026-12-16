package forge

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// editorCredential answers the git of an editor a person opened on a computer: an installation token for a task
// repository of one of the threads whose trees it shows, written down with that person; else nothing. The broker
// filled in the threads and the person from its own record of the session.
func (s *Service) editorCredential(ctx context.Context, d *computers.Machine, g *pb.GitCredentialGet) (*pb.GitCredential, error) {
	webURL, ghHost, ok := s.gh.App()
	if !ok || g.Person == "" {
		return &pb.GitCredential{}, nil
	}
	if g.Host == seam.PushGate {
		return s.editorPermit(ctx, d, g), nil
	}
	web, _ := url.Parse(webURL)
	repo := strings.ToLower(strings.Trim(strings.TrimSuffix(strings.Trim(g.Path, "/"), ".git"), "/"))
	if !strings.EqualFold(g.Host, ghHost) || (web != nil && g.Protocol != web.Scheme) {
		return &pb.GitCredential{}, nil
	}
	detail := map[string]string{"editor": g.EditorSession, "machine": d.ID, "repo": repo, "threads": strings.Join(g.Threads, ",")}
	mine := false
	for _, id := range g.Threads {
		if t, err := s.q.GetThread(ctx, id); err == nil && slices.Contains(s.taskRepos(ctx, t), repo) {
			mine = true
			break
		}
	}
	if !mine {
		s.host.Audit(ctx, g.Person, "git.credential_refused", detail)
		return &pb.GitCredential{}, nil
	}
	value, expires, err := s.gh.ReadToken(ctx, []string{repo})
	if err != nil {
		s.logger.Warn("github token", "repo", repo, "err", err)
		return &pb.GitCredential{}, nil
	}
	s.host.Audit(ctx, g.Person, "git.credential", detail)
	return &pb.GitCredential{Username: "x-access-token", Password: value, ExpiresMs: expires.UnixMilli()}, nil
}
