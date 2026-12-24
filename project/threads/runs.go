package threads

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func (s *Hub) RunAccepted(ctx context.Context, d *computers.Machine, a *pb.RunAccept) error {
	r, err := s.host.OwnRun(ctx, d, a.Run)
	if err != nil {
		return err
	}
	if r.State == "finished" || r.State == "failed" {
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
	s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "run:" + r.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: RunPB(r, d.Name())}}})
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
	if err != nil {
		return
	}
	done, reason := false, ""
	for _, why := range ends {
		if why == "limited" {
			s.limited(ctx, r, t)
			return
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
	if done {
		s.turnDone(ctx, r, t, r.ID, reason)
	}
}

// limited: the sign-in or key the run was on ran out mid-turn. The thread pauses until the reset and then resumes
// in the same session; nothing else is tried in its place.
func (s *Hub) limited(ctx context.Context, r store.Run, t store.Thread) {
	if d := s.online.Get(pgval.Text(r.MachineID)); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: r.ID, Reason: "limit"}}})
	}
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: s.LastAgentText(ctx, t.ID, r.ID)})
	_, _ = s.SetRunState(ctx, r.ID, "finished")
	u, err := s.q.GetUsage(ctx, r.Harness+":"+s.runOn(ctx, r))
	reset := time.Now().Add(time.Hour)
	if err == nil && u.ResetsAt.Valid {
		reset = u.ResetsAt.Time
	}
	s.Move(ctx, t.ID, "paused", "Waiting for the limit reset at "+reset.Format("15:04"), "It goes on by itself when the limit resets")
	time.AfterFunc(time.Until(reset)+time.Second, func() { s.ReplacePaused(context.Background()) })
}

// runOn is what a run is on, subscription or api_key: what its computer said with its usage, else what that
// computer's daemon found for the harness (a key in its environment is api_key).
func (s *Hub) runOn(ctx context.Context, r store.Run) string {
	if v, ok := s.runLogin.Load(r.ID); ok && v == "api_key" {
		return "api_key"
	} else if ok {
		return "subscription"
	}
	if m, err := s.q.GetMachine(ctx, pgval.Text(r.MachineID)); err == nil {
		if computers.SignIn(computers.FactsOf(m).SignIns, r.Harness).GetKind() == "api_key" {
			return "api_key"
		}
	}
	return "subscription"
}

// turnDone: the agent finished its turn, in the run by. The thread is idle (between turns) until someone writes to it;
// it is done only when resolved.
func (s *Hub) turnDone(ctx context.Context, r store.Run, t store.Thread, by, reason string) {
	// A turn cut short by pause, resolve or a move belongs to a run we already ended; the thread keeps its state.
	if cur, err := s.q.GetRun(ctx, r.ID); err == nil && (cur.State == "finished" || cur.State == "failed") && reason != "exit" {
		return
	}
	if cur, err := s.q.GetThread(ctx, t.ID); err == nil && (cur.State == "paused" || cur.State == "done") {
		return
	}
	proposals := s.Memory.TakeProposals(by)
	summary := s.LastAgentText(ctx, t.ID, by)
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: summary})
	go s.Forge.NoticeThread(context.WithoutCancel(ctx), t, s.agentTexts(ctx, t.ID, by), false)
	state, kind := "", "thread.idle"
	var ended bool
	switch {
	case reason == "error":
		state, kind = "failed", "thread.failed"
		t, ended = s.Move(ctx, t.ID, state, "", "")
	case t.Harness == "script":
		// A script has no conversation to come back to: its run is the whole thread.
		state, kind = "done", "thread.done"
		t, ended = s.Move(ctx, t.ID, state, "", "")
	default:
		nt, err := s.q.EndTurn(ctx, store.EndTurnParams{ID: t.ID, State: s.IdleState(ctx, t.ID)})
		if t, ended = nt, err == nil; ended {
			s.EmitState(ctx, t)
		}
	}
	if !ended {
		return
	}
	s.emitFinished(ctx, t, r.ID, kind, summary)
	s.host.SessionFinished(ctx, t, summary, true)
	s.Schedules.ThreadEnded(ctx, t, state == "failed", false)
	if t.Harness != "script" {
		env := s.host.Envelope(kind, t.ID, "thread", "relay", t.Title, summary)
		// The ids to review, space separated, so any harness can read them without parsing JSON arrays.
		if len(proposals) > 0 {
			env = strings.TrimSuffix(env, "}") + `,"proposals":"` + strings.Join(proposals, " ") + `"}`
		}
		if s.Files != nil {
			if fps := s.Files.RunProposals(ctx, t.ProjectID, by); len(fps) > 0 {
				env = strings.TrimSuffix(env, "}") + `,"file_proposals":"` + strings.Join(fps, " ") + `"}`
			}
		}
		s.host.Wake(ctx, t.ProjectID, kind, env)
	}
	// A subscription slot or machine slot just freed up.
	go s.ReplacePaused(context.WithoutCancel(ctx))
}

// LastAgentText is the last message of a run.
func (s *Hub) LastAgentText(ctx context.Context, thread, run string) string {
	texts := s.runTexts(ctx, thread, run)
	if len(texts) == 0 {
		return ""
	}
	return strings.TrimSpace(texts[len(texts)-1])
}

// agentTexts are a run's messages, one after another.
func (s *Hub) agentTexts(ctx context.Context, thread, run string) string {
	return strings.Join(s.runTexts(ctx, thread, run), "\n")
}

// runTexts rebuilds the latest messages of a run from their deltas, oldest first.
func (s *Hub) runTexts(ctx context.Context, thread, run string) []string {
	evs, err := s.log.Last(ctx, eventlog.ThreadStream(thread), []string{"agent_message"}, 400)
	if err != nil {
		return nil
	}
	var order []string
	texts := map[string]string{}
	for _, ev := range evs {
		if !strings.HasPrefix(ev.Id, run+":") {
			continue
		}
		m := ev.GetAgentMessage()
		if m == nil {
			continue
		}
		if _, ok := texts[ev.Id]; ok {
			order = slices.DeleteFunc(order, func(id string) bool { return id == ev.Id })
		}
		order = append(order, ev.Id)
		if m.Append {
			texts[ev.Id] += m.Text
		} else {
			texts[ev.Id] = m.Text
		}
	}
	out := make([]string, 0, len(order))
	for _, id := range order {
		out = append(out, texts[id])
	}
	return out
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
	if r.State == "finished" || r.State == "failed" {
		return nil
	}
	defer s.batches.Delete(r.ID)
	state := f.State
	if state != "failed" {
		state = "finished"
	}
	if r.Core == durable {
		f.Summary = s.LastAgentText(ctx, r.ThreadID, r.ID)
	}
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: f.Summary, Native: f.NativeSession})
	r, err = s.SetRunState(ctx, r.ID, state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // it was ended here meanwhile
	} else if err != nil {
		return err
	}
	s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "run:" + r.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: RunPB(r, d.Name())}}})
	for _, o := range f.Outputs {
		if o.Id == "" {
			o.Id = ids.New("out")
		}
		s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return nil
	}
	goesOn := !rests(t.State) && (state != "failed" || s.Journals.Began(ctx, t.ID, r.ID))
	fails := state == "failed" && (t.State == "working" || r.Core == durable && !rests(t.State))
	if fails {
		t, fails = s.Move(ctx, t.ID, "failed", f.Error, "")
	}
	if fails {
		s.emitFinished(ctx, t, r.ID, "thread.failed", f.Error)
		s.Schedules.ThreadEnded(ctx, t, true, true)
		if t.Harness != "script" {
			s.host.Wake(ctx, t.ProjectID, "thread.failed", s.host.Envelope("thread.failed", t.ID, "thread", "relay", t.Title, f.Error))
		}
	}
	// Messages that were waiting for this run start the next one.
	if held := s.takeHeld(ctx, r.ID); len(held) > 0 && t.State != "paused" && t.State != "done" {
		for _, in := range held {
			s.Deliver(context.WithoutCancel(ctx), t.ID, in.text, in.trust, in.steer)
		}
		return nil
	}
	s.mu.Lock()
	again := s.release[r.ID] && t.State == "working"
	delete(s.release, r.ID)
	s.mu.Unlock()
	// What the agent has not heard yet starts its next stay. One that failed before it could hear anything is not
	// tried again by itself.
	if again || goesOn && s.waits(ctx, r) {
		s.placeMu.Lock()
		s.Place(context.WithoutCancel(ctx), t, nil, s.goOn(ctx, t))
		s.placeMu.Unlock()
		return nil
	}
	if state != "failed" && t.InTurn && (t.State == "working" || t.State == "needs_you") {
		s.turns.Delete(r.ID)
		s.turnDone(ctx, r, t, r.ID, "exit")
		return nil
	}
	go s.ReplacePaused(context.WithoutCancel(ctx))
	return nil
}
