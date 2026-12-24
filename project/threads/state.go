package threads

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/project/journals"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// rests: nothing goes on by itself in a thread in this state.
func rests(state string) bool { return state == "paused" || state == "done" || state == "failed" }

// SetState moves a thread for a person, or for the one who places its runs.
func (s *Hub) SetState(ctx context.Context, id, state, reason, fix string) store.Thread {
	return s.set(ctx, store.SetThreadStateParams{ID: id, State: state, Reason: reason, Fix: fix, InTurn: pgtype.Bool{Valid: rests(state)}})
}

func (s *Hub) set(ctx context.Context, p store.SetThreadStateParams) store.Thread {
	t, err := s.q.SetThreadState(ctx, p)
	if err == nil {
		s.EmitState(ctx, t)
	}
	return t
}

// Move is SetState for what comes of a thread's agent. One that was paused or resolved meanwhile stays as it is, and
// false comes back with it.
func (s *Hub) Move(ctx context.Context, id, state, reason, fix string) (store.Thread, bool) {
	t, err := s.q.MoveThread(ctx, store.MoveThreadParams{ID: id, State: state, Reason: reason, Fix: fix, InTurn: pgtype.Bool{Valid: rests(state)}})
	if err != nil {
		t, _ = s.q.GetThread(ctx, id)
		return t, false
	}
	s.EmitState(ctx, t)
	return t, true
}

// works has a thread be in a turn, as its agent has something to do, unless it was paused or resolved meanwhile.
func (s *Hub) works(ctx context.Context, id string) {
	if t, changed, err := works(ctx, s.q, id); err == nil && changed {
		s.EmitState(ctx, t)
	}
}

// works is the same in a transaction. If something changed the apps are to be told after it.
func works(ctx context.Context, q *store.Queries, id string) (t store.Thread, changed bool, err error) {
	if t, err = q.GetThread(ctx, id); err != nil || t.InTurn && t.State == "working" && t.Reason == "" && t.Fix == "" {
		return t, false, err
	}
	t, err = q.MoveThread(ctx, store.MoveThreadParams{ID: id, State: "working", InTurn: pgtype.Bool{Bool: true, Valid: true}})
	if errors.Is(err, pgx.ErrNoRows) {
		return t, false, nil
	}
	return t, true, err
}

// EmitState tells the apps how a thread stands.
func (s *Hub) EmitState(ctx context.Context, t store.Thread) {
	s.latest(ctx, t, func(t store.Thread) {
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: PB(t)}}})
		s.emitCard(ctx, t)
	})
}

// ShowThreads shows the apps each thread that they were last shown otherwise than it is, and closes the questions of those
// that are done: whoever changed one was stopped before that.
func (s *Hub) ShowThreads(ctx context.Context) {
	wrong, _ := s.q.ThreadsShownWrong(ctx)
	for _, t := range wrong {
		s.EmitState(ctx, t)
	}
	asked, _ := s.q.DoneThreadsAsked(ctx)
	for _, t := range asked {
		s.Inbox.CloseQuestions(ctx, t.ID)
	}
}

// emitCard tells the project's chat; a script's thread has no card there.
func (s *Hub) emitCard(ctx context.Context, t store.Thread) {
	if t.Harness != "script" {
		s.host.Emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Id: "card:" + t.ID, Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: PB(t)}}})
	}
}

// emitFinished puts a turn's end on the thread's stream.
func (s *Hub) emitFinished(ctx context.Context, t store.Thread, run, kind, summary string) {
	s.latest(ctx, t, func(t store.Thread) {
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "finished:" + run, Kind: kind, Body: &pb.StreamEvent_ThreadFinished{ThreadFinished: &pb.ThreadFinished{Thread: PB(t), Summary: summary}}})
	})
}

// latest runs emit with the thread as it stands now, one at a time: a record read before another writer's change must
// not go out after it.
func (s *Hub) latest(ctx context.Context, t store.Thread, emit func(store.Thread)) {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	if cur, err := s.q.GetThread(ctx, t.ID); err == nil {
		t = cur
	}
	emit(t)
}

// SetTurn moves a thread into a turn (working, live dot) or between turns (working or review_ready, no dot).
func (s *Hub) SetTurn(ctx context.Context, id, state string, inTurn bool) store.Thread {
	t, changed, err := turn(ctx, s.q, id, state, inTurn)
	if err == nil && changed {
		s.EmitState(ctx, t)
	}
	return t
}

// turn is SetTurn in a transaction. If something changed the apps are to be told after it.
func turn(ctx context.Context, q *store.Queries, id, state string, inTurn bool) (t store.Thread, changed bool, err error) {
	if t, err = q.GetThread(ctx, id); err != nil || t.InTurn == inTurn && t.State == state && t.Reason == "" && t.Fix == "" {
		return t, false, err
	}
	t, err = q.SetThreadState(ctx, store.SetThreadStateParams{ID: id, State: state, InTurn: pgtype.Bool{Bool: inTurn, Valid: true}})
	return t, true, err
}

// IdleState is what a thread between turns shows: needs_you when its turn ended with a question open, review_ready
// when it left outputs, else working.
func (s *Hub) IdleState(ctx context.Context, id string) string {
	if open, err := s.q.OpenQuestionsForThread(ctx, pgval.PText(id)); err == nil && len(open) > 0 {
		return "needs_you"
	}
	if evs, err := s.log.Last(ctx, eventlog.ThreadStream(id), []string{"output.added"}, 1); err == nil && len(evs) > 0 {
		return "review_ready"
	}
	return "working"
}

// Resolve: the thread is done, by you or the coordinator. Its process closes; a message to it is kept and shown,
// and only you or the coordinator reopen it.
func (s *Hub) Resolve(ctx context.Context, id string) (store.Thread, error) {
	free := s.alone(id)
	t, was, err := s.done(ctx, id)
	free()
	if err != nil || was {
		return t, err
	}
	if s.Credentials != nil {
		s.Credentials.Release(ctx, seam.ConnectionAt{Project: t.ProjectID, Thread: t.ID})
	}
	summary := s.LastSummary(ctx, t.ID)
	s.host.SessionFinished(ctx, t, summary, false)
	s.State.ThreadResolved(ctx, t, summary)
	go s.ReplacePaused(context.WithoutCancel(ctx))
	return t, nil
}

// done puts a thread away. was says that it was already.
func (s *Hub) done(ctx context.Context, id string) (t store.Thread, was bool, err error) {
	if t, err = s.q.GetThread(ctx, id); err != nil {
		return t, false, wire.Errf("not_found", "no such thread")
	}
	if t.State == "done" {
		return t, true, nil
	}
	t, err = s.closeRun(ctx, t, "resolved", func(q *store.Queries, run store.Run) (store.Thread, error) {
		if err := settle(ctx, q, t, run); err != nil {
			return t, err
		}
		return rest(ctx, q, t.ID, "done", "")
	})
	if err != nil {
		return t, false, err
	}
	s.EmitState(ctx, t)
	s.Inbox.CloseQuestions(ctx, t.ID)
	// An Allow Once ends with the thread: reopened, it asks again.
	if n := NeedsFromJSON(t.Needs); len(n.Granted) > 0 {
		n.Granted = nil
		s.setNeeds(ctx, t.ID, n)
	}
	return t, false, nil
}

func rest(ctx context.Context, q *store.Queries, id, state, reason string) (store.Thread, error) {
	return q.SetThreadState(ctx, store.SetThreadStateParams{ID: id, State: state, Reason: reason, InTurn: pgtype.Bool{Valid: true}})
}

// Reopen: a resolved thread goes back between turns; the next message starts a run from its checkpoint.
func (s *Hub) Reopen(ctx context.Context, id string) (store.Thread, error) {
	free := s.alone(id)
	defer free()
	t, err := s.q.GetThread(ctx, id)
	if err != nil {
		return t, wire.Errf("not_found", "no such thread")
	}
	if t.State != "done" && t.State != "failed" {
		return t, bad("the thread is not resolved")
	}
	return s.SetTurn(ctx, t.ID, s.IdleState(ctx, t.ID), false), nil
}

func (s *Hub) LastSummary(ctx context.Context, thread string) string {
	if lr, err := s.q.LastRunForThread(ctx, thread); err == nil {
		return lr.Summary
	}
	return ""
}

// Message is your message (or the coordinator's) to a thread: into the running process, or a new run.
func (s *Hub) Message(ctx context.Context, m Message) (string, error) {
	msg, trust := strings.TrimSpace(m.Text), m.Trust
	if msg == "" {
		return "", bad("empty message")
	}
	quote, err := checkQuote(m.Quote)
	if err != nil {
		return "", err
	}
	free := s.alone(m.Thread)
	defer free()
	t, err := s.q.GetThread(ctx, m.Thread)
	if err != nil {
		return "", wire.Errf("not_found", "no such thread")
	}
	stream := eventlog.ThreadStream(t.ID)
	um := &pb.UserMessage{Text: msg, AuthorName: m.Name, Quote: quote}
	if trust == "coordinator" {
		um.Author = "coordinator"
	}
	agentText := quoted(quote) + msg
	if m.ReplyTo != "" {
		reply, _, err := s.host.ReplyRef(ctx, stream, m.ReplyTo)
		if err != nil {
			return "", err
		}
		um.Marks = &pb.MessageMarks{Reply: reply}
		agentText = "(Replying to your message: \"" + reply.Excerpt + "\") " + agentText
	}
	ev := &pb.StreamEvent{Id: ids.New("ev"), Body: &pb.StreamEvent_UserMessage{UserMessage: um}}
	if mailed, err := s.mailed(ctx, t); err != nil {
		return "", err
	} else if mailed {
		return ev.Id, s.say(ctx, t, input{text: agentText, trust: trust, steer: m.Steer}, ev)
	}
	s.host.Emit(ctx, stream, ev)
	s.deliver(ctx, t, input{text: agentText, trust: trust, steer: m.Steer})
	return ev.Id, nil
}

// Deliver hands a message to a thread: into its running process (steer stops the current turn first), or a new run.
func (s *Hub) Deliver(ctx context.Context, threadID, msg, trust string, steer bool) {
	free := s.alone(threadID)
	defer free()
	if t, err := s.q.GetThread(ctx, threadID); err == nil {
		s.deliver(ctx, t, input{text: msg, trust: trust, steer: steer})
	}
}

func (s *Hub) deliver(ctx context.Context, t store.Thread, in input) {
	mailed, err := s.mailed(ctx, t)
	if err == nil && mailed {
		err = s.say(ctx, t, in, nil)
	}
	if err != nil {
		s.logger.Error("give a thread a message", "thread", t.ID, "err", err)
	}
	if err != nil || mailed {
		return
	}
	if run, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
		s.toRun(ctx, t, run, in)
		return
	}
	// No live process: a new run resumes the thread (same machine preferred through the resume session).
	prompt := in.text
	if before := s.before(ctx, t); before != "" {
		prompt = before + "\n\nNew message: " + in.text
	}
	s.place(ctx, t, nil, prompt)
}

// before is what a thread's new run is told ahead of the message that starts it.
func (s *Hub) before(ctx context.Context, t store.Thread) string {
	prev, err := s.q.LastRunForThread(ctx, t.ID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// It never ran: the message must not take the place of what the thread is for.
		return t.Goal + s.startedFor(ctx, t)
	case err == nil && prev.Prompt != "":
		// Its agent never began on what the last run was given.
		return prev.Prompt
	case err == nil && prev.Summary != "":
		out := "Earlier in this thread: " + prev.Summary
		if cl := s.Checkpoints.ChecklistText(ctx, t.ID); cl != "" {
			out += "\n\nYour checklist so far:\n" + cl
		}
		return out
	}
	return ""
}

// toRun gives a message to a thread's active run, now or when the run is on its computer.
func (s *Hub) toRun(ctx context.Context, t store.Thread, run store.Run, in input) {
	s.works(ctx, t.ID)
	// Only a run its computer said it has (running) takes a message directly. One that is starting is on its way
	// there: a message sent now could pass the assignment and reach a computer that does not know the run yet,
	// which drops it.
	if d := s.online.Get(pgval.Text(run.MachineID)); d != nil && run.State == "running" {
		s.send(ctx, d, run.ID, in)
		return
	}
	// The run's computer is away, or the run has not reached it: the message waits for this run (held.go). A
	// second run beside it would be two agents on one thread.
	if err := s.hold(ctx, run.ID, in); err != nil {
		s.logger.Error("hold a message", "run", run.ID, "err", err)
	}
	// The run may have reached its computer between the read above and the hold: the one who saw it arrive found
	// nothing held then, so the message is sent from here. Whichever of the two takes it, it goes once.
	if now, err := s.q.GetRun(ctx, run.ID); err == nil && now.State == "running" {
		if d := s.online.Get(pgval.Text(now.MachineID)); d != nil {
			s.sendHeld(ctx, d, run.ID)
		}
	}
}

// SetModel changes a thread's model, and its agent when harness names another one (setAgent). A model on the same
// agent goes to the live run and applies from its next turn; an empty model is the CLI's default, from the next run.
func (s *Hub) SetModel(ctx context.Context, threadID, harness, model, by string) error {
	free := s.alone(threadID)
	defer free()
	t, err := s.q.GetThread(ctx, threadID)
	if err != nil {
		return wire.Errf("not_found", "no such thread")
	}
	model = strings.TrimSpace(model)
	if harness != "" && harness != t.Harness {
		return s.setAgent(ctx, t, harness, model, by)
	}
	if model != "" && t.Harness != "" && !s.Models.Fits(ctx, t.Harness, t.Provider, model) {
		return wire.Errf("forbidden", "%s does not list %s; pick one of the models it lists", t.Harness, model)
	}
	run, none := s.q.ActiveRunForThread(ctx, t.ID)
	live := none == nil && model != ""
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) (err error) {
		q := s.q.WithTx(tx)
		if t, err = q.SetThreadModel(ctx, store.SetThreadModelParams{ID: t.ID, Model: model}); err != nil || !live {
			return err
		}
		if err := q.SetRunModel(ctx, store.SetRunModelParams{ID: run.ID, Model: model}); err != nil || run.Core != durable {
			return err
		}
		i := todo(journals.Model)
		i.Model = model
		return journals.Say(ctx, q, t.ProjectID, t.ID, i)
	})
	if err != nil {
		return err
	}
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Body: &pb.StreamEvent_ModelChanged{ModelChanged: &pb.ModelChanged{Model: model, By: by}}})
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: PB(t)}}})
	if !live {
		return nil
	}
	if run.Core == durable {
		s.sendMail(ctx, run)
	} else if d := s.online.Get(pgval.Text(run.MachineID)); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunSetModel{RunSetModel: &pb.RunSetModel{Run: run.ID, Model: model}}})
	}
	return nil
}

// ReconcileRuns: the daemon's running list against ours. Runs we moved away get cancelled, a run that is alive
// takes the messages held for it, one that waits for its agent may have it by now (give), and a run we show as running
// that the daemon no longer has is lost (lost.go).
func (s *Hub) ReconcileRuns(ctx context.Context, d *computers.Machine, running []string) {
	for _, id := range running {
		r, err := s.q.GetRun(ctx, id)
		if err != nil || pgval.Text(r.MachineID) != d.ID || isOver(r) {
			_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: id, Reason: "moved"}}})
			continue
		}
		if r.Core == durable {
			s.tend(ctx, r)
		} else if r.State == "running" {
			s.sendHeld(ctx, d, r.ID)
		}
	}
	s.letGone(ctx, d, running)
	runs, err := s.q.ActiveRunsOnMachine(ctx, pgval.PText(d.ID))
	if err != nil {
		return
	}
	for _, r := range runs {
		if r.Core == durable && r.State == "queued" {
			s.again(ctx, r, "queued")
		}
	}
	s.findLost(ctx, d, runs, running)
}

// ResumeRunsOn re-sends queued or starting runs to a machine that just connected.
func (s *Hub) ResumeRunsOn(ctx context.Context, d *computers.Machine) {
	runs, err := s.q.ActiveRunsOnMachine(ctx, pgval.PText(d.ID))
	if err != nil {
		return
	}
	for _, r := range runs {
		s.again(ctx, r, "queued", "starting")
	}
}

// PausedByYou marks a thread you paused; it stays paused until you resume it.
const PausedByYou = "Paused by you"

// Act pauses a thread (its run stops after keeping a summary), resumes or retries it from where it stopped,
// stops the running turn (the session stays), or resolves and reopens it.
func (s *Hub) Act(ctx context.Context, id, action string) error {
	if _, err := s.q.GetThread(ctx, id); err != nil {
		return wire.Errf("not_found", "no such thread")
	}
	switch action {
	case "pause":
		return s.pause(ctx, id)
	case "resume":
		return s.Restart(ctx, id, "paused")
	case "retry":
		return s.Restart(ctx, id, "failed")
	case "stop":
		return s.stop(ctx, id)
	case "resolve":
		_, err := s.Resolve(ctx, id)
		return err
	case "reopen":
		_, err := s.Reopen(ctx, id)
		return err
	}
	return bad("action is pause, resume, retry, stop, resolve or reopen")
}

func (s *Hub) pause(ctx context.Context, id string) error {
	free := s.alone(id)
	defer free()
	t, err := s.q.GetThread(ctx, id)
	if err != nil {
		return err
	}
	if t.State == "done" || t.State == "failed" {
		return bad("the thread already ended")
	}
	t, err = s.closeRun(ctx, t, "paused", func(q *store.Queries, _ store.Run) (store.Thread, error) {
		return rest(ctx, q, t.ID, "paused", PausedByYou)
	})
	if err != nil {
		return err
	}
	s.EmitState(ctx, t)
	// Its slot is free now. The daemon's own word that the run ended comes for a run we already ended and starts nothing,
	// so a thread waiting for the slot is placed from here.
	go s.ReplacePaused(context.WithoutCancel(ctx))
	return nil
}

func (s *Hub) stop(ctx context.Context, id string) error {
	free := s.alone(id)
	defer free()
	t, err := s.q.GetThread(ctx, id)
	if err != nil {
		return err
	}
	run, err := s.q.ActiveRunForThread(ctx, t.ID)
	if err != nil {
		return bad("the thread is not running")
	}
	if run.Core == durable {
		if !t.InTurn || !s.online.Is(pgval.Text(run.MachineID)) {
			return bad("no turn is running")
		}
		return s.tell(ctx, run, t, journals.Stop)
	}
	ts := s.turnOf(run.ID)
	ts.mu.Lock()
	in := ts.inTurn
	ts.mu.Unlock()
	d := s.online.Get(pgval.Text(run.MachineID))
	if !in || d == nil {
		return bad("no turn is running")
	}
	return d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunInput{RunInput: &pb.RunInput{Run: run.ID, Steer: true}}})
}
