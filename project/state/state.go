// Package state is the one writer of a project's .zeus/ folder: a change is checked for secrets and committed by the
// broker's GitHub App naming the version the writer last made of its file, so nothing goes over a version it has not
// seen. Changes wait in the records while the git host is away (D12); a commit it did not make is held (watch.go).
package state

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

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
	// Hold puts changes on the branch the writer did not make in front of a person, as one Inbox card, and answers
	// the card's id; Decide comes back with what they chose. A change a Reviewer takes never comes here.
	Hold(ctx context.Context, project string, holds []store.StateHold) (string, error)
}

type Service struct {
	q    *store.Queries
	host Host
	log  *slog.Logger
	kick chan struct{}
	// pace changes how often Loop retries; on a computer the broker sets it with the pull request's pace.
	pace chan time.Duration
	// imports take a kept change into its feature's records, by path prefix (Importer).
	imports map[string]Import
	// reviews hand changes under their prefix to the coordinator in place of a person (Reviewer).
	reviews map[string]Review
	// paused keeps Loop from committing and watching (Pause).
	paused atomic.Bool
}

func New(q *store.Queries, log *slog.Logger, host Host) *Service {
	return &Service{q: q, host: host, log: log, kick: make(chan struct{}, 1), pace: make(chan time.Duration, 1), imports: map[string]Import{}, reviews: map[string]Review{}}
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

// Pause stops Loop until Resume: a computer's writer waits from its hello to the broker for the mirror that answers
// it, which comes once each project its standby took over is set aside, so it never writes or watches one of them.
func (s *Service) Pause() { s.paused.Store(true) }

// Resume lets Loop commit and watch again, at once.
func (s *Service) Resume() {
	if s.paused.Swap(false) {
		s.Kick()
	}
}

// Kick asks the loop to commit now.
func (s *Service) Kick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// Read is the file at p as the writer has it: the write waiting for its commit, else the version it last committed
// or a person kept, never one only the branch has. Before the writer first took the branch it is the branch's head.
// found is false when there is no such file, or the project has no repository.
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
	if !s.adopted(ctx, pr) {
		return r.ReadFile(ctx, stategit.IntegrationBranch, p)
	}
	sha, err := s.q.KnownStateFile(ctx, store.KnownStateFileParams{ProjectID: project, Path: p})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	body, err = r.Blob(ctx, sha)
	return body, err == nil, err
}

// Blob is the bytes of a version of a project's file by its git name: a write still waiting, else git's blob.
func (s *Service) Blob(ctx context.Context, project, sha string) ([]byte, error) {
	if rows, err := s.q.PendingStateChanges(ctx, project); err == nil {
		for _, c := range rows {
			if !c.Deleted && BlobSHA(c.Body) == sha {
				return c.Body, nil
			}
		}
	}
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return nil, err
	}
	if pr.Repository == "" {
		return nil, ErrNoRepository
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	r, err := s.host.Repo(ctx, pr.Repository)
	if err != nil {
		return nil, err
	}
	return r.Blob(ctx, sha)
}

// Instructions is the project's instructions as its records keep them: a person's edit in the apps, or an edit on
// the branch they kept. .zeus/instructions.md follows them.
func (s *Service) Instructions(ctx context.Context, pr store.Project) string {
	if pr.Repository != "" && s.adopted(ctx, pr) {
		s.mirrorInstructions(ctx, pr)
	}
	return pr.Instructions
}

// mirrorInstructions writes the records' instructions to their file when what the writer has there says otherwise:
// the file of a project from before they were a file, or one a person's edit has not reached yet.
func (s *Service) mirrorInstructions(ctx context.Context, pr store.Project) {
	have, found := "", false
	if c, err := s.q.PendingStateChange(ctx, store.PendingStateChangeParams{ProjectID: pr.ID, Path: InstructionsFile}); err == nil {
		have, found = BlobSHA(c.Body), !c.Deleted
	} else if sha, err := s.q.KnownStateFile(ctx, store.KnownStateFileParams{ProjectID: pr.ID, Path: InstructionsFile}); err == nil {
		have, found = sha, true
	}
	var err error
	switch {
	case pr.Instructions == "" && found:
		err = s.Delete(ctx, pr.ID, InstructionsFile, "Clear the project's instructions")
	case pr.Instructions != "" && (!found || have != BlobSHA([]byte(pr.Instructions))):
		err = s.Write(ctx, pr.ID, InstructionsFile, []byte(pr.Instructions), "Keep the project's instructions in the repository")
	}
	if err != nil {
		s.log.Warn("instructions not written to the repository", "project", pr.ID, "err", err)
	}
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

// Loop commits what waits and does what people decided about held changes, when kicked and every retry; every
// retry it also watches each project's branch for commits it did not make.
func (s *Service) Loop(ctx context.Context, retry time.Duration) {
	if retry <= 0 {
		retry = 30 * time.Second
	}
	t := time.NewTicker(retry)
	defer t.Stop()
	for {
		watch := false
		select {
		case <-ctx.Done():
			return
		case <-s.kick:
		case <-t.C:
			watch = true
		case d := <-s.pace:
			t.Reset(d)
			continue
		}
		if s.paused.Load() {
			continue
		}
		s.pass(ctx, watch)
	}
}

// pass is one turn of Loop: decisions first, so a put back's restore goes out with what waits.
func (s *Service) pass(ctx context.Context, watch bool) {
	if ids, err := s.q.DecidedHoldProjects(ctx); err == nil {
		for _, id := range ids {
			if err := s.applyDecisions(ctx, id); err != nil {
				s.log.Info("held changes not done yet; tried again later", "project", id, "err", err)
			}
		}
	}
	if ids, err := s.q.StateChangeProjects(ctx); err == nil {
		for _, id := range ids {
			if err := s.push(ctx, id); err != nil {
				s.log.Info("state not pushed; kept for later", "project", id, "err", err)
			}
		}
	}
	if !watch {
		return
	}
	if ids, err := s.q.MemoryProjects(ctx); err == nil {
		for _, id := range ids {
			if err := s.Watch(ctx, id); err != nil && !errors.Is(err, ErrNoRepository) {
				s.log.Info("the branch not watched; tried again later", "project", id, "err", err)
			}
		}
	}
}

// push commits what waits for one project as one commit on its integration branch. Each change names the version
// the writer last made of its file; a file held for a person waits, and a change the branch already has is done.
func (s *Service) push(ctx context.Context, project string) error {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil || pr.Repository == "" {
		return err
	}
	rows, err := s.q.PendingStateChanges(ctx, project)
	if err != nil || len(rows) == 0 {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	r, err := s.host.Repo(ctx, pr.Repository)
	if err != nil {
		return err
	}
	if err := s.adopt(ctx, pr, r); err != nil {
		return err
	}
	known, held, err := s.view(ctx, project)
	if err != nil {
		return err
	}
	var changes []seam.FileChange
	var sent []store.StateChange
	var lines []string
	done := 0
	for _, c := range rows {
		if held[c.Path] {
			continue
		}
		base := known[c.Path]
		if base == "" {
			base = seam.NoFile
		}
		if (c.Deleted && base == seam.NoFile) || (!c.Deleted && base == BlobSHA(c.Body)) {
			_ = s.q.DoneStateChange(ctx, store.DoneStateChangeParams{ID: c.ID, Version: c.Version})
			done++
			continue
		}
		changes = append(changes, seam.FileChange{Path: c.Path, Body: c.Body, Delete: c.Deleted, Base: base})
		sent = append(sent, c)
		_ = s.q.SetStatePushing(ctx, store.SetStatePushingParams{ID: c.ID, Pushing: shaOf(c)})
		if c.Message != "" && !slices.Contains(lines, c.Message) {
			lines = append(lines, c.Message)
		}
	}
	if len(changes) == 0 {
		if done > 0 {
			s.host.Changed(ctx, project)
		}
		return nil
	}
	message := fmt.Sprintf("Update %d files of %s", len(changes), stategit.Folder)
	if len(lines) == 1 {
		message = lines[0]
	} else if len(lines) > 1 {
		message += "\n\n- " + strings.Join(lines, "\n- ")
	}
	// Someone else's commit between reading the head and moving it: read it again.
	var sha string
	for range 3 {
		if sha, err = r.Commit(ctx, stategit.IntegrationBranch, message, changes); !errors.Is(err, seam.ErrMoved) {
			break
		}
	}
	if errors.Is(err, seam.ErrStale) {
		// A commit the writer did not make changed one of these files: the watch holds it, and the rest go again.
		if err := s.watch(ctx, pr, r); err != nil {
			return err
		}
		s.Kick()
		return nil
	}
	if err != nil {
		return err
	}
	for _, c := range sent {
		s.made(ctx, project, c.Path, shaOf(c))
		_ = s.q.DoneStateChange(ctx, store.DoneStateChangeParams{ID: c.ID, Version: c.Version})
	}
	s.log.Info("state committed", "project", project, "files", len(changes), "commit", sha)
	s.host.Changed(ctx, project)
	return nil
}

// shaOf is the blob a waiting change makes of its file: NoFile for a removal.
func shaOf(c store.StateChange) string {
	if c.Deleted {
		return seam.NoFile
	}
	return BlobSHA(c.Body)
}

// made records that the branch now has sha at p by the writer's hand, or by a person's keep.
func (s *Service) made(ctx context.Context, project, p, sha string) {
	if sha == "" || sha == seam.NoFile {
		_ = s.q.ForgetKnownStateFile(ctx, store.ForgetKnownStateFileParams{ProjectID: project, Path: p})
		return
	}
	_ = s.q.SetKnownStateFile(ctx, store.SetKnownStateFileParams{ProjectID: project, Path: p, Sha: sha})
}
