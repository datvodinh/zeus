package inbox

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project asks before it uses a machine: one question with the action MachineAction and an item a machine. The
// answered question is the record of an Allow Once no thread has taken yet; Always goes to the project's list and an
// Allow Once for a thread to that thread's needs, with the answer.

// MachineAction is the action of a question that asks to use machines.
const MachineAction = "machine"

// The options of every item of a machine question, in this order.
const (
	MachineOnce   = 0
	MachineAlways = 1
	MachineNo     = 2
)

// AskMachines asks you whether the project may use these machines, in the chat, the Inbox and the thread it is for
// (empty: no thread yet). A machine with an ask still open in the project is left out, and for a thread one you refused;
// with none left it asks nothing and answers nil.
func (s *Service) AskMachines(ctx context.Context, project, thread, from string, ms []store.Machine) (*pb.Question, error) {
	s.machines.Lock()
	defer s.machines.Unlock()
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return nil, wire.Missing(err, "no such project")
	}
	asks, err := s.MachineAsks(ctx, project)
	if err != nil {
		return nil, err
	}
	once := "The next thread only"
	if thread != "" {
		once = "This thread only"
	}
	q := &pb.Question{Project: project, ProjectName: pr.Name, Thread: thread, From: from, Action: MachineAction}
	var names []string
	for _, m := range ms {
		no, _ := asks.Refused(m.ID)
		if asks.Open(m.ID) || no && thread != "" || slices.ContainsFunc(q.Machines, is(m.ID)) {
			continue
		}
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

func is(machine string) func(*pb.QuestionMachine) bool {
	return func(m *pb.QuestionMachine) bool { return m.Id == machine }
}

// MachineAsks are a project's questions about machines as they stood in one moment, in the order they were answered, the
// open ones last. Looked up one after the other, what you say in between would be in one of them and not in the next.
type MachineAsks []machineAsk

// machineAsk is a question about machines (or repositories) and when it was answered.
type machineAsk struct {
	*pb.Question
	answered time.Time
}

func (s *Service) MachineAsks(ctx context.Context, project string) (MachineAsks, error) {
	return s.asksAbout(ctx, project, MachineAction)
}

// asksAbout are the project's questions with this action, in the order of MachineAsks.
func (s *Service) asksAbout(ctx context.Context, project, action string) ([]machineAsk, error) {
	rows, err := s.pool.Query(ctx, `SELECT body, state, answered_at FROM questions WHERE project_id = $1 AND body->>'action' = $2
		ORDER BY answered_at NULLS LAST, created_at`, project, action)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (machineAsk, error) {
		var b []byte
		var state string
		var at pgtype.Timestamptz
		err := row.Scan(&b, &state, &at)
		q := &pb.Question{}
		_ = jsonIn.Unmarshal(b, q)
		q.State = state
		return machineAsk{Question: q, answered: at.Time}, err
	})
}

// picked is the option you chose for the i-th machine of an answered question, -1 for none.
func picked(q *pb.Question, i int) int {
	if q.State != "answered" || i >= len(q.Answers) || len(q.Answers[i].Chosen) != 1 {
		return -1
	}
	return int(q.Answers[i].Chosen[0])
}

// Open says an ask about the machine is open in the project.
func (as MachineAsks) Open(machine string) bool {
	return slices.ContainsFunc(as, func(q machineAsk) bool { return q.State == "open" && slices.ContainsFunc(q.Machines, is(machine)) })
}

// Refused says your last word on the machine in this project was no (Don't Allow, or its ask deleted), and when you said
// it. A later Allow Once or Always Allow takes the no back.
func (as MachineAsks) Refused(machine string) (bool, time.Time) {
	no, at := false, time.Time{}
	for _, q := range as {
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
func (as MachineAsks) RefusedTo(thread string) string {
	name := ""
	for _, q := range as {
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

// Once are the machines of an Allow Once that no thread has taken yet: asked before any thread was named.
func (as MachineAsks) Once() []string {
	var out []string
	for _, q := range as {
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

// UseOnce lets a thread use a machine by the oldest unused Allow Once of it, and says whether there was one.
func (s *Service) UseOnce(ctx context.Context, project, machine, thread string) (bool, error) {
	n, err := s.markOnce(ctx, project, []string{machine}, thread)
	return n > 0, err
}

// DropOnce ends every unused Allow Once of these machines in the project: you took the access back.
func (s *Service) DropOnce(ctx context.Context, project string, machines []string) {
	if _, err := s.markOnce(ctx, project, machines, ""); err != nil {
		s.logger.Error("end an Allow Once", "project", project, "machines", machines, "err", err)
	}
}

// markOnce writes who took the unused Allow Once of these machines, and counts them. A thread takes the oldest one, and
// nobody ("") all of them.
func (s *Service) markOnce(ctx context.Context, project string, machines []string, thread string) (n int, err error) {
	s.machines.Lock()
	defer s.machines.Unlock()
	asks, err := s.MachineAsks(ctx, project)
	for _, q := range asks {
		was := n
		for i, m := range q.Machines {
			if q.Thread != "" || !slices.Contains(machines, m.Id) || picked(q.Question, i) != MachineOnce || m.UsedBy != "" || thread != "" && n > 0 {
				continue
			}
			m.UsedBy = cmp.Or(thread, "-")
			n++
		}
		if n == was {
			continue
		}
		b, _ := jsonOut.Marshal(q.Question)
		if err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE questions SET body = $2 WHERE id = $1`, q.Id, b); err != nil || thread == "" {
				return err
			}
			return s.q.WithTx(tx).AllowThreadMachine(ctx, store.AllowThreadMachineParams{ID: thread, Machine: machines[0]})
		}); err != nil {
			return 0, err
		}
		s.showQuestion(ctx, q.Question, "question.answered")
	}
	return n, err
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
	q.State, q.Answers, q.AnsweredFrom, q.AnsweredBy = "answered", ans.Answers, answeredFrom(ans.From), who.Name
	hears := ""
	if q.From == "coordinator" {
		hears = "About using machines. " + machinesSaid(q) + "."
	}
	over, err := s.settle(ctx, who, q, hears, nil, func(tx *store.Queries) (err error) {
		for i, m := range q.Machines {
			switch {
			case err != nil:
			case picked(q, i) == MachineAlways:
				err = tx.AllowProjectMachine(ctx, store.AllowProjectMachineParams{ID: q.Project, Machine: m.Id})
			case picked(q, i) == MachineOnce && q.Thread != "":
				err = tx.AllowThreadMachine(ctx, store.AllowThreadMachineParams{ID: q.Thread, Machine: m.Id})
			}
		}
		return err
	})
	if err != nil {
		return err
	}
	// The answer is stored: what follows it must happen even when the person's socket closes now.
	ctx = context.WithoutCancel(ctx)
	for i, m := range q.Machines {
		scope := map[int]string{MachineOnce: "once", MachineAlways: "always", MachineNo: "deny"}[picked(q, i)]
		s.host.Audit(ctx, who.UserID, "project.machine."+scope, map[string]string{"project": q.Project, "thread": q.Thread, "machine": m.Id, "name": m.Name})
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
	asks, err := s.MachineAsks(ctx, project)
	if err != nil {
		s.logger.Error("fold the asks for machines", "project", project, "err", err)
	}
	for _, q := range asks {
		if q.State != "open" || slices.ContainsFunc(q.Machines, func(m *pb.QuestionMachine) bool { return !allowed(m.Id) }) {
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
