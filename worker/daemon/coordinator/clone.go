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

// keepClone makes or fetches the project's clone of its one repository, beside the wake rather than
// before it: nothing reads the clone yet, so a turn never waits on GitHub. One at a time a project; a wake that
// finds one running leaves it. ctx is the connection's: git stops when the daemon does (WaitClones).
func (s *Service) keepClone(ctx context.Context, call caller, project string) {
	if s.cfg.Clones == "" || project == "" || project != filepath.Base(project) || strings.HasPrefix(project, ".") {
		return
	}
	s.cloneMu.Lock()
	if s.cloning[project] {
		s.cloneMu.Unlock()
		return
	}
	s.cloning[project] = true
	s.cloneMu.Unlock()
	s.clones.Go(func() {
		defer func() {
			s.cloneMu.Lock()
			delete(s.cloning, project)
			s.cloneMu.Unlock()
		}()
		cctx, cancel := context.WithTimeout(ctx, cloneTimeout)
		defer cancel()
		if err := s.clone(cctx, call, project); err != nil {
			s.log.Warn("project clone", "project", project, "err", err)
		}
	})
}

// caller sends a request to the broker: a turn's connection, or the daemon's link for a standby.
type caller func(context.Context, *pb.Request) (*pb.Response, error)

// KeepStandbyClone keeps the clone of a project this computer is the standby of, so the project it may take over
// has its repository already. ctx is the daemon's life.
func (s *Service) KeepStandbyClone(ctx context.Context, call caller, project string) {
	s.keepClone(ctx, call, project)
}

// WaitClones waits for the clones and fetches running now, which end with the context they were started under.
func (s *Service) WaitClones() { s.clones.Wait() }

// clone asks the broker for the project's credential (only its coordinator's computer and its standby get one)
// and clones the repository, or fetches into the clone it has.
func (s *Service) clone(ctx context.Context, call caller, project string) error {
	res, err := call(ctx, &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &pb.GitCredentialGet{Project: project}}})
	if err != nil {
		return err
	}
	c := res.GetGitCredential()
	if c.GetUrl() == "" || c.GetPassword() == "" {
		return nil
	}
	return gitclone.Keep(ctx, filepath.Join(s.cfg.Clones, project), c.Url, c.Username, c.Password)
}
