package inbox

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/eventlog"
)

// Again puts every Inbox item of a project on the Inbox once more, as it stands: the cards that wait for you and
// the ones already settled. The project's records just arrived on this computer, and its Inbox is now told from
// here (ADR 0007).
func (s *Service) Again(ctx context.Context, project string) {
	aps, _ := s.q.ApprovalsOfProject(ctx, pgval.PText(project))
	for _, r := range aps {
		a := &pb.Approval{}
		if jsonIn.Unmarshal(r.Body, a) != nil {
			continue
		}
		a.Status = r.Status
		ev := &pb.StreamEvent{Id: "ap:" + a.Id, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: a}}}
		if r.Status != "pending" {
			ev.Kind, ev.Body = "approval.resolved", &pb.StreamEvent_ApprovalResolved{ApprovalResolved: &pb.ApprovalResolved{Approval: a}}
		}
		s.host.Emit(ctx, eventlog.InboxStream, ev)
	}
	qs, _ := s.q.QuestionsOfProject(ctx, project)
	for _, r := range qs {
		q := questionOf(r)
		kind := "question.asked"
		if r.State != "open" {
			kind = "question.answered"
		}
		s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "q:" + q.Id, Kind: kind, Body: &pb.StreamEvent_Question{Question: q}})
	}
}
