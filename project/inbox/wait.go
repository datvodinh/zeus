package inbox

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Why a step may not happen when nobody allowed it.
const (
	denied     = "Denied in the Inbox"
	unanswered = "No answer in time, so it was denied"
)

// Wait has a person decide a step of a run in the Inbox. A question that its computer gave an id (call) is asked again
// when its answer got lost on the way: it waits on the same card then, or has the answer that was given there.
func (s *Service) Wait(ctx context.Context, runID, call string, t store.Thread, ap *pb.Approval, pattern string) (*pb.ApprovalDecision, error) {
	card, made, err := s.cardFor(ctx, runID, call, t, ap, pattern)
	if err != nil {
		return nil, err
	}
	ch := s.waiter(card.ID)
	if made {
		s.out.Lock()
		// The apps show the question in place of its step: it comes before the step does, and goes after it.
		if ap.Question != "" {
			s.confirmQuestion(ctx, ap, runID)
		}
		s.Publish(ctx, ap, t)
		s.out.Unlock()
	}
	d, err := s.await(ctx, call, card.ID, ch)
	if err == nil && t.ID != "" && t.ID != pgval.Text(card.ThreadID) {
		s.decidedElsewhere(ctx, t.ID, card.ID)
	}
	return d, err
}

// cardFor finds the card that a question waits on, or makes one. Questions for the same thing share one, with a count.
func (s *Service) cardFor(ctx context.Context, runID, call string, t store.Thread, ap *pb.Approval, pattern string) (card store.Approval, made bool, err error) {
	s.asks.Lock()
	defer s.asks.Unlock()
	if call != "" {
		if card, err = s.q.ApprovalOfCall(ctx, call); !errors.Is(err, pgx.ErrNoRows) {
			return card, false, err
		}
	}
	if same, err := s.q.PendingByPattern(ctx, pattern); err == nil && len(same) > 0 {
		return same[0], false, s.join(ctx, same[0], int32(len(same)+1), call, t)
	}
	ap.Id = ids.New("ap")
	ap.Status = "pending"
	ap.Count = 1
	ap.CreatedMs = time.Now().UnixMilli()
	ap.ExpiresMs = time.Now().Add(s.waits().ApprovalTTL).UnixMilli()
	if t.ID != "" {
		ap.Question = ids.New("q")
	}
	b, _ := jsonOut.Marshal(ap)
	card, err = s.q.CreateApproval(ctx, store.CreateApprovalParams{
		ID: ap.Id, RunID: pgval.PText(runID), ThreadID: pgval.PText(t.ID), ProjectID: pgval.PText(t.ProjectID), Pattern: pattern, Body: b,
		ExpiresAt: pgval.Tsz(time.UnixMilli(ap.ExpiresMs)), Calls: calls(call),
	})
	return card, err == nil, err
}

func calls(call string) []string {
	if call == "" {
		return []string{}
	}
	return []string{call}
}

// join has a question wait on a card that is there. A thread that has not asked it yet points to it too.
func (s *Service) join(ctx context.Context, card store.Approval, count int32, call string, t store.Thread) error {
	var body pb.Approval
	_ = jsonIn.Unmarshal(card.Body, &body)
	body.Count = count
	b, _ := jsonOut.Marshal(&body)
	if err := s.q.JoinApproval(ctx, store.JoinApprovalParams{ID: card.ID, Body: b, Calls: calls(call)}); err != nil {
		return err
	}
	ev := func() *pb.StreamEvent {
		return &pb.StreamEvent{Id: "ap:" + card.ID, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: &body}}}
	}
	s.host.Emit(ctx, eventlog.InboxStream, ev())
	if t.ID != "" && t.ID != body.Thread {
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), ev())
		s.host.SetThreadState(ctx, t.ID, "needs_you", "", "")
	}
	return nil
}

// decidedElsewhere tells a thread that the card of another one, which it waited on too, is decided.
func (s *Service) decidedElsewhere(ctx context.Context, thread, card string) {
	if row, err := s.q.GetApproval(ctx, card); err == nil {
		var done pb.Approval
		_ = jsonIn.Unmarshal(row.Body, &done)
		done.Status = row.Status
		s.host.Emit(ctx, eventlog.ThreadStream(thread), &pb.StreamEvent{Id: "ap:" + card, Kind: "approval.resolved", Body: &pb.StreamEvent_ApprovalResolved{ApprovalResolved: &pb.ApprovalResolved{Approval: &done}}})
	}
	if cur, err := s.q.GetThread(ctx, thread); err == nil && cur.State == "needs_you" {
		s.host.SetThreadState(ctx, thread, "working", "", "")
	}
}

func (s *Service) waiter(id string) chan *pb.ApprovalDecision {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := s.approvals[id]
	if ch == nil {
		ch = make(chan *pb.ApprovalDecision, 64)
		s.approvals[id] = ch
	}
	return ch
}

// tell gives those who wait on a card its answer.
func (s *Service) tell(id, status, reason string) {
	d := &pb.ApprovalDecision{Decision: "allow"}
	if status != "allowed" {
		d = &pb.ApprovalDecision{Decision: "deny", Reason: reason}
	}
	s.mu.Lock()
	ch := s.approvals[id]
	delete(s.approvals, id)
	s.mu.Unlock()
	if ch != nil {
		ch <- d
	}
}

func (s *Service) await(ctx context.Context, call, id string, ch chan *pb.ApprovalDecision) (*pb.ApprovalDecision, error) {
	// It may have been decided before this one waited.
	if row, err := s.q.GetApproval(ctx, id); err == nil && row.Status != "pending" {
		reason := denied
		if row.Status == "expired" {
			reason = unanswered
		}
		s.tell(id, row.Status, reason)
	}
	select {
	case d := <-ch:
		// Re-broadcast for other waiters on the same collapsed card.
		select {
		case ch <- d:
		default:
		}
		return d, nil
	case <-ctx.Done():
		if call != "" {
			return nil, ctx.Err() // nobody hears it, and it is asked again
		}
		return &pb.ApprovalDecision{Decision: "deny", Reason: "The machine lost its connection to the broker"}, nil
	}
}
