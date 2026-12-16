package forge

import (
	"context"
	"slices"
	"strings"
	"time"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// permitLife is how long the broker keeps a permit to push (broker/pushgate).
const permitLife = 5 * time.Minute

// gateRepo is the repository a push to the broker's gate names: path is host/owner/name of the App's git host.
func (s *Service) gateRepo(path string) string {
	_, ghHost, ok := s.gh.App()
	host, rest, found := strings.Cut(strings.Trim(path, "/"), "/")
	if !ok || !found || !strings.EqualFold(host, ghHost) {
		return ""
	}
	return repoName(rest)
}

// runPermit answers a run's push: a permit for its thread's own branch of one of its task's repositories. git
// reads with a token that cannot push, so this is the only way its work leaves the computer.
func (s *Service) runPermit(ctx context.Context, d *computers.Machine, r store.Run, t store.Thread, path string) *pb.GitCredential {
	repo := s.gateRepo(path)
	detail := map[string]string{"run": r.ID, "repo": repo}
	if repo == "" || !slices.Contains(s.taskRepos(ctx, t), repo) {
		s.host.Audit(ctx, "machine:"+d.ID, "git.push_refused", detail)
		return &pb.GitCredential{}
	}
	return s.permit(ctx, d.ID, "machine:"+d.ID, repo, []string{t.ID}, detail)
}

// editorPermit answers a push from an editor session: a permit for the branches of its threads that work in the
// repository.
func (s *Service) editorPermit(ctx context.Context, d *computers.Machine, g *pb.GitCredentialGet) *pb.GitCredential {
	repo := s.gateRepo(g.Path)
	detail := map[string]string{"editor": g.EditorSession, "machine": d.ID, "repo": repo}
	var threads []string
	for _, id := range g.Threads {
		if t, err := s.q.GetThread(ctx, id); err == nil && repo != "" && slices.Contains(s.taskRepos(ctx, t), repo) {
			threads = append(threads, t.ID)
		}
	}
	if len(threads) == 0 {
		s.host.Audit(ctx, g.Person, "git.push_refused", detail)
		return &pb.GitCredential{}
	}
	return s.permit(ctx, d.ID, g.Person, repo, threads, detail)
}

// permit asks the broker for a permit for machine to push the threads' branches of repo.
func (s *Service) permit(ctx context.Context, machine, actor, repo string, threads []string, detail map[string]string) *pb.GitCredential {
	refs := make([]string, 0, len(threads))
	for _, id := range threads {
		refs = append(refs, "refs/heads/thread/"+id)
	}
	v, err := s.gh.PushPermit(ctx, machine, repo, refs)
	if err != nil {
		s.logger.Warn("push permit", "repo", repo, "err", err)
		return &pb.GitCredential{}
	}
	s.host.Audit(ctx, actor, "git.push_permit", detail)
	return &pb.GitCredential{Username: "x-push-permit", Password: v, ExpiresMs: time.Now().Add(permitLife).UnixMilli()}
}
