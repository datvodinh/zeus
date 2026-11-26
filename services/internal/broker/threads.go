package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/broker/placement"
	"example.com/app/services/internal/broker/store"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// startThreadArgs is what the coordinator's start_thread asks for.
type startThreadArgs struct {
	Project string
	Parent  string
	Title   string
	Goal    string
	Needs   *pb.Needs
	Harness string
	Model   string
	Label   string
	// Set when a schedule started it. Hidden threads (scripts) post no card and wake no coordinator.
	ScheduleRun string
	Hidden      bool
}

// startThread creates a thread, posts its card and places it.
func (s *Server) startThread(ctx context.Context, a startThreadArgs) (*pb.Thread, error) {
	if strings.TrimSpace(a.Title) == "" || strings.TrimSpace(a.Goal) == "" {
		return nil, bad("a thread needs a title and a goal")
	}
	if a.Needs == nil {
		a.Needs = &pb.Needs{}
	}
	if a.Needs.Kind == "" {
		a.Needs.Kind = "code"
	}
	if pr, err := s.q.GetProject(ctx, a.Project); err == nil {
		if a.Needs.Env == "" {
			a.Needs.Env = pr.Env
		}
		if a.Needs.Repo == "" && len(pr.Repos) == 1 {
			a.Needs.Repo = pr.Repos[0]
		}
	}
	if a.Needs.Env == "" {
		a.Needs.Env = "dev"
	}
	// No model given: the agent's model once placement picks the agent (see place).
	model := a.Model
	if model == "" && a.Harness != "" {
		model = s.modelFor(ctx, a.Harness)
	}
	needs, _ := jsonOut.Marshal(a.Needs)
	t, err := s.q.CreateThread(ctx, store.CreateThreadParams{
		ID: ids.New("th"), ProjectID: a.Project, ParentID: ptext(a.Parent), Title: a.Title, Goal: a.Goal, State: "working",
		Needs: needs, Harness: a.Harness, Provider: "", Model: model, ScheduleLabel: a.Label,
	})
	if err != nil {
		return nil, err
	}
	tp := threadPB(t)
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadStarted{ThreadStarted: &pb.ThreadStarted{Thread: tp}}})
	if a.Parent != "" {
		s.emit(ctx, eventlog.ThreadStream(a.Parent), &pb.StreamEvent{Id: "sub:" + t.ID, Body: &pb.StreamEvent_SubthreadStarted{SubthreadStarted: &pb.SubthreadStarted{Thread: tp}}})
	}
	if !a.Hidden {
		s.emit(ctx, eventlog.ChatStream(a.Project), &pb.StreamEvent{Id: "card:" + t.ID, Body: &pb.StreamEvent_ThreadStarted{ThreadStarted: &pb.ThreadStarted{Thread: tp}}})
	}
	if a.ScheduleRun != "" {
		_ = s.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: a.ScheduleRun, State: "running", ThreadID: ptext(t.ID)})
	}
	s.place(ctx, t, nil, "")
	t, _ = s.q.GetThread(ctx, t.ID)
	return threadPB(t), nil
}

// place finds a computer for a thread and assigns a run, or pauses the thread with the reason and the fix.
func (s *Server) place(ctx context.Context, t store.Thread, avoid []string, resumePrompt string) {
	needs := needsFromJSON(t.Needs)
	cands, err := s.candidates(ctx)
	if err != nil {
		s.logger.Error("candidates", "err", err)
		return
	}
	prefer := needs.Prefer
	// Resuming on the same machine keeps the harness session.
	if prev, err := s.q.LastRunForThread(ctx, t.ID); err == nil && prev.MachineID.Valid {
		if pm, err := s.q.GetMachine(ctx, prev.MachineID.String); err == nil {
			prefer = append([]string{pm.Name}, prefer...)
		}
	}
	req := placement.Request{
		Needs: placement.Needs{Kind: needs.Kind, OS: needs.Os, Apps: needs.Apps, Env: needs.Env, Repo: needs.Repo, Secrets: needs.Secrets, Prefer: prefer,
			Runtime: needs.Runtime, Script: t.Harness == "script"},
		Harness: t.Harness, Available: s.harnessesWithRoom(ctx), Avoid: avoid,
	}
	// The computer-use agent only drives computers; code work never lands on it.
	if needs.Kind != "computer" {
		req.Available = slices.DeleteFunc(req.Available, func(h string) bool { return h == "computer-use" })
	}
	// Only a schedule's script thread runs on the script runner; agents' work never falls back to it.
	if t.Harness == "script" {
		req.Available = append(req.Available, "script")
	}
	// A project limited to some machines places only there.
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil && len(pr.Machines) > 0 {
		cands = slices.DeleteFunc(cands, func(m placement.Machine) bool { return !slices.Contains(pr.Machines, m.Name) })
	}
	d := placement.Place(req, cands)
	if d.Paused {
		s.setThreadState(ctx, t.ID, "paused", d.Reason, d.Fix)
		return
	}
	harness := d.Harness
	if t.Harness == "" {
		// The harness, provider and model are fixed by the first placement.
		if t.Model == "" {
			t.Model = s.modelFor(ctx, harness)
		}
		provider := providerOf(harness, t.Model)
		if _, err := s.pool.Exec(ctx, `UPDATE threads SET harness = $2, provider = $3, model = $4 WHERE id = $1`, t.ID, harness, provider, t.Model); err != nil {
			s.logger.Error("fix harness", "err", err)
		}
		t.Harness, t.Provider = harness, provider
		s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: threadPB(t)}}})
	}
	run, err := s.q.CreateRun(ctx, store.CreateRunParams{ID: ids.New("r"), ThreadID: t.ID, MachineID: ptext(d.Machine), State: "queued", Harness: harness, Model: t.Model})
	if err != nil {
		s.logger.Error("create run", "err", err)
		return
	}
	m, _ := s.q.GetMachine(ctx, d.Machine)
	s.machineChanged(ctx, d.Machine)
	s.setTurn(ctx, t.ID, "working", true)
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "run:" + run.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: runPB(run, m.Name), Reason: d.Reason}}})
	s.assign(ctx, run, t, resumePrompt)
}

// assign pushes a queued run to its machine.
func (s *Server) assign(ctx context.Context, run store.Run, t store.Thread, resumePrompt string) {
	d := s.daemonFor(text(run.MachineID))
	if d == nil {
		return
	}
	pr, _ := s.q.GetProject(ctx, t.ProjectID)
	prompt := resumePrompt
	if prompt == "" {
		prompt = t.Goal
	}
	resume := ""
	if prev, err := s.previousRun(ctx, t.ID, run.ID); err == nil && text(prev.MachineID) == text(run.MachineID) {
		resume = prev.NativeSession
	}
	if _, err := s.setRunState(ctx, run.ID, "starting"); err != nil {
		return
	}
	ra := &pb.RunAssigned{
		Run: runPB(run, d.name), Thread: threadPB(t), Prompt: prompt, ResumeSession: resume,
		ProjectInstructions: pr.Instructions, Checkpoint: s.checkpointFor(ctx, t, run),
	}
	if run.Harness == "script" {
		sc := s.scheduleOfThread(ctx, t.ID)
		ra.Prompt, ra.ResumeSession, ra.TimeoutS = t.Goal, "", sc.TimeoutS
		if m, err := s.q.GetMachine(ctx, text(run.MachineID)); err == nil {
			f := factsOf(m)
			ra.Sandbox = sc.Runtime == "sandbox" || (sc.Runtime == "" && f.Sandbox)
			if !ra.Sandbox && !f.HostScripts {
				ra.Sandbox = true
			}
		}
	}
	ev := &pb.Event{Kind: &pb.Event_RunAssigned{RunAssigned: ra}}
	if err := d.conn.Push(ctx, ev); err != nil {
		_, _ = s.setRunState(ctx, run.ID, "queued")
	}
}

func (s *Server) previousRun(ctx context.Context, thread, except string) (store.Run, error) {
	rs, err := s.q.ListRuns(ctx, thread)
	if err != nil {
		return store.Run{}, err
	}
	for i := len(rs) - 1; i >= 0; i-- {
		if rs[i].ID != except {
			r := rs[i]
			return store.Run{ID: r.ID, MachineID: r.MachineID, NativeSession: r.NativeSession, Summary: r.Summary}, nil
		}
	}
	return store.Run{}, pgx.ErrNoRows
}

func (s *Server) candidates(ctx context.Context) ([]placement.Machine, error) {
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	agents := s.agents(ctx)
	vault := map[string][]store.ListCredentialsForEnvRow{}
	var out []placement.Machine
	for _, m := range rows {
		f := factsOf(m)
		// Secrets in Credentials count as on every computer their scope allows.
		if _, ok := vault[m.Env]; !ok {
			vault[m.Env], _ = s.q.ListCredentialsForEnv(ctx, m.Env)
		}
		for _, c := range vault[m.Env] {
			if len(c.Machines) == 0 || slices.Contains(c.Machines, m.Name) {
				f.Secrets = append(f.Secrets, c.Name)
			}
		}
		s.mu.Lock()
		_, online := s.daemons[m.ID]
		s.mu.Unlock()
		busy, _ := s.q.CountBusyRunsOnMachine(ctx, ptext(m.ID))
		capacity := f.Capacity
		if capacity == 0 {
			capacity = 4
		}
		out = append(out, placement.Machine{
			ID: m.ID, Name: m.Name, Role: m.Role, Env: m.Env, OS: m.Os, Apps: f.Apps, Harnesses: usableHarnesses(m, f.Harnesses, agents), Repos: f.Repos,
			Secrets: f.Secrets, Online: online, Approved: m.Status == "approved", Running: int(busy), Capacity: capacity,
			Sandbox: f.Sandbox, HostScripts: f.HostScripts,
		})
	}
	return out, nil
}

// harnessesWithRoom lists harnesses whose login can take another run (parallel cap, limits, fallback key).
func (s *Server) harnessesWithRoom(ctx context.Context) []string {
	st := s.settings(ctx)
	agents := s.agents(ctx)
	var out []string
	for _, h := range knownHarnesses {
		n, _ := s.q.CountActiveRunsByHarness(ctx, h)
		limit := st.MaxParallelPerSubscription
		if a := agentFor(agents, h); a != nil && a.MaxParallel > 0 {
			limit = a.MaxParallel
		}
		if int32(n) >= limit {
			continue
		}
		// The daemon's own computer-use agent runs only on an Anthropic API key under today's cap.
		if h == "computer-use" && (!s.lease.HasAPIKey(ctx, "anthropic") || s.spendCapped(ctx, h)) {
			continue
		}
		// Gemini CLI runs on a Gemini API key; it has no sign-in of its own here.
		if h == "gemini-cli" && !s.lease.HasAPIKey(ctx, "google") {
			continue
		}
		if u, err := s.q.GetUsage(ctx, h+":subscription"); err == nil && u.Status == "limited" && u.ResetsAt.Valid && u.ResetsAt.Time.After(time.Now()) {
			if !s.lease.HasAPIKey(ctx, providerOf(h, "")) {
				continue
			}
		}
		out = append(out, h)
	}
	return out
}

func (s *Server) setThreadState(ctx context.Context, id, state, reason, fix string) store.Thread {
	if state == "paused" || state == "done" || state == "failed" {
		_, _ = s.q.SetThreadInTurn(ctx, store.SetThreadInTurnParams{ID: id, InTurn: false})
	}
	t, err := s.q.SetThreadState(ctx, store.SetThreadStateParams{ID: id, State: state, Reason: reason, Fix: fix})
	if err != nil {
		return t
	}
	s.emitThreadState(ctx, t)
	return t
}

func (s *Server) emitThreadState(ctx context.Context, t store.Thread) {
	tp := threadPB(t)
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: tp}}})
	if t.Harness != "script" {
		s.emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Id: "card:" + t.ID, Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: tp}}})
	}
}

// setTurn moves a thread into a turn (working, live dot) or between turns (working or review_ready, no dot).
func (s *Server) setTurn(ctx context.Context, id, state string, inTurn bool) store.Thread {
	prev, err := s.q.GetThread(ctx, id)
	if err != nil {
		return prev
	}
	if prev.InTurn == inTurn && prev.State == state && prev.Reason == "" && prev.Fix == "" {
		return prev
	}
	if prev.InTurn != inTurn {
		_, _ = s.q.SetThreadInTurn(ctx, store.SetThreadInTurnParams{ID: id, InTurn: inTurn})
	}
	return s.setThreadState(ctx, id, state, "", "")
}

// idleState is what a thread between turns shows: review_ready when it left outputs, else working.
func (s *Server) idleState(ctx context.Context, id string) string {
	if evs, err := s.log.Last(ctx, eventlog.ThreadStream(id), []string{"output.added"}, 1); err == nil && len(evs) > 0 {
		return "review_ready"
	}
	return "working"
}

// resolveThread: the thread is done, by you or the coordinator. Its process closes; a message to it is kept and shown,
// and only you or the coordinator reopen it.
func (s *Server) resolveThread(ctx context.Context, id string) (store.Thread, error) {
	t, err := s.q.GetThread(ctx, id)
	if err != nil {
		return t, wire.Errf("not_found", "no such thread")
	}
	if t.State == "done" {
		return t, nil
	}
	t = s.setThreadState(ctx, t.ID, "done", "", "")
	s.closeRun(ctx, t, "resolved")
	s.sessionFinished(ctx, t, s.lastSummary(ctx, t.ID), false)
	go s.replacePaused(context.WithoutCancel(ctx))
	return t, nil
}

// reopenThread: a resolved thread goes back between turns; the next message starts a run from its checkpoint.
func (s *Server) reopenThread(ctx context.Context, id string) (store.Thread, error) {
	t, err := s.q.GetThread(ctx, id)
	if err != nil {
		return t, wire.Errf("not_found", "no such thread")
	}
	if t.State != "done" && t.State != "failed" {
		return t, bad("the thread is not resolved")
	}
	return s.setTurn(ctx, t.ID, s.idleState(ctx, t.ID), false), nil
}

// closeRun ends the thread's live process, if any.
func (s *Server) closeRun(ctx context.Context, t store.Thread, why string) {
	r, err := s.q.ActiveRunForThread(ctx, t.ID)
	if err != nil {
		return
	}
	if d := s.daemonFor(text(r.MachineID)); d != nil {
		_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: r.ID, Reason: why}}})
	}
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: s.lastAgentText(ctx, t.ID, r.ID)})
	if r2, err := s.setRunState(ctx, r.ID, "finished"); err == nil {
		s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "run:" + r2.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: runPB(r2, s.machineName(ctx, text(r2.MachineID)))}}})
	}
}

func (s *Server) lastSummary(ctx context.Context, thread string) string {
	if lr, err := s.q.LastRunForThread(ctx, thread); err == nil {
		return lr.Summary
	}
	return ""
}

func (s *Server) runAccepted(ctx context.Context, d *daemonSess, a *pb.RunAccept) error {
	r, err := s.ownRun(ctx, d, a.Run)
	if err != nil {
		return err
	}
	if r.State == "finished" || r.State == "failed" {
		return wire.Errf("conflict", "run already ended")
	}
	if a.NativeSession != "" {
		_ = s.q.SetRunNative(ctx, store.SetRunNativeParams{ID: r.ID, NativeSession: a.NativeSession})
	}
	if a.RestoreError != "" {
		s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "restore:" + r.ID, Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
			Text: "The work from the last computer could not be restored, so this run started from the base branch with the checklist and summary"}}})
		s.audit(ctx, d.id, "checkpoint.restore_failed", map[string]string{"run": r.ID, "error": a.RestoreError})
	}
	r, err = s.setRunState(ctx, r.ID, "running")
	if err != nil {
		return err
	}
	s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "run:" + r.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: runPB(r, d.name)}}})
	return nil
}

// runEvents stores a batch once (deduped by dseq) and updates the thread from it.
func (s *Server) runEvents(ctx context.Context, d *daemonSess, b *pb.RunEvents) (uint64, error) {
	r, err := s.ownRun(ctx, d, b.Run)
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
	// The first computer step announces the run's live screen (the app shows it and can watch frames).
	for _, ev := range evs {
		if ev.GetCuStep() == nil {
			continue
		}
		s.mu.Lock()
		first := !s.screens[r.ID]
		s.screens[r.ID] = true
		s.mu.Unlock()
		if first {
			s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: r.ID + ":screen", Body: &pb.StreamEvent_Screen{Screen: &pb.ScreenInfo{Run: r.ID, Live: true, Driving: "agent"}}})
		}
		break
	}
	for _, ev := range evs {
		ev.Stream, ev.Seq = "", 0
		if ev.Id == "" {
			ev.Id = ids.New("ev")
		}
		// Ids are per run so a moved thread never merges two runs' items.
		ev.Id = r.ID + ":" + ev.Id
	}
	if _, err := s.log.AppendMany(ctx, eventlog.ThreadStream(r.ThreadID), evs); err != nil {
		return uint64(r.LastDseq), err
	}
	if _, err := s.q.AdvanceRunDseq(ctx, store.AdvanceRunDseqParams{ID: r.ID, LastDseq: int64(upto)}); err != nil {
		return uint64(r.LastDseq), err
	}
	s.afterRunEvents(ctx, r, evs)
	return upto, nil
}

// afterRunEvents keeps the card's latest line and state in step with the run.
func (s *Server) afterRunEvents(ctx context.Context, r store.Run, evs []*pb.StreamEvent) {
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return
	}
	latest := ""
	var ends []string // one reason per turn that ended in this batch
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
		case *pb.StreamEvent_TurnEnd:
			ends = append(ends, b.TurnEnd.Reason)
			if l, _ := s.runLogin.Load(r.ID); l == "api_key" && b.TurnEnd.CostUsd > 0 {
				_, _ = s.q.AddSpend(ctx, store.AddSpendParams{Login: r.Harness + ":api_key", Provider: providerOf(r.Harness, t.Model), Usd: b.TurnEnd.CostUsd})
			}
		case *pb.StreamEvent_SessionState:
			if b.SessionState.State == "blocked" && t.State == "working" {
				t = s.setThreadState(ctx, t.ID, "needs_you", "", "")
			} else if b.SessionState.State == "running" && t.State == "needs_you" {
				t = s.setThreadState(ctx, t.ID, "working", "", "")
			}
		}
	}
	if latest != "" && latest != t.Latest {
		_ = s.q.SetThreadLatest(ctx, store.SetThreadLatestParams{ID: t.ID, Latest: latest})
		t.Latest = latest
		if t.Harness != "script" {
			s.emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Id: "card:" + t.ID, Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: threadPB(t)}}})
		}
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
		s.turnDone(ctx, r, t, reason)
	}
}

// limited: the subscription ran out mid-turn. With an API key the thread goes on at once on the key; without one it
// pauses until the reset and then resumes in the same session.
func (s *Server) limited(ctx context.Context, r store.Run, t store.Thread) {
	if d := s.daemonFor(text(r.MachineID)); d != nil {
		_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: r.ID, Reason: "limit"}}})
	}
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: s.lastAgentText(ctx, t.ID, r.ID)})
	_, _ = s.setRunState(ctx, r.ID, "finished")
	u, err := s.q.GetUsage(ctx, r.Harness+":subscription")
	reset := time.Now().Add(time.Hour)
	if err == nil && u.ResetsAt.Valid {
		reset = u.ResetsAt.Time
	}
	if s.lease.HasAPIKey(ctx, providerOf(r.Harness, "")) && !s.spendCapped(ctx, r.Harness) {
		s.place(ctx, t, nil, "Continue where you stopped. The goal: "+t.Goal)
		return
	}
	s.setThreadState(ctx, t.ID, "paused", "Waiting for the limit reset at "+reset.Format("15:04"), "Add an API key in Settings to keep going now")
	time.AfterFunc(time.Until(reset)+time.Second, func() { s.replacePaused(context.Background()) })
}

func (s *Server) spendCapped(ctx context.Context, harness string) bool {
	u, err := s.q.GetUsage(ctx, harness+":api_key")
	return err == nil && u.SpendTodayUsd >= s.settings(ctx).DailySpendCapUsd
}

// turnDone: the agent finished its turn. The thread is done until someone writes to it again.
// turnDone: the agent finished its turn. The thread is idle (between turns) until someone writes to it; it is done
// only when resolved.
func (s *Server) turnDone(ctx context.Context, r store.Run, t store.Thread, reason string) {
	// A turn cut short by pause, resolve or a move belongs to a run we already ended; the thread keeps its state.
	if cur, err := s.q.GetRun(ctx, r.ID); err == nil && (cur.State == "finished" || cur.State == "failed") && reason != "exit" {
		return
	}
	if cur, err := s.q.GetThread(ctx, t.ID); err == nil && (cur.State == "paused" || cur.State == "done") {
		return
	}
	proposals := takeProposals(r.ID)
	summary := s.lastAgentText(ctx, t.ID, r.ID)
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: summary})
	state, kind := "", "thread.idle"
	switch {
	case reason == "error":
		state, kind = "failed", "thread.failed"
		t = s.setThreadState(ctx, t.ID, state, "", "")
	case t.Harness == "script":
		// A script has no conversation to come back to: its run is the whole thread.
		state, kind = "done", "thread.done"
		t = s.setThreadState(ctx, t.ID, state, "", "")
	default:
		nt, err := s.q.EndTurn(ctx, store.EndTurnParams{ID: t.ID, State: s.idleState(ctx, t.ID)})
		if err != nil {
			return
		}
		t = nt
		s.emitThreadState(ctx, t)
	}
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "finished:" + r.ID, Kind: kind, Body: &pb.StreamEvent_ThreadFinished{ThreadFinished: &pb.ThreadFinished{Thread: threadPB(t), Summary: summary}}})
	s.sessionFinished(ctx, t, summary, true)
	if t.ParentID.Valid {
		s.emit(ctx, eventlog.ThreadStream(t.ParentID.String), &pb.StreamEvent{Id: "sub:" + t.ID, Body: &pb.StreamEvent_SubthreadStarted{SubthreadStarted: &pb.SubthreadStarted{Thread: threadPB(t)}}})
	}
	s.threadEndedForSchedule(ctx, t, state == "failed", false)
	if t.Harness != "script" {
		env := envelope(kind, t.ID, "thread", "relay", t.Title, summary)
		if len(proposals) > 0 {
			// The ids to review, space separated, so any harness can read them without parsing JSON arrays.
			env = strings.TrimSuffix(env, "}") + `,"proposals":"` + strings.Join(proposals, " ") + `"}`
		}
		s.wake(ctx, t.ProjectID, kind, env)
	}
	// A subscription slot or machine slot just freed up.
	go s.replacePaused(context.WithoutCancel(ctx))
}

func (s *Server) lastAgentText(ctx context.Context, thread, run string) string {
	evs, err := s.log.Last(ctx, eventlog.ThreadStream(thread), []string{"agent_message"}, 400)
	if err != nil {
		return ""
	}
	// Rebuild the last message of this run from its deltas.
	var lastID string
	texts := map[string]string{}
	for _, ev := range evs {
		if !strings.HasPrefix(ev.Id, run+":") {
			continue
		}
		m := ev.GetAgentMessage()
		if m == nil {
			continue
		}
		if m.Append {
			texts[ev.Id] += m.Text
		} else {
			texts[ev.Id] = m.Text
		}
		lastID = ev.Id
	}
	return strings.TrimSpace(texts[lastID])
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

func (s *Server) runFinished(ctx context.Context, d *daemonSess, f *pb.RunFinish) error {
	r, err := s.ownRun(ctx, d, f.Run)
	if err != nil {
		return err
	}
	if r.State == "finished" || r.State == "failed" {
		return nil
	}
	state := f.State
	if state != "failed" {
		state = "finished"
	}
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: f.Summary, Native: f.NativeSession})
	r, err = s.setRunState(ctx, r.ID, state)
	if err != nil {
		return err
	}
	s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "run:" + r.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: runPB(r, d.name)}}})
	for _, o := range f.Outputs {
		if o.Id == "" {
			o.Id = ids.New("out")
		}
		s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return nil
	}
	if state == "failed" && t.State == "working" {
		t = s.setThreadState(ctx, t.ID, "failed", f.Error, "")
		s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "finished:" + r.ID, Kind: "thread.failed", Body: &pb.StreamEvent_ThreadFinished{ThreadFinished: &pb.ThreadFinished{Thread: threadPB(t), Summary: f.Error}}})
		s.threadEndedForSchedule(ctx, t, true, true)
		if t.Harness != "script" {
			s.wake(ctx, t.ProjectID, "thread.failed", envelope("thread.failed", t.ID, "thread", "relay", t.Title, f.Error))
		}
	}
	s.mu.Lock()
	again := s.release[r.ID]
	delete(s.release, r.ID)
	s.mu.Unlock()
	if again && t.State == "working" {
		prompt := "Continue where you stopped. The goal: " + t.Goal
		if f.Summary != "" {
			prompt += "\n\nWhere you were: " + f.Summary
		}
		s.placeMu.Lock()
		s.place(context.WithoutCancel(ctx), t, nil, prompt)
		s.placeMu.Unlock()
		return nil
	}
	if state != "failed" && t.InTurn && (t.State == "working" || t.State == "needs_you") {
		s.turns.Delete(r.ID)
		s.turnDone(ctx, r, t, "exit")
		return nil
	}
	go s.replacePaused(context.WithoutCancel(ctx))
	return nil
}

// messageThread is your message (or the coordinator's) to a thread: into the running process, or a new run.
func (s *Server) messageThread(ctx context.Context, threadID, msg, trust, name string, steer bool) (string, error) {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return "", bad("empty message")
	}
	t, err := s.q.GetThread(ctx, threadID)
	if err != nil {
		return "", wire.Errf("not_found", "no such thread")
	}
	ev := s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{Text: msg, AuthorName: name}}})
	s.deliver(ctx, t.ID, msg, trust, steer)
	return ev.Id, nil
}

// deliver hands a message to a thread: into its running process (steer stops the current turn first), or a new run.
func (s *Server) deliver(ctx context.Context, threadID, msg, trust string, steer bool) {
	t, err := s.q.GetThread(ctx, threadID)
	if err != nil {
		return
	}
	if run, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
		if d := s.daemonFor(text(run.MachineID)); d != nil && (run.State == "running" || run.State == "starting") {
			s.setTurn(ctx, t.ID, "working", true)
			ts := s.turnOf(run.ID)
			ts.mu.Lock()
			if ts.inTurn {
				ts.queued++
			}
			ts.inTurn = true
			ts.mu.Unlock()
			_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunInput{RunInput: &pb.RunInput{Run: run.ID, Text: msg, Trust: trust, Steer: steer}}})
			return
		}
	}
	// No live process: a new run resumes the thread (same machine preferred through the resume session).
	prompt := msg
	if prev, err := s.q.LastRunForThread(ctx, t.ID); err == nil && prev.Summary != "" {
		prompt = "Earlier in this thread: " + prev.Summary
		if cl := s.checklistText(ctx, t.ID); cl != "" {
			prompt += "\n\nYour checklist so far:\n" + cl
		}
		prompt += "\n\nNew message: " + msg
	}
	s.place(ctx, t, nil, prompt)
}

func (s *Server) setThreadModel(ctx context.Context, threadID, model, by string) error {
	t, err := s.q.GetThread(ctx, threadID)
	if err != nil {
		return wire.Errf("not_found", "no such thread")
	}
	model = strings.TrimSpace(model)
	if model == "" {
		return bad("empty model")
	}
	if t.Provider != "" && !sameProvider(t.Harness, t.Provider, model) {
		return wire.Errf("forbidden", "a thread keeps its provider (%s); pick one of its models", t.Provider)
	}
	if _, err := s.q.SetThreadModel(ctx, store.SetThreadModelParams{ID: t.ID, Model: model}); err != nil {
		return err
	}
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Body: &pb.StreamEvent_ModelChanged{ModelChanged: &pb.ModelChanged{Model: model, By: by}}})
	if run, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
		_ = s.q.SetRunModel(ctx, store.SetRunModelParams{ID: run.ID, Model: model})
		if d := s.daemonFor(text(run.MachineID)); d != nil {
			_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunSetModel{RunSetModel: &pb.RunSetModel{Run: run.ID, Model: model}}})
		}
	}
	return nil
}

// reconcileRuns: the daemon's running list against ours. Runs we moved away get cancelled.
func (s *Server) reconcileRuns(ctx context.Context, d *daemonSess, running []string) {
	for _, id := range running {
		r, err := s.q.GetRun(ctx, id)
		if err != nil || text(r.MachineID) != d.id || r.State == "finished" || r.State == "failed" {
			_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: id, Reason: "moved"}}})
		}
	}
}

// resumeRunsOn re-sends queued or starting runs to a machine that just connected.
func (s *Server) resumeRunsOn(ctx context.Context, d *daemonSess) {
	runs, err := s.q.ActiveRunsOnMachine(ctx, ptext(d.id))
	if err != nil {
		return
	}
	for _, r := range runs {
		if r.State == "queued" || r.State == "starting" {
			t, err := s.q.GetThread(ctx, r.ThreadID)
			if err == nil {
				s.assign(ctx, r, t, "")
			}
		}
	}
}

// pausedByYou marks a thread you paused; it stays paused until you resume it.
const pausedByYou = "Paused by you"

// threadAct pauses a thread (its run stops after keeping a summary), resumes or retries it from where it stopped,
// stops the running turn (the session stays), or resolves and reopens it.
func (s *Server) threadAct(ctx context.Context, id, action string) error {
	t, err := s.q.GetThread(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such thread")
	}
	switch action {
	case "pause":
		if t.State == "done" || t.State == "failed" {
			return bad("the thread already ended")
		}
		// Paused first, so the turn the cancel cuts short cannot put it back between turns.
		s.setThreadState(ctx, t.ID, "paused", pausedByYou, "")
		s.closeRun(ctx, t, "paused")
		return nil
	case "resume":
		return s.restart(ctx, t.ID, "paused")
	case "retry":
		return s.restart(ctx, t.ID, "failed")
	case "stop":
		run, err := s.q.ActiveRunForThread(ctx, t.ID)
		if err != nil {
			return bad("the thread is not running")
		}
		ts := s.turnOf(run.ID)
		ts.mu.Lock()
		in := ts.inTurn
		ts.mu.Unlock()
		d := s.daemonFor(text(run.MachineID))
		if !in || d == nil {
			return bad("no turn is running")
		}
		return d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunInput{RunInput: &pb.RunInput{Run: run.ID, Steer: true}}})
	case "resolve":
		_, err := s.resolveThread(ctx, t.ID)
		return err
	case "reopen":
		_, err := s.reopenThread(ctx, t.ID)
		return err
	}
	return bad("action is pause, resume, retry, stop, resolve or reopen")
}

// restart places a paused or failed thread again, continuing from the last run's summary.
func (s *Server) restart(ctx context.Context, id, from string) error {
	// Placement is serialized, so a restart and a re-place on a new computer or key never both start a run.
	s.placeMu.Lock()
	defer s.placeMu.Unlock()
	t, err := s.q.GetThread(ctx, id)
	if err != nil {
		return err
	}
	if t.State != from {
		return bad("the thread is not %s", from)
	}
	if _, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
		return nil
	}
	prompt := t.Goal
	if prev, err := s.q.LastRunForThread(ctx, t.ID); err == nil {
		prompt = "Continue where you stopped. The goal: " + t.Goal
		if prev.Summary != "" {
			prompt += "\n\nWhere you were: " + prev.Summary
		}
	}
	s.setThreadState(ctx, t.ID, "working", "", "")
	t, _ = s.q.GetThread(ctx, t.ID)
	s.place(ctx, t, nil, prompt)
	return nil
}

// replacePaused tries to place every paused thread again.
func (s *Server) replacePaused(ctx context.Context) {
	s.placeMu.Lock()
	defer s.placeMu.Unlock()
	ts, err := s.q.ListThreadsByState(ctx, []string{"paused"})
	if err != nil {
		return
	}
	for _, t := range ts {
		if t.Reason == pausedByYou {
			continue
		}
		if _, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
			continue
		}
		prompt := ""
		if prev, err := s.q.LastRunForThread(ctx, t.ID); err == nil {
			prompt = "Continue where you stopped. The goal: " + t.Goal
			if prev.Summary != "" {
				prompt += "\n\nWhere you were: " + prev.Summary
			}
		}
		s.place(ctx, t, nil, prompt)
	}
}

// moveRunsOff re-places every active run of a machine from its last checkpoint.
func (s *Server) moveRunsOff(ctx context.Context, machine, reason string) {
	runs, err := s.q.ActiveRunsOnMachine(ctx, ptext(machine))
	if err != nil {
		return
	}
	for _, r := range runs {
		s.moveRun(ctx, r, reason)
	}
}

func (s *Server) moveRun(ctx context.Context, r store.Run, reason string) {
	from, _ := s.setRunState(ctx, r.ID, "handing_off")
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return
	}
	summary := s.lastAgentText(ctx, t.ID, r.ID)
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: summary})
	if !t.InTurn {
		// Between turns there is nothing to carry on with now: the run closes, and the next message starts the thread
		// on another computer from its last checkpoint.
		if r2, err := s.setRunState(ctx, r.ID, "finished"); err == nil {
			s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "run:" + r2.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: runPB(r2, s.machineName(ctx, text(r2.MachineID)))}}})
		}
		return
	}
	_, _ = s.setRunState(ctx, r.ID, "failed")
	prompt := t.Goal + "\n\nYou are continuing on another computer."
	if summary != "" {
		prompt += " Where the last one stopped: " + summary
	}
	if cl := s.checklistText(ctx, t.ID); cl != "" {
		prompt += "\n\nYour checklist so far:\n" + cl
	}
	fromM, _ := s.q.GetMachine(ctx, text(r.MachineID))
	s.place(ctx, t, []string{text(r.MachineID)}, prompt)
	to, err := s.q.ActiveRunForThread(ctx, t.ID)
	if err != nil {
		return
	}
	toM, _ := s.q.GetMachine(ctx, text(to.MachineID))
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "move:" + r.ID, Body: &pb.StreamEvent_RunMoved{RunMoved: &pb.RunMoved{From: runPB(from, fromM.Name), To: runPB(to, toM.Name), Reason: reason}}})
	s.emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: fmt.Sprintf("%s moved to another computer, nothing lost", t.Title)}}})
}

// runLease hands a run its model login (subscription first, API key as fallback) and its task token.
func (s *Server) runLease(ctx context.Context, d *daemonSess, req *pb.LeaseGet) (*pb.Lease, error) {
	r, err := s.ownRun(ctx, d, req.Run)
	if err != nil {
		return nil, err
	}
	if slices.Equal(req.Kinds, []string{"api_key"}) {
		return s.helperKey(ctx, d, r)
	}
	if slices.Equal(req.Kinds, []string{"fallback_key"}) {
		return s.fallbackKey(ctx, d, r)
	}
	useKey := false
	if u, err := s.q.GetUsage(ctx, r.Harness+":subscription"); err == nil && u.Status == "limited" && u.ResetsAt.Valid && u.ResetsAt.Time.After(time.Now()) {
		useKey = true
	}
	if useKey {
		st := s.settings(ctx)
		if u, err := s.q.GetUsage(ctx, r.Harness+":api_key"); err == nil && u.SpendTodayUsd >= st.DailySpendCapUsd {
			return nil, wire.Errf("unavailable", "the daily API spend cap is reached; waiting for the limit reset")
		}
	}
	g, err := s.lease.ModelLogin(ctx, r.Harness, r.Model, useKey)
	if err != nil && !errors.Is(err, lease.ErrNoLogin) {
		return nil, err
	}
	s.runLogin.Store(r.ID, g.Login)
	s.recordLease(ctx, g.Kind, g.Name, g.CredEnv, r, g.Expires)
	if g.Env == nil {
		g.Env = map[string]string{}
	}
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil {
		s.leaseSecrets(ctx, d, r, t, g.Env)
	}
	s.audit(ctx, d.id, "lease.get", map[string]string{"run": r.ID, "login": g.Login})
	l := &pb.Lease{Env: g.Env, ExpiresMs: g.Expires.UnixMilli(), Login: g.Login}
	// Claude Code on the key reads it through apiKeyHelper, never from its environment.
	if g.Login == "api_key" && r.Harness == "claude-code" {
		delete(l.Env, "ANTHROPIC_API_KEY")
		l.KeyHelper = true
	}
	return l, nil
}

// fallbackKey moves a live run onto its provider's API key when its machine cannot use the subscription sign-in.
func (s *Server) fallbackKey(ctx context.Context, d *daemonSess, r store.Run) (*pb.Lease, error) {
	if r.State == "finished" || r.State == "failed" {
		return nil, wire.Errf("forbidden", "this run is over")
	}
	g, err := s.lease.ModelLogin(ctx, r.Harness, r.Model, true)
	if err != nil || g.Login != "api_key" {
		return nil, wire.Errf("not_found", "no API key for this agent")
	}
	s.runLogin.Store(r.ID, g.Login)
	s.recordLease(ctx, g.Kind, g.Name, g.CredEnv, r, g.Expires)
	s.audit(ctx, d.id, "lease.fallback_key", map[string]string{"run": r.ID, "key": g.Name})
	return &pb.Lease{Env: g.Env, ExpiresMs: g.Expires.UnixMilli(), Login: g.Login}, nil
}

// helperKey answers the key helper of a run that is on the API key, while the run is live and under the spend cap.
func (s *Server) helperKey(ctx context.Context, d *daemonSess, r store.Run) (*pb.Lease, error) {
	if v, _ := s.runLogin.Load(r.ID); v != "api_key" || r.State == "finished" || r.State == "failed" {
		return nil, wire.Errf("forbidden", "this run is not on an API key")
	}
	if s.spendCapped(ctx, r.Harness) {
		return nil, wire.Errf("unavailable", "the daily API spend cap is reached; waiting for the limit reset")
	}
	g, err := s.lease.ModelLogin(ctx, r.Harness, r.Model, true)
	if err != nil || g.Login != "api_key" {
		return nil, wire.Errf("not_found", "no API key for this agent")
	}
	s.audit(ctx, d.id, "lease.api_key", map[string]string{"run": r.ID, "key": g.Name})
	return &pb.Lease{Env: map[string]string{"ANTHROPIC_API_KEY": g.Env["ANTHROPIC_API_KEY"]}, ExpiresMs: g.Expires.UnixMilli(), Login: g.Login}, nil
}

// usageReport updates one meter and, on a limit, notes it in the thread.
func (s *Server) usageReport(ctx context.Context, u *pb.UsageReport) {
	if u.Usage == nil {
		return
	}
	login := u.Usage.Login
	if login == "" {
		return
	}
	var resets = tsz(time.UnixMilli(u.Usage.ResetsMs))
	if u.Usage.ResetsMs == 0 {
		resets.Valid = false
	}
	prev, _ := s.q.GetUsage(ctx, login)
	m, err := s.q.UpsertUsage(ctx, store.UpsertUsageParams{Login: login, Provider: u.Usage.Provider, Utilization: u.Usage.Utilization, WindowName: u.Usage.Window, ResetsAt: resets, Status: u.Usage.Status})
	if err != nil {
		return
	}
	st := s.settings(ctx)
	n, _ := s.q.CountActiveRunsByHarness(ctx, harnessOfLogin(login))
	kind := "usage.updated"
	if m.Status == "limited" {
		kind = "usage.limit"
	}
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "usage:" + login, Kind: kind, Body: &pb.StreamEvent_Usage{Usage: &pb.UsageUpdated{Usage: usagePB(m, int32(n), st.MaxParallelPerSubscription, st.DailySpendCapUsd)}}})
	if m.Status == "limited" && prev.Status != "limited" && u.Run != "" {
		if r, err := s.q.GetRun(ctx, u.Run); err == nil {
			until := ""
			if m.ResetsAt.Valid {
				until = m.ResetsAt.Time.Format("15:04")
			}
			line := "Waiting for the limit reset at " + until
			if s.lease.HasAPIKey(ctx, providerOf(r.Harness, "")) {
				line = "Using the API key until " + until
			}
			s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: line}}})
		}
	}
}

// agentTool runs a session's agent MCP tool call (P1: message_coordinator, post_progress, report_output).
func (s *Server) agentTool(ctx context.Context, d *daemonSess, c *pb.AgentToolCall) (string, error) {
	r, err := s.ownRun(ctx, d, c.Run)
	if err != nil {
		return "", err
	}
	if c.Tool == "open_pull_request" {
		return s.openPullRequest(ctx, d, c)
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return "", err
	}
	if c.Tool == "capability_call" {
		var args map[string]any
		_ = json.Unmarshal([]byte(c.ArgsJson), &args)
		return s.capabilityCall(ctx, d, r, t, args)
	}
	return s.runAgentTool(ctx, r, t, c.Tool, c.ArgsJson)
}

// screen relay

func (a *appSess) watch(ctx context.Context, w *pb.ScreenWatch) (*pb.Response, error) {
	s := a.s
	if _, err := s.q.GetRun(ctx, w.Run); err != nil {
		return nil, wire.Errf("not_found", "no such run")
	}
	s.mu.Lock()
	ws := s.watchers[w.Run]
	if ws == nil {
		ws = map[*appSess]bool{}
		s.watchers[w.Run] = ws
	}
	if w.On {
		ws[a] = w.Frames || !s.liveKit()
	} else {
		delete(ws, a)
	}
	s.mu.Unlock()
	s.updateScreenWatch(ctx, w.Run)
	if !w.On || w.Frames || !s.liveKit() {
		return nil, nil
	}
	tok, err := s.roomToken(w.Run, "viewer-"+a.id, false)
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_ScreenLive{ScreenLive: &pb.ScreenLive{Url: s.cfg.LiveKitURL, Token: tok, Room: roomOf(w.Run)}}}, nil
}

func (s *Server) updateScreenWatch(ctx context.Context, run string) {
	r, err := s.q.GetRun(ctx, run)
	if err != nil {
		return
	}
	s.mu.Lock()
	on, frames := false, false
	for _, f := range s.watchers[run] {
		on, frames = true, frames || f
	}
	s.mu.Unlock()
	d := s.daemonFor(text(r.MachineID))
	if d == nil {
		return
	}
	w := &pb.ScreenWatch{Run: run, On: on, Frames: frames}
	if on && s.liveKit() {
		if tok, err := s.roomToken(run, "computer-"+text(r.MachineID), true); err == nil {
			w.LivekitUrl, w.LivekitToken = s.cfg.LiveKitURL, tok
		}
	}
	_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenWatch{ScreenWatch: w}})
}

func (s *Server) relayFrame(ctx context.Context, f *pb.ScreenFrame) {
	if f.Cover {
		s.keepCover(ctx, f)
		return
	}
	s.mu.Lock()
	var to []*appSess
	for a := range s.watchers[f.Run] {
		to = append(to, a)
	}
	s.mu.Unlock()
	for _, a := range to {
		_ = a.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenFrame{ScreenFrame: f}})
	}
}

func (s *Server) screenControl(ctx context.Context, run string, takeOver bool) error {
	r, err := s.q.GetRun(ctx, run)
	if err != nil {
		return wire.Errf("not_found", "no such run")
	}
	d := s.daemonFor(text(r.MachineID))
	if d == nil {
		return wire.Errf("unavailable", "the computer is offline")
	}
	s.mu.Lock()
	s.driving[run] = takeOver
	s.mu.Unlock()
	driving := "agent"
	if takeOver {
		driving = "you"
	}
	s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: r.ID + ":screen", Body: &pb.StreamEvent_Screen{Screen: &pb.ScreenInfo{Run: run, Live: true, Driving: driving}}})
	return d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run, Action: map[bool]string{true: "take_over", false: "hand_back"}[takeOver]}}})
}

func (s *Server) screenInput(ctx context.Context, in *pb.ScreenInput) error {
	s.mu.Lock()
	driving := s.driving[in.Run]
	s.mu.Unlock()
	if !driving {
		return wire.Errf("conflict", "take over first")
	}
	r, err := s.q.GetRun(ctx, in.Run)
	if err != nil {
		return wire.Errf("not_found", "no such run")
	}
	d := s.daemonFor(text(r.MachineID))
	if d == nil {
		return wire.Errf("unavailable", "the computer is offline")
	}
	return d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenInput{ScreenInput: in}})
}

func (s *Server) machineName(ctx context.Context, id string) string {
	if m, err := s.q.GetMachine(ctx, id); err == nil {
		return m.Name
	}
	return ""
}

// setRunState moves a run and tells the fleet when its machine starts or stops working.
func (s *Server) setRunState(ctx context.Context, id, state string) (store.Run, error) {
	r, err := s.q.SetRunState(ctx, store.SetRunStateParams{ID: id, State: state})
	if err == nil && r.MachineID.Valid {
		s.machineChanged(ctx, r.MachineID.String)
	}
	return r, err
}

func (s *Server) machineChanged(ctx context.Context, id string) {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return
	}
	v := s.machineView(ctx, m)
	s.mu.Lock()
	same := s.lastActivity[id] == v.Activity
	s.lastActivity[id] = v.Activity
	s.mu.Unlock()
	if same {
		return
	}
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: v}}})
}

// modelFor is the model a new thread on this harness uses: its agent's, else the default for new threads.
func (s *Server) modelFor(ctx context.Context, harness string) string {
	if a := agentFor(s.agents(ctx), harness); a != nil && a.Model != "" {
		return a.Model
	}
	return s.settings(ctx).DefaultWorkerModel
}
