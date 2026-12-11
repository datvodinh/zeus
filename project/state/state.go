// Package state writes what a project keeps in its repository's .zeus/ folder: checked for secrets, then committed
// to the integration branch by the broker's GitHub App. A change waits in the records while the git host is away
// (D12); a newer write to the same file replaces one still waiting.
package state

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"slices"
	"strings"
	"time"

	"example.com/app/shared/common/secrets"
	"example.com/app/shared/common/stategit"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/seam"
)

// readTimeout bounds one read of a file from the git host; pushTimeout one commit.
const (
	readTimeout = 5 * time.Second
	pushTimeout = 30 * time.Second
)

// ErrNoRepository is a write to a project that has no repository yet: nothing is kept, and its records stay the
// truth until it chooses one.
var ErrNoRepository = errors.New("the project has no repository")

// Host is what the writer needs from the project side.
type Host interface {
	// Repo is the repository with the broker's GitHub App token.
	Repo(ctx context.Context, repo string) (seam.Repo, error)
	// Changed: the project's row changed (its count of state not pushed).
	Changed(ctx context.Context, project string)
}

type Service struct {
	q    *store.Queries
	host Host
	log  *slog.Logger
	kick chan struct{}
	// pace changes how often Loop retries; on a computer the broker sets it with the pull request's pace.
	pace chan time.Duration
}

func New(q *store.Queries, log *slog.Logger, host Host) *Service {
	return &Service{q: q, host: host, log: log, kick: make(chan struct{}, 1), pace: make(chan time.Duration, 1)}
}

// File is a path under .zeus/: name is relative to it, as "instructions.md" or "threads/th_1.md".
func File(name string) string { return stategit.Folder + "/" + name }

// InstructionsFile holds the project's instructions.
var InstructionsFile = File("instructions.md")

func (s *Service) checkPath(p string) error {
	clean := path.Clean(p)
	if clean != p || !strings.HasPrefix(p, stategit.Folder+"/") || strings.Contains(p, "/../") {
		return wire.Errf("bad_request", "state lives under %s/: %q", stategit.Folder, p)
	}
	return nil
}

// Write keeps body as the file at p (a path under .zeus/) for the next commit. A body that holds a secret is refused,
// and nothing is kept.
func (s *Service) Write(ctx context.Context, project, p string, body []byte, message string) error {
	if err := s.checkPath(p); err != nil {
		return err
	}
	if secrets.Match(body) {
		return wire.Errf("secret_in_state", "%s holds what looks like a secret: state is committed to git, so it is refused", p)
	}
	return s.put(ctx, project, store.PutStateChangeParams{ProjectID: project, Path: p, Body: body, Message: message})
}

// Delete removes the file at p with the next commit.
func (s *Service) Delete(ctx context.Context, project, p, message string) error {
	if err := s.checkPath(p); err != nil {
		return err
	}
	return s.put(ctx, project, store.PutStateChangeParams{ProjectID: project, Path: p, Deleted: true, Message: message})
}

func (s *Service) put(ctx context.Context, project string, c store.PutStateChangeParams) error {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return wire.Errf("not_found", "no such project")
	}
	if pr.Repository == "" {
		return ErrNoRepository
	}
	if c.Body == nil {
		c.Body = []byte{}
	}
	if err := s.q.PutStateChange(ctx, c); err != nil {
		return err
	}
	s.host.Changed(ctx, project)
	s.Kick()
	return nil
}

// Kick asks the loop to commit now.
func (s *Service) Kick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// Read is the file at p: the write waiting for its commit, else the integration branch's head on the git host.
// found is false when neither has it, or the project has no repository.
func (s *Service) Read(ctx context.Context, project, p string) (body []byte, found bool, err error) {
	if c, err := s.q.PendingStateChange(ctx, store.PendingStateChangeParams{ProjectID: project, Path: p}); err == nil {
		return c.Body, !c.Deleted, nil
	}
	pr, err := s.q.GetProject(ctx, project)
	if err != nil || pr.Repository == "" {
		return nil, false, err
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	r, err := s.host.Repo(ctx, pr.Repository)
	if err != nil {
		return nil, false, err
	}
	return r.ReadFile(ctx, stategit.IntegrationBranch, p)
}

// Instructions is the project's instructions: .zeus/instructions.md as the integration branch (or a write waiting
// for its commit) has it, else what the records keep. The records follow the file, so the apps show what it says.
func (s *Service) Instructions(ctx context.Context, pr store.Project) string {
	if pr.Repository == "" {
		return pr.Instructions
	}
	body, found, err := s.Read(ctx, pr.ID, InstructionsFile)
	if err != nil {
		s.log.Info("instructions not read from the repository; the records' copy is used", "project", pr.ID, "err", err)
		return pr.Instructions
	}
	if !found && pr.Instructions != "" {
		// Instructions from before they were a file (or a file removed by hand): the records' copy is written out.
		if err := s.Write(ctx, pr.ID, InstructionsFile, []byte(pr.Instructions), "Keep the project's instructions in the repository"); err != nil {
			s.log.Warn("instructions not written to the repository", "project", pr.ID, "err", err)
		}
		return pr.Instructions
	}
	text := ""
	if found {
		text = string(body)
	}
	if text != pr.Instructions {
		_ = s.q.SetProjectInstructions(ctx, store.SetProjectInstructionsParams{ID: pr.ID, Instructions: text})
		s.host.Changed(ctx, pr.ID)
	}
	return text
}

// Unpushed is how many files of the project wait for their commit.
func (s *Service) Unpushed(ctx context.Context, project string) int32 {
	n, err := s.q.CountStateChanges(ctx, project)
	if err != nil {
		return 0
	}
	return int32(n)
}

// SetRetry has Loop retry this often from now on; the latest one wins.
func (s *Service) SetRetry(d time.Duration) {
	if d <= 0 {
		return
	}
	select {
	case <-s.pace:
	default:
	}
	select {
	case s.pace <- d:
	default:
	}
}

// Loop commits what waits, when kicked and every retry while anything waits.
func (s *Service) Loop(ctx context.Context, retry time.Duration) {
	if retry <= 0 {
		retry = 30 * time.Second
	}
	t := time.NewTicker(retry)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.kick:
		case <-t.C:
		case d := <-s.pace:
			t.Reset(d)
			continue
		}
		ids, err := s.q.StateChangeProjects(ctx)
		if err != nil {
			continue
		}
		for _, id := range ids {
			if err := s.push(ctx, id); err != nil {
				s.log.Info("state not pushed; kept for later", "project", id, "err", err)
			}
		}
	}
}

// push commits what waits for one project as one commit on its integration branch.
func (s *Service) push(ctx context.Context, project string) error {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil || pr.Repository == "" {
		return err
	}
	rows, err := s.q.PendingStateChanges(ctx, project)
	if err != nil || len(rows) == 0 {
		return err
	}
	changes := make([]seam.FileChange, 0, len(rows))
	var lines []string
	for _, c := range rows {
		changes = append(changes, seam.FileChange{Path: c.Path, Body: c.Body, Delete: c.Deleted})
		if c.Message != "" && !slices.Contains(lines, c.Message) {
			lines = append(lines, c.Message)
		}
	}
	message := fmt.Sprintf("Update %d files of %s", len(rows), stategit.Folder)
	if len(lines) == 1 {
		message = lines[0]
	} else if len(lines) > 1 {
		message += "\n\n- " + strings.Join(lines, "\n- ")
	}
	ctx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	r, err := s.host.Repo(ctx, pr.Repository)
	if err != nil {
		return err
	}
	// A removal of a file the branch does not have is nothing to commit.
	changes = slices.DeleteFunc(changes, func(c seam.FileChange) bool {
		if !c.Delete {
			return false
		}
		_, found, err := r.ReadFile(ctx, stategit.IntegrationBranch, c.Path)
		return err == nil && !found
	})
	// Someone else's commit between reading the head and moving it: read it again.
	var sha string
	if len(changes) == 0 {
		sha = "nothing"
	}
	for i := 0; i < 3 && len(changes) > 0; i++ {
		if sha, err = r.Commit(ctx, stategit.IntegrationBranch, message, changes); !errors.Is(err, seam.ErrMoved) {
			break
		}
	}
	if err != nil {
		return err
	}
	for _, c := range rows {
		_ = s.q.DoneStateChange(ctx, store.DoneStateChangeParams{ID: c.ID, Version: c.Version})
	}
	s.log.Info("state committed", "project", project, "files", len(rows), "commit", sha)
	s.host.Changed(ctx, project)
	return nil
}
