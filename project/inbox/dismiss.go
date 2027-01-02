package inbox

import (
	"context"

	"example.com/app/shared/common/who"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// dismissedNote is what whoever asked hears when you delete their question from the Inbox.
const dismissedNote = "The person deleted your question without answering. Go on with your own judgement " +
	"(your recommended option, if you gave one) and do not ask it again."

// machinesDeleted is what the coordinator hears when you delete its ask to use machines.
const machinesDeleted = "Deleted without an answer: the machines are not allowed. Do not ask for them again unless the person brings it up."

// answeredFrom is where a person answered, the Inbox when an app does not say.
func answeredFrom(from string) string {
	switch from {
	case "chat", "inbox", "thread":
		return from
	}
	return "inbox"
}

// dismissQuestion closes an open question without an answer: you swiped it away in the Inbox. Every copy folds to
// "Deleted", whoever asked goes on by itself, and a confirmation from policy is denied, never allowed.
func (s *Service) dismissQuestion(ctx context.Context, who who.Identity, q *pb.Question, row store.Question, from string) error {
	from = answeredFrom(from)
	q.State, q.Answers, q.AnsweredFrom, q.AnsweredBy = "closed", nil, from, who.Name
	hears := dismissedNote
	switch {
	case q.From == "coordinator" && q.Action == MachineAction:
		hears = machinesDeleted
	case q.Action == RepositoryAction:
		hears = repositoriesDeleted
	case q.From == "coordinator":
		hears = "Deleted without an answer: go on with your own judgement."
	case q.From == "policy", q.Action == MachineAction:
		hears = "" // the step is denied, or what waits for the machines says why it does
	}
	var step *choice
	if q.From == "policy" && row.ApprovalID.Valid {
		var err error
		if step, err = s.decide(ctx, who, &pb.ApprovalResolve{Id: row.ApprovalID.String, Decision: "deny", Scope: "once"}); err != nil {
			return err
		}
	}
	over, err := s.settle(ctx, who, q, hears, step, nil)
	if err != nil {
		return err
	}
	s.host.Audit(ctx, who.UserID, "question.dismiss", map[string]string{"id": q.Id, "from": from, "source": q.From})
	s.showQuestion(ctx, q, "question.answered")
	over()
	if q.Action == MachineAction {
		s.host.MachinesChanged(ctx, q.Project)
	}
	return nil
}
