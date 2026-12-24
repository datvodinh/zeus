package threads

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	"example.com/app/project/journals"
	"example.com/app/project/steps"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// On the durable core (docs/projects/durable-core) a thread's agent has a journal, which its computer writes, and a run is
// the agent's stay on one. What is said to the agent is in its mail until a line shows it, whichever run has it by then.
const durable = 1

// coreFor is the core of a thread's next run. A script and the agent that drives screens have no journal.
func coreFor(pr store.Project, m store.Machine, harness string) int32 {
	if pr.Core == durable && harness != "script" && harness != "computer-use" && computers.FactsOf(m).Agents {
		return durable
	}
	return 0
}

// mailed says whether something said to a thread waits in its agent's mail, for its run or for the next one.
func (s *Hub) mailed(ctx context.Context, t store.Thread) bool {
	if run, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
		return run.Core == durable
	}
	pr, err := s.q.GetProject(ctx, t.ProjectID)
	return err == nil && pr.Core == durable
}

// newRun makes a thread's next run. words is what an agent that knows nothing of the thread is told first; it hears them
// when it has no journal, or none of what the thread's last run did.
func (s *Hub) newRun(ctx context.Context, t store.Thread, p store.CreateRunParams, words string) (store.Run, error) {
	brief := func() string { return t.Goal + s.startedFor(ctx, t) }
	if j, err := s.Journals.Read(ctx, t.ID); err != nil {
		return store.Run{}, err
	} else if p.Core != durable && j.N == 0 && len(j.Mail) == 0 {
		if p.Prompt = words; words == "" {
			p.Prompt = brief()
		}
		return s.q.CreateRun(ctx, p)
	}
	var run store.Run
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		j, err := journals.Open(ctx, q, t.ProjectID, t.ID)
		if err != nil {
			return err
		}
		last, err := q.LastRunForThread(ctx, t.ID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if words == "" && (last.ID == "" || p.Core == durable) {
			words = brief()
		}
		if p.Core == durable {
			err = begin(ctx, q, t, j, last, words)
		} else {
			// It adds nothing to the journal: it gets all that waits as its prompt.
			if p.Prompt = asPrompt(words, j.Mail); p.Prompt == "" {
				p.Prompt = brief()
			}
			err = journals.Take(ctx, q, t.ID, j.Mail...)
		}
		if err != nil {
			return err
		}
		if run, err = q.CreateRun(ctx, p); err != nil {
			return err
		}
		return journals.Give(ctx, q, t.ID, p.ID)
	})
	s.Journals.Changed(t.ID)
	return run, err
}

// begin readies an agent's mail for its next stay. What its journal has open it goes on with by itself; what it knows
// nothing of it has to be told first.
func begin(ctx context.Context, q *store.Queries, t store.Thread, j *journals.Journal, last store.Run, words string) error {
	settled := -1
	if j.N == 0 {
		// It has begun nothing that could be settled.
		settled = lastSettle(j.Mail)
	}
	var old, mail []*pb.AgentItem
	for k, i := range j.Mail {
		// The stay begins with the thread's model.
		if k <= settled || i.Do == journals.Model {
			old = append(old, i)
		} else {
			mail = append(mail, i)
		}
	}
	if len(old) > 0 {
		if err := journals.Take(ctx, q, t.ID, old...); err != nil {
			return err
		}
	}
	if (j.N == 0 || last.Core != durable) && !slices.ContainsFunc(mail, ours) {
		first := &pb.AgentItem{Id: "goal", Text: words}
		if last.ID != "" {
			first.Id = "past:" + last.ID
		}
		if j.N > 0 {
			return journals.SayFirst(ctx, q, t.ID, &pb.AgentItem{Id: "settle:" + last.ID, Do: journals.Settle}, first)
		}
		return journals.SayFirst(ctx, q, t.ID, first)
	}
	return nil
}

// ours is what the app itself tells an agent about its thread.
func ours(i *pb.AgentItem) bool { return i.Do == "" && i.From == "" }

func lastSettle(mail []*pb.AgentItem) int {
	for k, i := range slices.Backward(mail) {
		if i.Do == journals.Settle {
			return k
		}
	}
	return -1
}

// asPrompt is what waits for an agent as the prompt of a run without a journal.
func asPrompt(words string, mail []*pb.AgentItem) string {
	for _, i := range mail[lastSettle(mail)+1:] {
		switch {
		case i.Text == "":
		case ours(i) || words == "":
			words = i.Text
		default:
			words += "\n\nNew message: " + i.Text
		}
	}
	return words
}

// say gives a thread a message, stored with ev, what the apps are shown of it, if anything.
func (s *Hub) say(ctx context.Context, t store.Thread, in input, ev *pb.StreamEvent) error {
	i := &pb.AgentItem{Id: ids.New("msg"), From: "system", Text: in.text, Now: in.steer}
	if slices.Contains([]string{"human", "coordinator", "peer"}, in.trust) {
		i.From = in.trust
	}
	if ev == nil {
		if err := s.Journals.Say(ctx, t.ProjectID, t.ID, i); err != nil {
			return err
		}
	} else {
		i.Id = ev.Id
		err := s.host.EmitWith(ctx, eventlog.ThreadStream(t.ID), ev, func(q *store.Queries) error {
			return journals.Say(ctx, q, t.ProjectID, t.ID, i)
		})
		if err != nil {
			return err
		}
	}
	// Twice at most: a run that appears while a new one is being placed for this message takes it.
	for range 2 {
		run, err := s.q.ActiveRunForThread(ctx, t.ID)
		if err != nil {
			if !s.place(ctx, t, nil, s.before(ctx, t)) {
				return nil
			}
			continue
		}
		if run.Core == durable {
			s.works(ctx, t.ID)
			s.sendMail(ctx, run)
			return nil
		}
		mail, err := s.Journals.Forget(ctx, t.ID, func(*pb.AgentItem) bool { return true })
		for _, i := range mail {
			if i.Text != "" {
				s.toRun(ctx, t, run, input{text: i.Text, trust: i.From, steer: i.Now})
			}
		}
		return err
	}
	return nil
}

// tell gives the agent of a run something to do that is no message.
func (s *Hub) tell(ctx context.Context, run store.Run, t store.Thread, i *pb.AgentItem) error {
	i.Id, i.From = ids.New("do"), "human"
	if err := s.Journals.Say(ctx, t.ProjectID, t.ID, i); err != nil {
		return err
	}
	s.sendMail(ctx, run)
	return nil
}

// sendMail sends an agent all that waits for it, always from the first item on. What it has already it leaves.
func (s *Hub) sendMail(ctx context.Context, run store.Run) {
	d := s.online.Get(pgval.Text(run.MachineID))
	if d == nil {
		return // it gets it with the first word its computer says of the run
	}
	j, err := s.Journals.Read(ctx, run.ThreadID)
	if err != nil {
		s.logger.Error("read an agent's mail", "run", run.ID, "err", err)
	} else if j.Run == run.ID && len(j.Mail) > 0 {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunInput{RunInput: &pb.RunInput{Run: run.ID, Items: j.Mail}}})
	}
}

// settle says that a thread's work is over: nothing that was said before goes on when it is opened again.
func (s *Hub) settle(ctx context.Context, t store.Thread) {
	j, err := s.Journals.Read(ctx, t.ID)
	run, none := s.q.ActiveRunForThread(ctx, t.ID)
	switch {
	case err == nil && j.N == 0 && none != nil:
		_, err = s.Journals.Forget(ctx, t.ID, func(*pb.AgentItem) bool { return true })
	case err == nil && (j.N > 0 || run.Core == durable):
		err = s.tell(ctx, run, t, &pb.AgentItem{Do: journals.Settle})
	}
	if err != nil {
		s.logger.Error("settle a thread", "thread", t.ID, "err", err)
	}
}

// waits says whether something waits that a run's agent has a turn for.
func (s *Hub) waits(ctx context.Context, r store.Run) bool {
	if r.Core != durable {
		return false
	}
	j, err := s.Journals.Read(ctx, r.ThreadID)
	return err == nil && (j.Wants() || s.answerWaits(ctx, r.ThreadID))
}

func (s *Hub) answerWaits(ctx context.Context, thread string) bool {
	yes, err := s.q.AnswerWaits(ctx, thread)
	return err == nil && yes
}

// Answered: a call of a thread's agent has its answer. An agent that no run has by now gets one, and hears it there.
func (s *Hub) Answered(ctx context.Context, thread string) {
	s.placeMu.Lock()
	defer s.placeMu.Unlock()
	if _, err := s.q.ActiveRunForThread(ctx, thread); err == nil {
		return
	}
	t, err := s.q.GetThread(ctx, thread)
	if err != nil || rests(t.State) || !s.answerWaits(ctx, thread) {
		return
	}
	s.Place(ctx, t, nil, s.goOn(ctx, t))
}

// JournalGet gives the computer that has an agent now the lines of its journal that it does not have.
func (s *Hub) JournalGet(ctx context.Context, d *computers.Machine, p *pb.JournalGet) (*pb.AgentLines, error) {
	r, err := s.host.OwnRun(ctx, d, p.Run)
	if err != nil {
		return nil, err
	}
	if _, err := s.journalOf(ctx, r); err != nil {
		return nil, err
	}
	return s.Journals.Page(ctx, r.ThreadID, p.After)
}

// journalOf is the journal of a run's agent. It is an error when another run has the agent by now.
func (s *Hub) journalOf(ctx context.Context, r store.Run) (*journals.Journal, error) {
	j, err := s.Journals.Read(ctx, r.ThreadID)
	if err == nil && j.Run != r.ID {
		return nil, wire.Errf("conflict", "another run has the agent now")
	}
	return j, err
}

// RunLines stores the next lines of an agent's journal, with what the apps are shown of them, and moves the thread by
// them.
func (s *Hub) RunLines(ctx context.Context, d *computers.Machine, p *pb.RunLines) (*pb.RunLinesAck, error) {
	r, err := s.host.OwnRun(ctx, d, p.Run)
	if err != nil {
		return nil, err
	}
	unlock := s.Journals.Lock(r.ThreadID)
	defer unlock()
	j, err := s.journalOf(ctx, r)
	if err != nil {
		return nil, err
	}
	if err := s.Journals.Fits(ctx, j, p.Lines); err != nil {
		return nil, err
	}
	lines := j.News(p.Lines)
	if len(lines) == 0 {
		return s.upto(ctx, r, j), nil
	}
	evs, err := s.shown(ctx, r, lines)
	if err != nil {
		return nil, err
	}
	s.showScreen(ctx, r, evs)
	if err := s.Journals.Store(ctx, j, lines, eventlog.ThreadStream(r.ThreadID), evs); err != nil {
		s.Steps.Forget(r.ThreadID)
		return nil, err
	}
	// They are stored: what follows from them does not end with the one who sent them.
	ctx = context.WithoutCancel(ctx)
	s.afterLines(ctx, r, j, evs)
	s.host.CaptionScreen(ctx, r, evs)
	return s.upto(ctx, r, j), nil
}

// upto says how far an agent's journal is here, and what waits for the agent: a daemon that has just started hears it so
// before it starts a program. A run that is over by now would begin with it all the same.
func (s *Hub) upto(ctx context.Context, r store.Run, j *journals.Journal) *pb.RunLinesAck {
	ack := &pb.RunLinesAck{Upto: j.N}
	if len(j.Mail) == 0 {
		return ack
	}
	if cur, err := s.q.GetRun(ctx, r.ID); err == nil && cur.State != "finished" && cur.State != "failed" {
		ack.Items = j.Mail
	}
	return ack
}

// shown are the events the apps get of lines: each under its run's id, and after a tool call that is over its step. It
// takes the pictures out of the lines.
func (s *Hub) shown(ctx context.Context, r store.Run, lines []*pb.AgentLine) ([]*pb.StreamEvent, error) {
	var evs []*pb.StreamEvent
	over := map[string]bool{}
	of := map[string]bool{r.ID: true}
	for _, l := range lines {
		if !of[l.Run] {
			// One that is not known is from before this side lost its last records.
			o, err := s.q.GetRun(ctx, l.Run)
			if err == nil && o.ThreadID != r.ThreadID {
				return nil, bad("line %d is of another thread", l.N)
			}
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
			of[l.Run] = true
		}
		if l.Event == nil {
			continue
		}
		ev := proto.CloneOf(l.Event)
		ev.Stream, ev.Seq = "", 0
		if st := ev.GetStep(); st != nil {
			l.Event.GetStep().Screenshot = nil
			s.Steps.Number(ctx, r, ev, st)
			evs = append(evs, ev)
			continue
		}
		if ev.Id == "" {
			ev.Id = ids.New("ev")
		}
		ev.Id = l.Run + ":" + ev.Id
		evs = append(evs, ev)
		if step := steps.Of(ev); step != nil && !over[ev.Id] && !s.wasOver(ctx, r.ThreadID, ev.Id) {
			over[ev.Id] = true
			s.Steps.Number(ctx, r, step, step.GetStep())
			evs = append(evs, step)
		}
	}
	return evs, nil
}

// wasOver says whether a tool call was over before: it has its step then.
func (s *Hub) wasOver(ctx context.Context, thread, id string) bool {
	rows, err := s.q.EventsByID(ctx, store.EventsByIDParams{Stream: eventlog.ThreadStream(thread), ID: id})
	return err == nil && slices.ContainsFunc(rows, func(r store.Event) bool {
		ev := &pb.StreamEvent{}
		return jsonIn.Unmarshal(r.Body, ev) == nil && steps.Of(ev) != nil
	})
}

// afterLines keeps a thread in step with its agent's journal, in which lines are new.
func (s *Hub) afterLines(ctx context.Context, r store.Run, j *journals.Journal, evs []*pb.StreamEvent) {
	if t, ends, err := s.follow(ctx, r, evs); err == nil {
		s.inStep(ctx, r, t, j, len(ends) > 0)
	}
}

// inStep has a thread be in a turn for as long as its agent has something to do. ended says that the apps were shown the
// end of a turn just now.
func (s *Hub) inStep(ctx context.Context, r store.Run, t store.Thread, j *journals.Journal, ended bool) {
	if t.InTurn != j.Idle && !ended {
		return
	}
	cur, err := s.q.GetRun(ctx, r.ID)
	if err != nil || cur.State == "finished" || cur.State == "failed" {
		return // the project side ended the stay, and said then how the thread stands
	}
	if !j.Idle {
		// It works again by itself, on an answer that came late.
		s.works(ctx, t.ID)
		return
	}
	// A stay can begin with lines that the one before it did not send any more, and end a turn of that.
	by, reason := r.ID, "exit"
	if last, err := s.log.Last(ctx, eventlog.ThreadStream(t.ID), []string{"turn_end"}, 1); err == nil && len(last) > 0 {
		by, _, _ = strings.Cut(last[0].Id, ":")
		reason = last[0].GetTurnEnd().GetReason()
	}
	if by == r.ID && reason == "limited" {
		s.limited(ctx, r, t)
		return
	}
	// A message can have come since the journal was read, or come in this moment: whoever said it saw a thread in a turn.
	if s.waits(ctx, r) {
		return
	}
	if s.turnDone(ctx, r, t, by, reason); s.waits(ctx, r) {
		s.works(ctx, t.ID)
	}
}

// tend is what a heartbeat does for an agent that its computer has: it sends what waits, and comes to what this side did
// not come to because it was stopped right after it had stored a line.
func (s *Hub) tend(ctx context.Context, r store.Run) {
	unlock := s.Journals.Lock(r.ThreadID)
	defer unlock()
	j, err := s.journalOf(ctx, r)
	if err != nil {
		return
	}
	if len(j.Mail) > 0 {
		s.sendMail(ctx, r)
	}
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil && j.N > 0 {
		s.inStep(ctx, r, t, j, false)
	}
}
