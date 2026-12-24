package threads

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func (s *Hub) RunAccepted(ctx context.Context, d *computers.Machine, a *pb.RunAccept) error {
	r, err := s.host.OwnRun(ctx, d, a.Run)
	if err != nil {
		return err
	}
	free := s.alone(r.ThreadID)
	defer free()
	if r, err = s.host.OwnRun(ctx, d, a.Run); err != nil {
		return err
	}
	if isOver(r) {
		return wire.Errf("conflict", "run already ended")
	}
	if a.NativeSession != "" {
		_ = s.q.SetRunNative(ctx, store.SetRunNativeParams{ID: r.ID, NativeSession: a.NativeSession})
	}
	if r.Core == durable && r.State == "running" {
		return nil // said again, as the first answer was lost
	}
	if a.RestoreError != "" {
		s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "restore:" + r.ID, Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
			Text: "The work from the last computer could not be restored, so this run started from the base branch with the checklist and summary",
		}}})
		s.host.Audit(ctx, d.ID, "checkpoint.restore_failed", map[string]string{"run": r.ID, "error": a.RestoreError})
	}
	r, err = s.SetRunState(ctx, r.ID, "running")
	if err != nil {
		return err
	}
	s.emitRun(ctx, r, d.Name())
	s.sendHeld(ctx, d, r.ID)
	if r.Core == durable {
		s.sendMail(ctx, r)
	}
	return nil
}

// errStale: another writer stored this batch first.
var errStale = errors.New("batch already stored")

// RunEvents stores a batch once (deduped by dseq) and updates the thread from it. A daemon sends a batch again when
// its socket drops mid-call, while the first copy may still be here, so reading the run's last dseq, storing the
// events and advancing the dseq are one step: one batch of a run at a time, and one transaction.
func (s *Hub) RunEvents(ctx context.Context, d *computers.Machine, b *pb.RunEvents) (uint64, error) {
	if _, err := s.host.OwnRun(ctx, d, b.Run); err != nil {
		return 0, err
	}
	mu, _ := s.batches.LoadOrStore(b.Run, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()
	r, err := s.q.GetRun(ctx, b.Run)
	if err != nil {
		return 0, err
	}
	upto := b.FirstDseq + uint64(len(b.Events)) - 1
	if len(b.Events) == 0 || upto <= uint64(r.LastDseq) {
		return uint64(r.LastDseq), nil
	}
	skip := 0
	if uint64(r.LastDseq) >= b.FirstDseq {
		skip = int(uint64(r.LastDseq) - b.FirstDseq + 1)
	} else if uint64(r.LastDseq)+1 < b.FirstDseq {
		// A gap: ask the daemon to resend from its spool.
		return uint64(r.LastDseq), nil
	}
	evs := b.Events[skip:]
	s.showScreen(ctx, r, evs)
	for _, ev := range evs {
		ev.Stream, ev.Seq = "", 0
		if st := ev.GetStep(); st != nil {
			s.Steps.Number(ctx, r, ev, st)
			continue
		}
		if ev.Id == "" {
			ev.Id = ids.New("ev")
		}
		// Ids are per run so a moved thread never merges two runs' items.
		ev.Id = r.ID + ":" + ev.Id
	}
	_, err = s.log.AppendManyWith(ctx, eventlog.ThreadStream(r.ThreadID), evs, func(q *store.Queries) error {
		n, err := q.AdvanceRunDseq(ctx, store.AdvanceRunDseqParams{ID: r.ID, LastDseq: int64(upto)})
		if err == nil && n == 0 {
			return errStale
		}
		return err
	})
	if errors.Is(err, errStale) {
		// Stored by someone else meanwhile (another broker process): answer with what is stored now.
		if cur, err := s.q.GetRun(ctx, r.ID); err == nil {
			return uint64(cur.LastDseq), nil
		}
	}
	if err != nil {
		return uint64(r.LastDseq), err
	}
	s.afterRunEvents(ctx, r, evs)
	s.host.CaptionScreen(ctx, r, evs)
	return upto, nil
}

// showScreen announces a run's live screen at its first computer step: the app shows it and can watch frames.
func (s *Hub) showScreen(ctx context.Context, r store.Run, evs []*pb.StreamEvent) {
	if !slices.ContainsFunc(evs, func(ev *pb.StreamEvent) bool { return ev.GetCuStep() != nil }) {
		return
	}
	s.mu.Lock()
	first := !s.screens[r.ID]
	s.screens[r.ID] = true
	s.mu.Unlock()
	if first {
		s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: r.ID + ":screen", Body: &pb.StreamEvent_Screen{Screen: &pb.ScreenInfo{Run: r.ID, Live: true, Driving: "agent"}}})
	}
}

// planCounts is the card's "2 of 5": the step in progress (else the steps done) and how many there are, and the
// current step's text (the step in progress, else the next to do, else the last done).
func planCounts(steps []*pb.ChecklistStep) (now, total int32, step string) {
	done := int32(0)
	next, last := "", ""
	for i, st := range steps {
		switch st.State {
		case "now":
			if now == 0 {
				now = int32(i + 1)
				step = st.Text
			}
		case "done":
			done++
			last = st.Text
		default:
			if next == "" {
				next = st.Text
			}
		}
	}
	if now == 0 {
		now = done
	}
	if step == "" {
		step = next
	}
	if step == "" {
		step = last
	}
	return now, int32(len(steps)), step
}

// KeepPlan stores the thread's plan counts and tells the chat when they change.
func (s *Hub) KeepPlan(ctx context.Context, t store.Thread, steps []*pb.ChecklistStep) store.Thread {
	now, total, step := planCounts(steps)
	if now == t.PlanNow && total == t.PlanTotal && step == t.PlanStep {
		return t
	}
	nt, err := s.q.SetThreadPlan(ctx, store.SetThreadPlanParams{ID: t.ID, PlanNow: now, PlanTotal: total, PlanStep: step})
	if err != nil {
		return t
	}
	s.EmitState(ctx, nt)
	return nt
}

// follow keeps the card's latest line, the plan and the state in step with a run. ends has a reason for each turn that
// ended in these events.
func (s *Hub) follow(ctx context.Context, r store.Run, evs []*pb.StreamEvent) (t store.Thread, ends []string, err error) {
	if t, err = s.q.GetThread(ctx, r.ThreadID); err != nil {
		return t, nil, err
	}
	latest := ""
	for _, ev := range evs {
		switch b := ev.Body.(type) {
		case *pb.StreamEvent_ToolCall:
			if b.ToolCall.Tool != nil && b.ToolCall.Tool.Title != "" {
				latest = b.ToolCall.Tool.Title
			}
		case *pb.StreamEvent_AgentMessage:
			if !b.AgentMessage.Append && b.AgentMessage.Text != "" {
				latest = firstLine(b.AgentMessage.Text)
			}
		case *pb.StreamEvent_Plan:
			for _, st := range b.Plan.Steps {
				if st.State == "now" {
					latest = st.Text
				}
			}
			t = s.KeepPlan(ctx, t, b.Plan.Steps)
		case *pb.StreamEvent_TurnEnd:
			ends = append(ends, b.TurnEnd.Reason)
			if b.TurnEnd.CostUsd > 0 && s.runOn(ctx, r) == "api_key" {
				_, _ = s.q.AddSpend(ctx, store.AddSpendParams{Login: r.Harness + ":api_key", Provider: ProviderOf(r.Harness, t.Model), Usd: b.TurnEnd.CostUsd})
			}
		case *pb.StreamEvent_SessionState:
			if b.SessionState.State == "blocked" && t.State == "working" {
				t, _ = s.Move(ctx, t.ID, "needs_you", "", "")
			} else if b.SessionState.State == "running" && t.State == "needs_you" {
				t, _ = s.Move(ctx, t.ID, "working", "", "")
			}
		}
	}
	if latest != "" && latest != t.Latest {
		_ = s.q.SetThreadLatest(ctx, store.SetThreadLatestParams{ID: t.ID, Latest: latest})
		t.Latest = latest
		s.latest(ctx, t, func(t store.Thread) { s.emitCard(ctx, t) })
	}
	return t, ends, nil
}

// afterRunEvents keeps the thread in step with a run that has no journal.
func (s *Hub) afterRunEvents(ctx context.Context, r store.Run, evs []*pb.StreamEvent) {
	t, ends, err := s.follow(ctx, r, evs)
	if err != nil || len(ends) == 0 {
		return
	}
	free := s.alone(t.ID)
	tell := s.turnsOver(ctx, r, t, ends)
	free()
	tell()
}

func (s *Hub) turnsOver(ctx context.Context, r store.Run, t store.Thread, ends []string) (tell func()) {
	done, reason := false, ""
	for _, why := range ends {
		if why == "limited" {
			s.limited(ctx, r, t)
			return func() {}
		}
		ts := s.turnOf(r.ID)
		ts.mu.Lock()
		more := ts.queued > 0
		if more {
			ts.queued--
		} else {
			ts.inTurn = false
		}
		ts.mu.Unlock()
		done, reason = !more, why
	}
	if !done {
		return func() {}
	}
	return s.turnDone(ctx, r, t, r.ID, reason)
}

// turnDone: the agent finished its turn, in the run by. The thread is idle (between turns) until someone writes to it;
// it is done only when resolved. tell has everyone else hear of it, once the thread is free.
func (s *Hub) turnDone(ctx context.Context, r store.Run, t store.Thread, by, reason string) (tell func()) {
	// A turn cut short by pause, resolve or a move belongs to a run we already ended; the thread keeps its state.
	if cur, err := s.q.GetRun(ctx, r.ID); err == nil && isOver(cur) {
		return func() {}
	}
	if cur, err := s.q.GetThread(ctx, t.ID); err == nil && (cur.State == "paused" || cur.State == "done") {
		return func() {}
	}
	n := s.newsOf(ctx, t, by, s.afterTurn(ctx, t, reason))
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) (err error) {
		q := s.q.WithTx(tx)
		if err = q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: n.summary}); err == nil {
			t, err = s.endTurn(ctx, q, t, &n)
		}
		return err
	})
	if err != nil {
		return func() {}
	}
	return s.turnEnded(ctx, r, t, &n)
}

// afterTurn is the state of a thread when a turn of it ended for that reason.
func (s *Hub) afterTurn(ctx context.Context, t store.Thread, reason string) string {
	script := t.Harness == "script" // it has no conversation to come back to: its run is the whole thread
	switch {
	case script && reason == "completed":
		return "done"
	case script, reason == "error":
		return "failed"
	}
	return s.IdleState(ctx, t.ID)
}

// news is what is to be said of a thread after its turn in the run by: its state, and what everyone else hears of it. env
// is what the coordinator reads.
type news struct{ by, state, reason, kind, summary, env string }

// newsOf is the news of a turn that came to its end. The ids of what that left the coordinator to review are space
// separated, so any harness can read them without parsing JSON arrays.
func (s *Hub) newsOf(ctx context.Context, t store.Thread, by, state string) news {
	n := news{by: by, state: state, kind: "thread.idle", summary: s.LastAgentText(ctx, t.ID, by)}
	if rests(state) {
		n.kind = "thread." + state
	}
	n.env = s.host.Envelope(n.kind, t.ID, "thread", "relay", t.Title, n.summary)
	if ids := s.Memory.Proposals(by); len(ids) > 0 {
		n.env = strings.TrimSuffix(n.env, "}") + `,"proposals":"` + strings.Join(ids, " ") + `"}`
	}
	if s.Files != nil {
		if ids := s.Files.RunProposals(ctx, t.ProjectID, by); len(ids) > 0 {
			n.env = strings.TrimSuffix(n.env, "}") + `,"file_proposals":"` + strings.Join(ids, " ") + `"}`
		}
	}
	return n
}

// endTurn has a thread be in the state after its turn, and the coordinator hear of it: both are so, or neither. No row
// comes back for one that was put to rest meanwhile.
func (s *Hub) endTurn(ctx context.Context, q *store.Queries, t store.Thread, n *news) (_ store.Thread, err error) {
	if rests(n.state) {
		t, err = q.MoveThread(ctx, store.MoveThreadParams{ID: t.ID, State: n.state, Reason: n.reason, InTurn: pgtype.Bool{Valid: true}})
	} else {
		t, err = q.EndTurn(ctx, store.EndTurnParams{ID: t.ID, State: n.state})
	}
	if err == nil && t.Harness != "script" {
		err = s.host.QueueWake(ctx, q, t.ProjectID, n.kind, n.env)
	}
	return t, err
}

// turnEnded shows the apps that a thread's turn is over, and tell says it to everyone else.
func (s *Hub) turnEnded(ctx context.Context, r store.Run, t store.Thread, n *news) (tell func()) {
	s.Memory.TakeProposals(n.by)
	go s.Forge.NoticeThread(context.WithoutCancel(ctx), t, s.agentTexts(ctx, t.ID, n.by), false)
	s.EmitState(ctx, t)
	s.emitFinished(ctx, t, r.ID, n.kind, n.summary)
	return func() {
		s.host.SessionFinished(ctx, t, n.summary, true)
		s.Schedules.ThreadEnded(ctx, t, t.State == "failed", false)
		s.host.KickWakes()
		// A subscription slot or machine slot just freed up.
		go s.ReplacePaused(context.WithoutCancel(ctx))
	}
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i > 0 {
		s = s[:i]
	}
	if len(s) > 140 {
		s = s[:137] + "..."
	}
	return s
}

func (s *Hub) RunFinished(ctx context.Context, d *computers.Machine, f *pb.RunFinish) error {
	r, err := s.host.OwnRun(ctx, d, f.Run)
	if err != nil {
		return err
	}
	free := s.alone(r.ThreadID)
	tell, err := s.finished(ctx, d, f)
	free()
	tell()
	return err
}

func (s *Hub) finished(ctx context.Context, d *computers.Machine, f *pb.RunFinish) (tell func(), err error) {
	tell = func() {}
	r, err := s.host.OwnRun(ctx, d, f.Run)
	if err != nil {
		return tell, err
	}
	if err := s.letGo(ctx, r); err != nil || isOver(r) {
		return tell, err
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return tell, err
	}
	for _, o := range f.Outputs {
		if o.Id == "" {
			o.Id = ids.New("out")
		}
		s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
	}
	end := runEnd{state: "finished", summary: f.Summary, native: f.NativeSession}
	if f.State == "failed" {
		end.state = "failed"
	}
	if r.Core == durable {
		end.summary = s.LastAgentText(ctx, r.ThreadID, r.ID)
	}
	failed := end.state == "failed"
	s.mu.Lock()
	again := s.release[r.ID] && t.State == "working" && !failed
	delete(s.release, r.ID)
	s.mu.Unlock()
	// What the agent has not heard yet starts its next stay. One that failed before it could hear anything is not
	// tried again by itself.
	goesOn := again || !rests(t.State) && (!failed || s.Journals.Began(ctx, t.ID, r.ID)) && s.waits(ctx, r)
	fails := failed && (t.State == "working" || r.Core == durable && !rests(t.State))
	ends := !failed && !goesOn && t.InTurn && (t.State == "working" || t.State == "needs_you")
	var n news
	if ends {
		n = s.newsOf(ctx, t, r.ID, s.afterTurn(ctx, t, "exit"))
	} else if fails {
		n = news{by: r.ID, state: "failed", reason: f.Error, kind: "thread.failed", summary: f.Error}
		n.env = s.host.Envelope(n.kind, t.ID, "thread", "relay", t.Title, f.Error)
	}
	var held []input // what waited for this run starts the next one
	r, err = s.endRun(ctx, r, end, func(q *store.Queries) (err error) {
		if held, err = takeHeld(ctx, q, r.ID); err != nil {
			return err
		}
		if ends = ends && len(held) == 0; ends || fails {
			t, err = s.endTurn(ctx, q, t, &n)
		}
		return err
	})
	if err != nil {
		return tell, err
	}
	s.batches.Delete(r.ID)
	s.turns.Delete(r.ID)
	s.emitRun(ctx, r, d.Name())
	if fails {
		s.EmitState(ctx, t)
		s.emitFinished(ctx, t, r.ID, n.kind, n.summary)
		tell = func() {
			s.Schedules.ThreadEnded(ctx, t, true, true)
			s.host.KickWakes()
		}
	}
	switch {
	case len(held) > 0 && t.State != "paused" && t.State != "done":
		for _, in := range held {
			s.deliver(context.WithoutCancel(ctx), t, in)
		}
	case goesOn:
		s.place(context.WithoutCancel(ctx), t, nil, s.goOn(ctx, t))
	case ends:
		return s.turnEnded(ctx, r, t, &n), nil
	default:
		go s.ReplacePaused(context.WithoutCancel(ctx))
	}
	return tell, nil
}
