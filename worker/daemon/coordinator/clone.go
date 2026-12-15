package coordinator

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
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
// and clones the repository, or fetches into the clone it has. The token reaches git in its environment as an
// HTTP header, never on its command line or in the clone's config.
func (s *Service) clone(ctx context.Context, call caller, project string) error {
	res, err := call(ctx, &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &pb.GitCredentialGet{Project: project}}})
	if err != nil {
		return err
	}
	c := res.GetGitCredential()
	if c.GetUrl() == "" || c.GetPassword() == "" {
		return nil
	}
	basic := base64.StdEncoding.EncodeToString([]byte(c.Username + ":" + c.Password))
	env := append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=credential.helper", "GIT_CONFIG_VALUE_0=",
		"GIT_CONFIG_KEY_1=http.extraheader", "GIT_CONFIG_VALUE_1=Authorization: Basic "+basic,
	)
	git := func(dir string, args ...string) error {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir, cmd.Env, cmd.WaitDelay = dir, env, 5*time.Second
		out, err := cmd.CombinedOutput()
		if err != nil {
			return errors.New(strings.TrimSpace(string(out)))
		}
		return nil
	}
	dir := filepath.Join(s.cfg.Clones, project)
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		if err := git(dir, "remote", "set-url", "origin", c.Url); err != nil {
			return err
		}
		return git(dir, "fetch", "-q", "--prune", "origin")
	}
	if err := os.MkdirAll(s.cfg.Clones, 0o700); err != nil {
		return err
	}
	// A clone cut short leaves no folder that looks whole.
	tmp, err := os.MkdirTemp(s.cfg.Clones, "."+project+"-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := git(s.cfg.Clones, "clone", "-q", c.Url, tmp); err != nil {
		return err
	}
	_ = os.RemoveAll(dir)
	return os.Rename(tmp, dir)
}
