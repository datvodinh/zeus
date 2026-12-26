package threads

import (
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/text"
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
	if r.State == "running" {
		return nil // said again, as the first answer was lost
	}
	if a.RestoreError != "" {
		s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "restore:" + r.ID, Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
			Text: "The work from the last machine could not be restored, so this run started from the base branch",
		}}})
		s.host.Audit(ctx, d.ID, "checkpoint.restore_failed", map[string]string{"run": r.ID, "error": a.RestoreError})
	}
	r, err = s.SetRunState(ctx, r.ID, "running")
	if err != nil {
		return err
	}
	s.emitRun(ctx, r, d.Name())
	s.sendMail(ctx, r)
	return nil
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

// follow keeps the card's latest line, the plan and the state in step with a run. What its agent says comes in pieces: the
// card has it when the turn is over (cameTo). ended says that a turn did in these events.
func (s *Hub) follow(ctx context.Context, r store.Run, evs []*pb.StreamEvent) (t store.Thread, ended bool, err error) {
	if t, err = s.q.GetThread(ctx, r.ThreadID); err != nil {
		return t, false, err
	}
	latest := ""
	for _, ev := range evs {
		switch b := ev.Body.(type) {
		case *pb.StreamEvent_ToolCall:
			if b.ToolCall.Tool != nil && b.ToolCall.Tool.Title != "" {
				latest = b.ToolCall.Tool.Title
			}
		case *pb.StreamEvent_Plan:
			for _, st := range b.Plan.Steps {
				if st.State == "now" {
					latest = st.Text
				}
			}
			t = s.KeepPlan(ctx, t, b.Plan.Steps)
		case *pb.StreamEvent_TurnEnd:
			ended = true
			if b.TurnEnd.CostUsd > 0 && s.runOn(ctx, r) == "api_key" {
				_, _ = s.q.AddSpend(ctx, store.AddSpendParams{Login: r.Harness + ":api_key", Provider: ProviderOf(r.Harness, t.Model), Usd: b.TurnEnd.CostUsd})
			}
		case *pb.StreamEvent_SessionState:
			if b.SessionState.State == "running" && t.State == "needs_you" {
				t, _ = s.Move(ctx, t.ID, "working", "", "")
			}
		}
	}
	if isOver(r) && !t.InTurn {
		latest = firstLine(s.LastAgentText(ctx, t.ID, r.ID)) // its computer was away when the thread was put to rest
	}
	if latest != "" && latest != t.Latest {
		_ = s.q.SetThreadLatest(ctx, store.SetThreadLatestParams{ID: t.ID, Latest: latest})
		t.Latest = latest
		s.latest(ctx, t, func(t store.Thread) { s.emitCard(ctx, t) })
	}
	return t, ended, nil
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
		if err = cameTo(ctx, q, r, n.summary); err == nil {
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
		s.host.KickWakes()
		// A subscription slot or machine slot just freed up.
		go s.ReplacePaused(context.WithoutCancel(ctx))
	}
}

// cameTo keeps the last words of a run's agent as what the run came to, and has its thread's card say their first line.
func cameTo(ctx context.Context, q *store.Queries, r store.Run, words string) error {
	err := q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: words})
	if line := firstLine(words); err == nil && line != "" {
		err = q.SetThreadLatest(ctx, store.SetThreadLatestParams{ID: r.ThreadID, Latest: line})
	}
	return err
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return text.OneLine(line, 140)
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
	waits, err := s.waits(ctx, r)
	if err != nil {
		return tell, err
	}
	end, failed := runEnd{state: "finished", summary: s.LastAgentText(ctx, r.ThreadID, r.ID)}, f.State == "failed"
	if failed {
		end.state = "failed"
	}
	s.mu.Lock()
	again := s.release[r.ID] && t.State == "working" && !failed
	delete(s.release, r.ID)
	s.mu.Unlock()
	// What the agent has not heard yet starts its next stay. One that failed before it could hear anything is not
	// tried again by itself.
	goesOn := again || !rests(t.State) && (!failed || s.Journals.Began(ctx, t.ID, r.ID)) && waits
	fails := failed && !rests(t.State)
	ends := !failed && !goesOn && t.InTurn && (t.State == "working" || t.State == "needs_you")
	var n news
	if ends {
		n = s.newsOf(ctx, t, r.ID, s.afterTurn(ctx, t, "exit"))
	} else if fails {
		n = news{by: r.ID, state: "failed", reason: f.Error, kind: "thread.failed", summary: f.Error}
		n.env = s.host.Envelope(n.kind, t.ID, "thread", "relay", t.Title, f.Error)
	}
	r, err = s.endRun(ctx, r, end, func(q *store.Queries) (err error) {
		if ends || fails {
			t, err = s.endTurn(ctx, q, t, &n)
		}
		return err
	})
	if err != nil {
		return tell, err
	}
	if fails {
		s.EmitState(ctx, t)
		s.emitFinished(ctx, t, r.ID, n.kind, n.summary)
		tell = s.host.KickWakes
	}
	switch {
	case goesOn:
		s.place(context.WithoutCancel(ctx), t, nil)
	case ends:
		return s.turnEnded(ctx, r, t, &n), nil
	default:
		go s.ReplacePaused(context.WithoutCancel(ctx))
	}
	return tell, nil
}
