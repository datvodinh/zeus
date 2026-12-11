package chat

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// A message to another project whose computer is away waits in the sender's records (project_outbox), carried with
// the project, and goes at a later pass, in the order written for each project it goes to. Each one goes at most
// once: it leaves the outbox before it is handed over, and comes back only when it was not.
const (
	// outboxKeep is how long a message waits before it is dropped with a line in the sender's chat.
	outboxKeep = 7 * 24 * time.Hour
	// OutboxEvery is how often the project side sends what waits.
	OutboxEvery = 30 * time.Second
)

// away says a message was not handed over because the other project's computer, or the broker, is away. Across the
// seam that is seam.ErrAway. A reason does not cross a tunnel, so an unavailable error with reason away was made on
// this side, and nothing left.
func away(err error) bool {
	if errors.Is(err, seam.ErrAway) {
		return true
	}
	we, ok := errors.AsType[*wire.Error](err)
	return ok && we.Code == "unavailable" && we.Reason == "away"
}

// toProject hands a message to another project, or keeps it in the outbox when that project's computer is away or
// earlier messages to it still wait, so it never passes them. It says whether the message waits.
func (s *Coordinator) toProject(ctx context.Context, m seam.ProjectMessage) (bool, error) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	// An outbox that cannot be read is records that cannot be written: the message goes straight, as before.
	if waiting, err := s.q.OutboxTo(ctx, store.OutboxToParams{ProjectID: m.From, ToProject: m.To}); err != nil || waiting == 0 {
		if err := s.host.MessageProject(ctx, m); !away(err) {
			return false, err
		}
	}
	for range 5 {
		n, err := s.q.PutOutbox(ctx, store.PutOutboxParams{ProjectID: m.From, ToProject: m.To, Text: m.Text, CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true}})
		if err != nil {
			return false, err
		}
		if n == 1 {
			return true, nil
		}
	}
	return false, wire.Errf("internal", "the message could not be kept for later")
}

// SendOutbox hands over what waits in the outbox. A project whose computer is still away keeps its messages, in
// their order, for the next pass; one past outboxKeep, or refused, is dropped with a line in the sender's chat.
// One pass at a time: a pass that finds another running skips.
func (s *Coordinator) SendOutbox(ctx context.Context, now time.Time) {
	if !s.outboxMu.TryLock() {
		return
	}
	defer s.outboxMu.Unlock()
	rows, err := s.q.ListOutbox(ctx)
	if err != nil {
		s.logger.Error("read the outbox", "err", err)
		return
	}
	stuck := map[string]bool{}
	names := map[string]string{}
	for _, r := range rows {
		pair := r.ProjectID + ">" + r.ToProject
		if stuck[pair] {
			continue
		}
		if taken, err := s.q.TakeOutbox(ctx, store.TakeOutboxParams{ProjectID: r.ProjectID, N: r.N}); err != nil || taken == 0 {
			continue
		}
		if now.Sub(r.CreatedAt.Time) > outboxKeep {
			s.notSent(ctx, names, r, "its computer was away for 7 days")
			continue
		}
		err := s.host.MessageProject(ctx, seam.ProjectMessage{From: r.ProjectID, To: r.ToProject, Text: r.Text})
		switch {
		case err == nil:
		case away(err):
			stuck[pair] = true
			if err := s.q.PutOutboxAgain(ctx, store.PutOutboxAgainParams(r)); err != nil {
				s.logger.Error("keep a message in the outbox", "project", r.ProjectID, "err", err)
			}
		default:
			why := err.Error()
			if we, ok := errors.AsType[*wire.Error](err); ok {
				why = we.Message
			}
			s.notSent(ctx, names, r, why)
		}
	}
}

// notSent says in the sender's chat that a message to another project was dropped, and why.
func (s *Coordinator) notSent(ctx context.Context, names map[string]string, r store.ProjectOutbox, why string) {
	if len(names) == 0 {
		names[""] = ""
		if all, err := s.host.Projects(ctx); err == nil {
			for _, p := range all {
				names[p.ID] = p.Name
			}
		}
	}
	name := names[r.ToProject]
	if name == "" {
		name = "another project"
	}
	s.logger.Info("message to another project dropped", "project", r.ProjectID, "to", r.ToProject, "why", why)
	s.host.Emit(ctx, eventlog.ChatStream(r.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
		Text: fmt.Sprintf("A message to %s was not delivered: %s", name, why),
	}}})
}
