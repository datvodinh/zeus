package coordinator

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/utils/gitclone"
)

// cloneTimeout bounds one clone or fetch.
const cloneTimeout = 3 * time.Minute

// KeepClone makes the clone of a project's one repository, or fetches it if that was not done after since. It does so
// beside whoever asks, until the daemon ends (Wait): nothing reads the clone yet, so no turn waits on GitHub.
func (s *Service) KeepClone(project string, since time.Time) {
	if s.cfg.Clones == "" || project == "" || project != filepath.Base(project) || strings.HasPrefix(project, ".") {
		return
	}
	clone, _ := s.clones.LoadOrStore(project, gitclone.NewShared())
	s.work.Go(func() {
		ctx, cancel := context.WithTimeout(s.link.Life(), cloneTimeout)
		defer cancel()
		if err := clone.(*gitclone.Shared).Fresh(ctx, since, func() error { return s.clone(ctx, project) }); err != nil {
			s.log.Warn("project clone", "project", project, "err", err)
		}
	})
}

// clone asks the broker for the project's credential (only its coordinator's computer and its standby get one)
// and clones the repository, or fetches into the clone it has.
func (s *Service) clone(ctx context.Context, project string) error {
	res, err := s.link.Call(ctx, &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &pb.GitCredentialGet{Project: project}}})
	if err != nil {
		return err
	}
	c := res.GetGitCredential()
	if c.GetUrl() == "" || c.GetPassword() == "" {
		return nil
	}
	return gitclone.Keep(ctx, filepath.Join(s.cfg.Clones, project), c.Url, c.Username, c.Password)
}
