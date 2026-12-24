package chat

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// wakeTurn is one hand-out of a wake: the computer that runs it and which hand-out it is. A wake given out again is
// a new turn, and what the one before it still sends is refused.
type wakeTurn struct {
	machine string
	attempt int32
	kind    string
	start   time.Time
	reads   atomic.Int32
	// unheard counts the heartbeats in a row in which its computer left the turn out. Coordinator.mu guards it.
	unheard int

	mu    sync.Mutex
	reply *wakeReply // set once the turn posted its reply with post_message
	calls map[int64]*wakeCall

	// storing lets one batch of live output in at a time; stored is the number of the last event kept.
	storing sync.Mutex
	stored  int64
}

// wakeCall is one numbered tool call of a turn. Its answer stands once done is closed.
type wakeCall struct {
	done chan struct{}
	res  string
	err  error
}

// turn is the turn a wake has now, or nil.
func (s *Coordinator) turn(wake string) *wakeTurn {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.turns[wake]
}

// turnOf is the turn a computer speaks for, or nil when it does not run it (any more). An older daemon does not
// say which hand-out it runs.
func (s *Coordinator) turnOf(machine, wake string, attempt int32) *wakeTurn {
	t := s.turn(wake)
	if t == nil || t.machine != machine || attempt > 0 && attempt != t.attempt {
		return nil
	}
	return t
}

// ended forgets a turn, and says whether the wake still had it: a turn ends once.
func (s *Coordinator) ended(wake string, t *wakeTurn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.turns[wake] != t {
		return false
	}
	delete(s.turns, wake)
	return true
}

// once carries a numbered call out one time. A computer whose connection ended before the answer sends the call
// again, and gets the answer of the first. An older daemon numbers none, and sends none twice.
func (t *wakeTurn) once(ctx context.Context, call int64, do func() (string, error)) (string, error) {
	if call <= 0 {
		return do()
	}
	t.mu.Lock()
	c, again := t.calls[call]
	if !again {
		if t.calls == nil {
			t.calls = map[int64]*wakeCall{}
		}
		c = &wakeCall{done: make(chan struct{})}
		t.calls[call] = c
	}
	t.mu.Unlock()
	if !again {
		defer close(c.done)
		c.res, c.err = do()
		return c.res, c.err
	}
	select {
	case <-c.done:
		return c.res, c.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// keep hands store what of a batch is not kept yet: one sent again after a lost connection may have been.
func (t *wakeTurn) keep(b *pb.CoordEvents, store func([]*pb.StreamEvent) error) error {
	t.storing.Lock()
	defer t.storing.Unlock()
	if b.First <= 0 {
		return store(b.Events)
	}
	n := int64(len(b.Events))
	if err := store(b.Events[min(max(0, t.stored+1-b.First), n):]); err != nil {
		return err
	}
	t.stored = max(t.stored, b.First-1+n)
	return nil
}

// replied notes that the turn's reply went out through post_message.
func (t *wakeTurn) replied(context.Context) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.reply == nil {
		t.reply = &wakeReply{}
	}
}

func (t *wakeTurn) itsReply() *wakeReply {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.reply
}

func (t *wakeTurn) byPerson() bool { return t.kind == "chat.message" }

// budget refuses a read past the turn's budget, and any call once its time is up. A computer that numbers its calls
// keeps the time itself, and stops the clock while it has no connection.
func (t *wakeTurn) budget(_ context.Context, call *pb.CoordToolCall) error {
	if call.Call <= 0 && time.Since(t.start) > turnLimit(t.kind)+30*time.Second {
		return errTurnOver
	}
	if !readTools[call.Tool] {
		return nil
	}
	if n := t.reads.Add(1); t.byPerson() && n > readBudget {
		t.reads.Add(-1)
		return errRead
	}
	return nil
}

// errNoWake tells a computer that nobody waits for what it sends about a wake; errStore, that it can try again.
var (
	errNoWake = wire.Errf("forbidden", "this computer does not run that wake")
	errStore  = wire.Errf("unavailable", "the records do not answer")
)

// wakeRow is a wake's row, or why it could not be read, for the computer that asked.
func (s *Coordinator) wakeRow(ctx context.Context, id string) (store.Wake, error) {
	w, err := s.q.GetWake(ctx, id)
	switch {
	case err == nil:
		return w, nil
	case errors.Is(err, pgx.ErrNoRows):
		return w, errNoWake
	}
	return w, errStore
}

// coordEvents puts the host's live output into the project chat while the wake runs: thinking, tool calls, and its
// text as the coordinator's message, streamed by append. post_message calls show as the message they post. Once
// post_message has posted the reply (no thread_refs), later text in the wake is the host narrating what it did, not a
// message for the person, and is left out.
func (s *Coordinator) coordEvents(ctx context.Context, t *wakeTurn, b *pb.CoordEvents) error {
	w, err := s.wakeRow(ctx, b.Wake)
	if err != nil {
		return err
	}
	return t.keep(b, func(events []*pb.StreamEvent) error {
		out := liveChat(w.ID, events, t.itsReply)
		if len(out) == 0 {
			return nil
		}
		if _, err := s.log.AppendMany(ctx, eventlog.ChatStream(w.ProjectID), out); err != nil {
			s.logger.Error("coordinator live events", "err", err)
			return errStore
		}
		return nil
	})
}

// coordWorking marks the project chat while a wake runs.
func (s *Coordinator) coordWorking(ctx context.Context, project, wake string, on bool) {
	s.host.Emit(ctx, eventlog.ChatStream(project), working(wake, on))
}

// working is the mark: the app's Thinking line before any output, one id per wake.
func working(wake string, on bool) *pb.StreamEvent {
	state := "idle"
	if on {
		state = "running"
	}
	return &pb.StreamEvent{Id: "coordinator:" + wake, Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: state}}}
}

// wakeDone records the host session, or fails over to the next host on a limit or repeated error.
func (s *Coordinator) wakeDone(ctx context.Context, t *wakeTurn, d *pb.WakeDone) error {
	w, err := s.wakeRow(ctx, d.Wake)
	if errors.Is(err, errStore) {
		return err
	}
	if !s.ended(d.Wake, t) || err != nil {
		return errNoWake
	}
	s.Messages.SettleTags(ctx, w.ProjectID, w.ID)
	s.coordWorking(ctx, w.ProjectID, w.ID, false)
	cs, _ := s.q.GetCoordinatorState(ctx, w.ProjectID)
	if d.Outcome != "ok" {
		s.logger.Warn("coordinator wake ended without a reply", "wake", w.ID, "project", w.ProjectID, "outcome", d.Outcome, "err", d.Error)
	}
	e := &ending{outcome: d.Outcome, took: time.Since(t.start), reads: t.reads.Load(), resets: d.Usage.GetResetsMs()}
	v := judge(&w, &cs, s.host.Settings(ctx).CoordinatorHosts, e, time.Now())
	if d.Outcome == "ok" {
		v.host = &store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: cs.HostIndex, HostSession: d.HostSession, SwitchedUntil: cs.SwitchedUntil}
	}
	if v.host != nil {
		_ = s.q.UpsertCoordinatorState(ctx, *v.host)
	}
	if v.state == "queued" {
		_ = s.q.RequeueWake(ctx, w.ID)
	} else {
		_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: v.state})
	}
	for _, ev := range v.shown {
		s.host.Emit(ctx, eventlog.ChatStream(w.ProjectID), ev)
	}
	s.KickWakes()
	return nil
}

// ending is how a turn on a wake ended.
type ending struct {
	// outcome is ok, timed_out, limit, error or no_login (WakeDone.outcome).
	outcome string
	took    time.Duration
	reads   int32
	// resets is when a limit is over, in Unix milliseconds, if the host said so.
	resets int64
	// last: another try with the same host is of no use.
	last bool
}

// verdict is what becomes of a wake after a turn.
type verdict struct {
	// state is done, failed, or queued for one more turn.
	state string
	// host is the project's from then on, if it is another one.
	host *store.UpsertCoordinatorStateParams
	// shown is what the chat gets of it.
	shown []*pb.StreamEvent
}

// judge: a turn that failed is tried once more, and after that, as at a limit and without a sign-in, the wake goes to the
// next host in the order, until there is none.
func judge(w *store.Wake, cs *store.CoordinatorState, hosts []*pb.CoordinatorHost, e *ending, now time.Time) verdict {
	line := func(text string) []*pb.StreamEvent {
		return []*pb.StreamEvent{{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: text}}}}
	}
	switch e.outcome {
	case "ok":
		return verdict{state: "done", shown: []*pb.StreamEvent{{Id: "turn:" + w.ID, Turn: w.ID, Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{
			Reason: "completed", DurationMs: e.took.Milliseconds(), Reads: e.reads,
		}}}}}
	case "timed_out":
		v := verdict{state: "failed"}
		if w.Kind == "chat.message" {
			v.shown = line("The coordinator ran out of time on this one. Ask again, or ask it to start a thread")
		}
		return v
	case "limit", "error", "no_login":
	default:
		return verdict{state: "failed"}
	}
	if e.outcome == "error" && !e.last && w.Attempts < 2 {
		return verdict{state: "queued"}
	}
	next := int(cs.HostIndex) + 1
	if next >= len(hosts) {
		return verdict{state: "failed", shown: line(noHostLeft(e.outcome))}
	}
	until := now.Add(time.Hour)
	if e.resets > 0 {
		until = time.UnixMilli(e.resets)
	}
	hc := &pb.HostChanged{Harness: hosts[next].Harness, Model: hosts[next].Model, UntilMs: until.UnixMilli(), Reason: e.outcome}
	if e.outcome == "no_login" {
		hc.SkippedModel = hosts[cs.HostIndex].Model
	}
	return verdict{
		state: "queued",
		host:  &store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: int32(next), SwitchedUntil: pgval.Tsz(until)},
		shown: []*pb.StreamEvent{{Body: &pb.StreamEvent_HostChanged{HostChanged: hc}}},
	}
}

// noHostLeft is the chat's line when the last host in the order could not take a wake either.
func noHostLeft(outcome string) string {
	if outcome == "no_login" {
		return "The coordinator can't answer right now: no worker is signed in for its model"
	}
	if outcome == "error" {
		return "The coordinator can't answer right now: its turn failed on every host. Ask again in a moment"
	}
	return "The coordinator can't answer right now: every host is at its limit"
}
