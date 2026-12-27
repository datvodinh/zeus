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

// A thread's agent has a journal, which its computer writes, and a run is the agent's stay on one. What is said to the agent
// is in its mail until a line shows it, whichever run has it by then.

// newRun makes a thread's next run, and has the thread be in a turn: both are so, or neither.
func (s *Hub) newRun(ctx context.Context, t store.Thread, p store.CreateRunParams) (run store.Run, err error) {
	changed := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if run, err = q.CreateRun(ctx, p); err != nil {
			return err
		}
		t, changed, err = turn(ctx, q, t.ID, "working", true)
		return err
	})
	if err == nil && changed {
		s.EmitState(ctx, t)
	}
	return run, err
}

// begin readies an agent's mail for its next stay. What its journal has open it goes on with by itself. One that knows
// nothing of its thread is told the goal first or, when more was done there than its journal has, the talk.
func begin(ctx context.Context, q *store.Queries, t store.Thread, j *journals.Journal, talk, next string) error {
	var old, mail []*pb.AgentItem
	for _, i := range j.Mail {
		switch {
		case i.Do == journals.Settle && j.N == 0: // it has begun nothing that could be settled
			old, mail = append(append(old, mail...), i), nil
		case i.Do == journals.Model: // the stay begins with the thread's model
			old = append(old, i)
		default:
			mail = append(mail, i)
		}
	}
	if err := journals.Take(ctx, q, t.ID, old...); err != nil {
		return err
	}
	if j.N > 0 || slices.ContainsFunc(mail, func(i *pb.AgentItem) bool { return i.Do == "" && i.From == "" }) {
		return nil // the app's own words are there
	}
	var first []*pb.AgentItem
	if talk != "" {
		first = append(first, &pb.AgentItem{Id: "talk", Do: journals.Talk, Text: talk})
	}
	if next != goOn || !slices.ContainsFunc(mail, func(i *pb.AgentItem) bool { return i.Do == "" }) {
		first = append(first, &pb.AgentItem{Id: "goal", Text: next})
	}
	return journals.SayFirst(ctx, q, t.ID, first...)
}

// say gives a thread a message, stored with ev, what the apps are shown of it, if anything. A thread that has a run is in
// a turn with it. A script reads nothing: its command runs once more, unless it does now.
func (s *Hub) say(ctx context.Context, t store.Thread, in input, ev *pb.StreamEvent) error {
	if t.Harness == "script" {
		if err := s.keep(ctx, t.ID, ev, in.also); err != nil {
			return err
		}
		s.place(ctx, t, nil)
		return nil
	}
	i := &pb.AgentItem{Id: cmp.Or(in.id, ids.New("msg")), From: "system", Text: in.text, Now: in.steer}
	if slices.Contains([]string{"human", "coordinator", "peer"}, in.trust) {
		i.From = in.trust
	}
	run, err := s.q.ActiveRunForThread(ctx, t.ID)
	idle := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !idle {
		return err
	}
	changed := false
	err = s.keep(ctx, t.ID, ev, func(q *store.Queries) error {
		err := journals.Say(ctx, q, t.ProjectID, t.ID, i)
		if err == nil && !idle {
			t, changed, err = works(ctx, q, t.ID)
		}
		if err == nil && in.also != nil {
			err = in.also(q)
		}
		return err
	})
	if err != nil {
		return err
	}
	if idle {
		s.place(ctx, t, nil)
		return nil
	}
	if changed {
		s.EmitState(ctx, t)
	}
	s.sendMail(ctx, run)
	return nil
}

// keep stores an event of a thread, if there is one, and what also writes: all of it, or nothing.
func (s *Hub) keep(ctx context.Context, thread string, ev *pb.StreamEvent, also func(*store.Queries) error) error {
	switch {
	case ev != nil:
		return s.host.EmitWith(ctx, eventlog.ThreadStream(thread), ev, also)
	case also != nil:
		return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return also(s.q.WithTx(tx)) })
	}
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

// sendMail sends an agent what waits for it. One that is between turns would begin the next one with that.
func (s *Hub) sendMail(ctx context.Context, run store.Run) {
	j, err := s.Journals.Read(ctx, run.ThreadID)
	if err == nil && (isOver(run) || !j.Idle || !j.Wants() || !s.keyHolds(ctx, run)) {
		s.Journals.Send(ctx, s.online.Get(pgval.Text(run.MachineID)), run.ThreadID, run.ID)
	}
}

// settle says that a thread's work is over: nothing that was said before goes on when it is opened again. A computer that
// was given the agent may have it all by now, also when that is not here yet.
func settle(ctx context.Context, q *store.Queries, t store.Thread) error {
	j, err := journals.Read(ctx, q, t.ID)
	if err != nil {
		return err
	}
	if j.N == 0 && j.Run == "" {
		return journals.Take(ctx, q, t.ID, j.Mail...)
	}
	return journals.Say(ctx, q, t.ProjectID, t.ID, todo(journals.Settle))
}

// waits says whether something waits that a run's agent has a turn for. Who ends the run need not mind the error: a thread
// with something to do and no run is found (PlaceStrays).
func (s *Hub) waits(ctx context.Context, r store.Run) (j *journals.Journal, waits bool, err error) {
	if j, err = s.Journals.Read(ctx, r.ThreadID); err != nil || j.Wants() {
		return j, err == nil, err
	}
	waits, err = s.q.AnswerWaits(ctx, r.ThreadID)
	return j, waits, err
}

// Answered: a call of a thread's agent has its answer. An agent that no run has by now gets one, and hears it there.
func (s *Hub) Answered(ctx context.Context, thread string) {
	free := s.alone(thread)
	defer free()
	if _, err := s.q.ActiveRunForThread(ctx, thread); err == nil {
		return
	}
	t, err := s.q.GetThread(ctx, thread)
	if err != nil || rests(t.State) {
		return
	}
	if waits, err := s.q.AnswerWaits(ctx, thread); err == nil && waits {
		s.place(ctx, t, nil)
	}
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
	lines, err := s.Journals.News(ctx, j, p.Lines)
	if err != nil {
		return nil, err
	}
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
	if cur, err := s.q.GetRun(ctx, r.ID); err == nil && !isOver(cur) && (!j.Idle || !j.Wants() || !s.keyHolds(ctx, cur)) {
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
	if t, ended, err := s.follow(ctx, r, evs); err == nil {
		s.inStep(ctx, r, t, j, ended)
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
		// It goes on by itself, with what was said in its turn or on an answer that came late.
		s.works(ctx, t.ID)
		s.keyHolds(ctx, r)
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
	if _, waits, err := s.waits(ctx, r); err != nil || waits {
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
