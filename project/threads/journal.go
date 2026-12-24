package threads

import (
	"cmp"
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
const durable = journals.Core

// coreFor is the core of a thread's next run. The daemon of a computer can be one that keeps journals, but none of a
// script or of the agent that drives screens.
func coreFor(pr store.Project, m store.Machine, harness string) int32 {
	f := computers.FactsOf(m)
	if pr.Core == durable && f.Agents && (f.AllAgents || harness != "script" && harness != "computer-use") {
		return durable
	}
	return 0
}

// mailed says whether something said to a thread waits in its agent's mail, for its run or for the next one. A script
// reads nothing.
func (s *Hub) mailed(ctx context.Context, t store.Thread) (bool, error) {
	if t.Harness == "script" {
		return false, nil
	}
	run, err := s.q.ActiveRunForThread(ctx, t.ID)
	if !errors.Is(err, pgx.ErrNoRows) {
		return run.Core == durable, err
	}
	pr, err := s.q.GetProject(ctx, t.ProjectID)
	return pr.Core == durable, err
}

// newRun makes a thread's next run, and has the thread be in a turn: both are so, or neither. words is what an agent that
// knows nothing of the thread is told first. One with a journal hears them once the run has it (give), and only if the
// journal does not say it all.
func (s *Hub) newRun(ctx context.Context, t store.Thread, p store.CreateRunParams, words string) (run store.Run, err error) {
	brief := ""
	if words == "" {
		brief = t.Goal + s.startedFor(ctx, t)
	}
	p.Prompt = cmp.Or(words, brief)
	changed := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		j, err := journals.Read(ctx, q, t.ID)
		if err != nil {
			return err
		}
		// A run without a journal adds nothing to the one that the agent has, and gets all that waits as its prompt.
		leaves := p.Core != durable && (j.N > 0 || len(j.Mail) > 0)
		if leaves {
			if p.Prompt, err = takeMail(ctx, q, t, words, brief); err != nil {
				return err
			}
		}
		if run, err = q.CreateRun(ctx, p); err != nil {
			return err
		}
		if leaves {
			if err := journals.Give(ctx, q, t.ID, run.ID); err != nil {
				return err
			}
		}
		t, changed, err = turn(ctx, q, t.ID, "working", true)
		return err
	})
	if err != nil {
		return run, err
	}
	s.Journals.Changed(t.ID)
	if changed {
		s.EmitState(ctx, t)
	}
	return run, nil
}

// takeMail is all that waits for an agent as the prompt of a run without a journal, after words or, when there is
// nothing else to say, brief.
func takeMail(ctx context.Context, q *store.Queries, t store.Thread, words, brief string) (string, error) {
	j, err := journals.Open(ctx, q, t.ProjectID, t.ID)
	if err != nil {
		return "", err
	}
	if words == "" {
		if _, err := q.LastRunForThread(ctx, t.ID); errors.Is(err, pgx.ErrNoRows) {
			words = brief
		}
	}
	return cmp.Or(asPrompt(words, j.Mail), brief), journals.Take(ctx, q, t.ID, j.Mail...)
}

// begin readies an agent's mail for its next stay. What its journal has open it goes on with by itself; what it knows
// nothing of it has to be told first: all of it, or what a run without a journal did, which had the agent last. words is
// that, and then what to do.
func begin(ctx context.Context, q *store.Queries, t store.Thread, j *journals.Journal, had store.Run, words []*pb.AgentItem) error {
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
	other := had.ID != "" && had.Core != durable
	if j.N > 0 && !other || slices.ContainsFunc(mail, ours) {
		return nil
	}
	if had.ID != "" {
		words[len(words)-1].Id = "past:" + had.ID
	}
	if j.N > 0 {
		words = append([]*pb.AgentItem{{Id: "settle:" + had.ID, Do: journals.Settle}}, words...)
	}
	return journals.SayFirst(ctx, q, t.ID, words...)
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
			words = i.Text // in place of a talk, which always comes before what is ours
		default:
			words += "\n\nNew message: " + i.Text
		}
	}
	return words
}

// say gives a thread a message, stored with ev, what the apps are shown of it, if anything. A thread that has a run is in
// a turn with it.
func (s *Hub) say(ctx context.Context, t store.Thread, in input, ev *pb.StreamEvent) error {
	i := &pb.AgentItem{Id: ids.New("msg"), From: "system", Text: in.text, Now: in.steer}
	if slices.Contains([]string{"human", "coordinator", "peer"}, in.trust) {
		i.From = in.trust
	}
	run, err := s.q.ActiveRunForThread(ctx, t.ID)
	idle := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !idle {
		return err
	}
	changed := false
	stored := func(q *store.Queries) error {
		err := journals.Say(ctx, q, t.ProjectID, t.ID, i)
		if err == nil && !idle {
			t, changed, err = works(ctx, q, t.ID)
		}
		return err
	}
	if ev == nil {
		err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return stored(s.q.WithTx(tx)) })
	} else {
		i.Id = ev.Id
		err = s.host.EmitWith(ctx, eventlog.ThreadStream(t.ID), ev, stored)
	}
	if err != nil {
		return err
	}
	if idle {
		s.place(ctx, t, nil, s.before(ctx, t))
		return nil
	}
	if changed {
		s.EmitState(ctx, t)
	}
	s.sendMail(ctx, run)
	return nil
}

// todo is something for an agent to do that is no message.
func todo(do string) *pb.AgentItem { return &pb.AgentItem{Id: ids.New("do"), From: "human", Do: do} }

// tell gives the agent of a run something to do.
func (s *Hub) tell(ctx context.Context, run store.Run, t store.Thread, do string) error {
	if err := s.Journals.Say(ctx, t.ProjectID, t.ID, todo(do)); err != nil {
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

// settle says that a thread's work is over: nothing that was said before goes on when it is opened again. run is the one
// that it has, if any.
func settle(ctx context.Context, q *store.Queries, t store.Thread, run store.Run) error {
	j, err := journals.Read(ctx, q, t.ID)
	switch {
	case err != nil:
		return err
	case j.N == 0 && run.ID == "":
		return journals.Take(ctx, q, t.ID, j.Mail...)
	case j.N > 0 || run.Core == durable:
		return journals.Say(ctx, q, t.ProjectID, t.ID, todo(journals.Settle))
	}
	return nil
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
	free := s.alone(thread)
	defer free()
	if _, err := s.q.ActiveRunForThread(ctx, thread); err == nil {
		return
	}
	t, err := s.q.GetThread(ctx, thread)
	if err != nil || rests(t.State) || !s.answerWaits(ctx, thread) {
		return
	}
	s.place(ctx, t, nil, s.goOn(ctx, t))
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
	if err := s.Journals.Store(ctx, j, lines, eventlog.ThreadStream(r.ThreadID), evs, nil); err != nil {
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
	free := s.alone(t.ID)
	tell := s.follows(ctx, r, t, j)
	free()
	tell()
}

func (s *Hub) follows(ctx context.Context, r store.Run, t store.Thread, j *journals.Journal) (tell func()) {
	tell = func() {}
	if cur, err := s.q.GetRun(ctx, r.ID); err != nil || isOver(cur) {
		return tell // the project side ended the stay, and said then how the thread stands
	}
	if !j.Idle {
		// It works again by itself, on an answer that came late.
		s.works(ctx, t.ID)
		return tell
	}
	// A stay can begin with lines that the one before it did not send any more, and end a turn of that.
	by, reason := r.ID, "exit"
	if last, err := s.log.Last(ctx, eventlog.ThreadStream(t.ID), []string{"turn_end"}, 1); err == nil && len(last) > 0 {
		by, _, _ = strings.Cut(last[0].Id, ":")
		reason = last[0].GetTurnEnd().GetReason()
	}
	if by == r.ID && reason == "limited" {
		s.limited(ctx, r, t)
		return tell
	}
	// A message can have come since the journal was read: whoever said it saw a thread in a turn.
	if s.waits(ctx, r) {
		return tell
	}
	return s.turnDone(ctx, r, t, by, reason)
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
	// Before its first line the journal still says how the stay before it ended.
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil && s.Journals.Began(ctx, r.ThreadID, r.ID) {
		s.inStep(ctx, r, t, j, false)
	}
}
