package inbox

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project asks before it uses a machine: one question with the action MachineAction and an item a machine. The
// answered question is the record of an Allow Once no thread has taken yet; Always goes to the project's list and an
// Allow Once for a thread to that thread's needs (Host.AllowMachine).

// MachineAction is the action of a question that asks to use machines.
const MachineAction = "machine"

// The options of every item of a machine question, in this order.
const (
	MachineOnce   = 0
	MachineAlways = 1
	MachineNo     = 2
)

// AskMachines asks you whether the project may use these machines, in the chat, the Inbox and the thread it is for
// (empty: no thread yet). A machine with an ask still open in the project is left out; with none left it asks nothing
// and answers nil.
func (s *Service) AskMachines(ctx context.Context, project, thread, from string, ms []store.Machine) (*pb.Question, error) {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return nil, wire.Errf("not_found", "no such project")
	}
	asked := map[string]bool{}
	for _, q := range s.machineQuestions(ctx, project, "open") {
		for _, m := range q.Machines {
			asked[m.Id] = true
		}
	}
	once := "The next thread only"
	if thread != "" {
		once = "This thread only"
	}
	q := &pb.Question{Project: project, ProjectName: pr.Name, Thread: thread, From: from, Action: MachineAction}
	var names []string
	for _, m := range ms {
		if asked[m.ID] {
			continue
		}
		asked[m.ID] = true
		names = append(names, m.Name)
		q.Machines = append(q.Machines, &pb.QuestionMachine{Id: m.ID, Name: m.Name, Os: m.Os})
		q.Items = append(q.Items, &pb.QuestionItem{
			Prompt: "Use " + m.Name + " for this project?", Header: m.Name, Recommended: -1,
			Options: []*pb.QuestionOption{
				{Label: "Allow Once", Detail: once},
				{Label: "Always Allow", Detail: "Every thread in " + pr.Name},
				{Label: "Don't Allow"},
			},
		})
	}
	if len(q.Items) == 0 {
		return nil, nil
	}
	q.Detail = strings.Join(names, ", ")
	return s.AskQuestion(ctx, q, "", "")
}

// machineAsk is a question about machines and when it was answered.
type machineAsk struct {
	*pb.Question
	answered time.Time
}

// machineQuestions are the project's questions about machines in one state ("" for every state), in the order they
// were answered, the open ones last.
func (s *Service) machineQuestions(ctx context.Context, project, state string) []machineAsk {
	rows, err := s.pool.Query(ctx, `SELECT body, state, answered_at FROM questions WHERE project_id = $1 AND ($2 = '' OR state = $2)
		AND body->>'action' = $3 ORDER BY answered_at NULLS LAST, created_at`, project, state, MachineAction)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []machineAsk
	for rows.Next() {
		var b []byte
		var st string
		var at pgtype.Timestamptz
		if rows.Scan(&b, &st, &at) != nil {
			continue
		}
		q := &pb.Question{}
		_ = jsonIn.Unmarshal(b, q)
		q.State = st
		out = append(out, machineAsk{Question: q, answered: at.Time})
	}
	return out
}

// picked is the option you chose for the i-th machine of an answered question, -1 for none.
func picked(q *pb.Question, i int) int {
	if q.State != "answered" || i >= len(q.Answers) || len(q.Answers[i].Chosen) != 1 {
		return -1
	}
	return int(q.Answers[i].Chosen[0])
}

// MachineAsked says an ask about the machine is open in the project.
func (s *Service) MachineAsked(ctx context.Context, project, machine string) bool {
	for _, q := range s.machineQuestions(ctx, project, "open") {
		if slices.ContainsFunc(q.Machines, func(m *pb.QuestionMachine) bool { return m.Id == machine }) {
			return true
		}
	}
	return false
}

// MachineRefused says your last word on the machine in this project was no (Don't Allow, or its ask deleted), and
// when you said it. A later Allow Once or Always Allow takes the no back.
func (s *Service) MachineRefused(ctx context.Context, project, machine string) (bool, time.Time) {
	no, at := false, time.Time{}
	for _, q := range s.machineQuestions(ctx, project, "") {
		// An ask its resolved thread closed says nothing: only a person's answer or delete names who decided.
		if q.State == "open" || q.AnsweredFrom == "" {
			continue
		}
		for i, m := range q.Machines {
			if m.Id == machine {
				no, at = q.State == "closed" || picked(q.Question, i) == MachineNo, q.answered
			}
		}
	}
	return no, at
}

// RefusedTo names the machine you last refused to this thread on its own ask, "" when your last answer there was a
// yes or it never asked: a thread you said no to waits for you and does not ask for the next machine.
func (s *Service) RefusedTo(ctx context.Context, project, thread string) string {
	name := ""
	for _, q := range s.machineQuestions(ctx, project, "") {
		if q.State == "open" || q.AnsweredFrom == "" || q.Thread != thread {
			continue
		}
		for i, m := range q.Machines {
			name = ""
			if q.State == "closed" || picked(q.Question, i) == MachineNo {
				name = m.Name
			}
		}
	}
	return name
}

// OnceUnused are the machines of an Allow Once that no thread has taken yet: asked before any thread was named.
func (s *Service) OnceUnused(ctx context.Context, project string) []string {
	var out []string
	for _, q := range s.machineQuestions(ctx, project, "answered") {
		if q.Thread != "" {
			continue
		}
		for i, m := range q.Machines {
			if picked(q.Question, i) == MachineOnce && m.UsedBy == "" && !slices.Contains(out, m.Id) {
				out = append(out, m.Id)
			}
		}
	}
	return out
}

// UseOnce gives the oldest unused Allow Once of a machine to a thread, and says whether there was one.
func (s *Service) UseOnce(ctx context.Context, project, machine, thread string) bool {
	return s.markOnce(ctx, project, []string{machine}, thread, true) > 0
}

// DropOnce ends every unused Allow Once of these machines in the project: you took the access back.
func (s *Service) DropOnce(ctx context.Context, project string, machines []string) {
	s.markOnce(ctx, project, machines, "-", false)
}

// markOnce writes who took the unused Allow Once of these machines (first: only the oldest one) and counts them.
func (s *Service) markOnce(ctx context.Context, project string, machines []string, by string, first bool) int {
	n := 0
	for _, q := range s.machineQuestions(ctx, project, "answered") {
		changed := false
		for i, m := range q.Machines {
			if q.Thread != "" || !slices.Contains(machines, m.Id) || picked(q.Question, i) != MachineOnce || m.UsedBy != "" || (first && n > 0) {
				continue
			}
			m.UsedBy, changed = by, true
			n++
		}
		if !changed {
			continue
		}
		b, _ := jsonOut.Marshal(q.Question)
		if _, err := s.pool.Exec(ctx, `UPDATE questions SET body = $2 WHERE id = $1`, q.Id, b); err == nil {
			s.showQuestion(ctx, q.Question, "question.answered")
		}
	}
	return n
}

// answerMachines takes your answer to a machine question: each machine is allowed once, always or not at all.
func (s *Service) answerMachines(ctx context.Context, who who.Identity, q *pb.Question, ans *pb.QuestionAnswer) error {
	if len(ans.Answers) != len(q.Items) {
		return bad("answer every machine")
	}
	for i := range q.Items {
		if c := ans.Answers[i].Chosen; len(c) != 1 || c[0] < MachineOnce || c[0] > MachineNo || strings.TrimSpace(ans.Answers[i].Text) != "" {
			return bad("a machine takes Allow Once, Always Allow or Don't Allow")
		}
	}
	always := slices.ContainsFunc(ans.Answers, func(a *pb.QuestionAnswerItem) bool { return a.Chosen[0] == MachineAlways })
	// Checked before the answer is stored, so the question stays open and the apps can confirm and send again.
	if always && !s.host.SteppedUp(ctx, who) {
		return &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to always allow a machine", Reason: "passkey"}
	}
	from := ans.From
	switch from {
	case "chat", "inbox", "thread":
	default:
		from = "inbox"
	}
	q.State, q.Answers, q.AnsweredFrom, q.AnsweredBy = "answered", ans.Answers, from, who.Name
	hears := ""
	if q.From == "coordinator" {
		hears = "About using machines. " + machinesSaid(q) + "."
	}
	over, err := s.settle(ctx, who, q, hears, nil)
	if err != nil {
		return err
	}
	// The answer is stored: what follows it must happen even when the person's socket closes now.
	ctx = context.WithoutCancel(ctx)
	for i, m := range q.Machines {
		scope := map[int]string{MachineOnce: "once", MachineAlways: "always", MachineNo: "deny"}[picked(q, i)]
		s.host.Audit(ctx, who.UserID, "project.machine."+scope, map[string]string{"project": q.Project, "thread": q.Thread, "machine": m.Id, "name": m.Name})
		switch {
		case picked(q, i) == MachineAlways:
			s.host.AllowMachine(ctx, q.Project, "", m.Id)
		case picked(q, i) == MachineOnce && q.Thread != "":
			s.host.AllowMachine(ctx, q.Project, q.Thread, m.Id)
		}
	}
	s.showQuestion(ctx, q, "question.answered")
	over()
	s.host.MachinesChanged(ctx, q.Project)
	return nil
}

// machinesSaid is what you said about each machine, for whoever asked.
func machinesSaid(q *pb.Question) string {
	var words []string
	for i, m := range q.Machines {
		switch {
		case picked(q, i) == MachineAlways:
			words = append(words, m.Name+": always allowed for this project")
		case picked(q, i) == MachineOnce && q.Thread != "":
			words = append(words, m.Name+": allowed for this thread only")
		case picked(q, i) == MachineOnce:
			words = append(words, m.Name+": allowed for one thread, the next you start that fits it (name it in needs.prefer)")
		default:
			words = append(words, m.Name+": not allowed. Do not ask for it again unless the person brings it up")
		}
	}
	return strings.Join(words, "; ")
}

// MachinesAllowed folds the open asks the project no longer needs: every machine of the ask is now allowed always.
// allowed says so for a Machine id.
func (s *Service) MachinesAllowed(ctx context.Context, project, by string, allowed func(machine string) bool) {
	for _, q := range s.machineQuestions(ctx, project, "open") {
		if slices.ContainsFunc(q.Machines, func(m *pb.QuestionMachine) bool { return !allowed(m.Id) }) {
			continue
		}
		q.State, q.AnsweredFrom, q.AnsweredBy = "answered", "settings", by
		q.Answers = nil
		for range q.Machines {
			q.Answers = append(q.Answers, &pb.QuestionAnswerItem{Chosen: []int32{MachineAlways}})
		}
		b, _ := jsonOut.Marshal(q.Question)
		if _, err := s.q.SetQuestion(ctx, store.SetQuestionParams{ID: q.Id, State: "answered", Body: b}); err == nil {
			s.showQuestion(ctx, q.Question, "question.answered")
		}
	}
}
