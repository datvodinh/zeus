package threads

import (
	"context"
	"slices"
	"strings"

	"example.com/app/project/journals"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Restart places a paused or failed thread again, continuing from the last run's summary.
func (s *Hub) Restart(ctx context.Context, id, from string) error {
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
	run, none := s.q.ActiveRunForThread(ctx, t.ID)
	if none == nil && run.Core != durable {
		return nil
	}
	if none == nil {
		// Its agent is still there: it goes on with what it left open.
		s.SetTurn(ctx, t.ID, "working", true)
		return s.tell(ctx, run, t, &pb.AgentItem{Do: journals.GoOn})
	}
	if s.mailed(ctx, t) {
		if err := s.tell(ctx, run, t, &pb.AgentItem{Do: journals.GoOn}); err != nil {
			return err
		}
	}
	s.SetState(ctx, t.ID, "working", "", "")
	t, _ = s.q.GetThread(ctx, t.ID)
	s.Place(ctx, t, nil, s.goOn(ctx, t))
	return nil
}

// goOn is what a thread's next run is given when the last one ended before its work was done: the last one's own
// words when its agent never began on them, else the goal and where it was. Empty when the thread never ran.
func (s *Hub) goOn(ctx context.Context, t store.Thread) string {
	last, err := s.q.LastRunForThread(ctx, t.ID)
	if err != nil || last.Prompt != "" {
		return last.Prompt
	}
	prompt := "Continue where you stopped. The goal: " + t.Goal
	if last.Summary != "" {
		prompt += "\n\nWhere you were: " + last.Summary
	}
	if cl := s.Checkpoints.ChecklistText(ctx, t.ID); cl != "" {
		prompt += "\n\nYour checklist so far:\n" + cl
	}
	return prompt
}

// ReplacePaused tries to place every paused thread again, and every thread that waits for you to allow a machine.
func (s *Hub) ReplacePaused(ctx context.Context) {
	s.placeMu.Lock()
	defer s.placeMu.Unlock()
	ts, err := s.q.ListThreadsByState(ctx, []string{"paused", "needs_you"})
	if err != nil {
		return
	}
	for _, t := range ts {
		if t.Reason == PausedByYou || (t.State == "needs_you" && !strings.HasPrefix(t.Reason, WaitsForMachine)) {
			continue
		}
		if _, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
			continue
		}
		s.Place(ctx, t, nil, s.goOn(ctx, t))
	}
}

// MoveRunsOff re-places every active run of a machine from its last checkpoint.
func (s *Hub) MoveRunsOff(ctx context.Context, machine, reason string) {
	runs, err := s.q.ActiveRunsOnMachine(ctx, pgval.PText(machine))
	if err != nil {
		return
	}
	for _, r := range runs {
		s.MoveRun(ctx, r, reason)
	}
}

func (s *Hub) MoveRun(ctx context.Context, r store.Run, reason string) {
	from, err := s.SetRunState(ctx, r.ID, "handing_off")
	if err != nil {
		// It ended while we were getting here: nothing to move.
		return
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return
	}
	summary := s.LastAgentText(ctx, t.ID, r.ID)
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: summary})
	held := s.takeHeld(ctx, r.ID)
	if !t.InTurn && len(held) == 0 && !s.waits(ctx, r) {
		// Between turns there is nothing to carry on with now: the run closes, and the next message starts the thread
		// on another computer from its last checkpoint.
		if r2, err := s.SetRunState(ctx, r.ID, "finished"); err == nil {
			s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "run:" + r2.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: RunPB(r2, s.MachineName(ctx, pgval.Text(r2.MachineID)))}}})
		}
		return
	}
	if _, err := s.SetRunState(ctx, r.ID, "failed"); err != nil {
		return
	}
	prompt := from.Prompt
	if prompt == "" {
		prompt = t.Goal + "\n\nYou are continuing on another computer."
		if summary != "" {
			prompt += " Where the last one stopped: " + summary
		}
		if cl := s.Checkpoints.ChecklistText(ctx, t.ID); cl != "" {
			prompt += "\n\nYour checklist so far:\n" + cl
		}
	}
	prompt += heldPrompt(held)
	fromM, _ := s.q.GetMachine(ctx, pgval.Text(r.MachineID))
	s.Place(ctx, t, []string{pgval.Text(r.MachineID)}, prompt)
	to, err := s.q.ActiveRunForThread(ctx, t.ID)
	if err != nil {
		return
	}
	toM, _ := s.q.GetMachine(ctx, pgval.Text(to.MachineID))
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "move:" + r.ID, Body: &pb.StreamEvent_RunMoved{RunMoved: &pb.RunMoved{From: RunPB(from, fromM.Name), To: RunPB(to, toM.Name), Reason: reason}}})
	s.host.Emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: t.Title + " moved to another computer, nothing lost"}}})
}

// Pickable are the agents you can put a thread on. The computer-use agent and a schedule's script are placed, never
// picked.
var Pickable = []string{"claude-code", "codex", "opencode", "grok-build", "gemini-cli"}

// CheckPick refuses an agent you cannot pick and a model that agent's CLI does not list. Both may be empty.
func (s *Hub) CheckPick(ctx context.Context, harness, model string) error {
	if harness != "" && !slices.Contains(Pickable, harness) {
		return bad("pick one of the agents")
	}
	if harness != "" && model != "" && !s.Models.Fits(ctx, harness, "", model) {
		return wire.Errf("forbidden", "%s does not list %s", harness, model)
	}
	return nil
}

// setAgent moves a thread to another agent. A CLI's session cannot be opened by another CLI, so the run on the old
// agent ends with its summary kept, and the thread goes on from that summary: at once when a turn was running or
// the thread waited on the old agent's limit, else with your next message (Deliver).
func (s *Hub) setAgent(ctx context.Context, t store.Thread, harness, model, by string) error {
	if t.Harness == "script" || t.Harness == "computer-use" {
		return wire.Errf("forbidden", "this thread keeps its agent (%s)", t.Harness)
	}
	if err := s.CheckPick(ctx, harness, model); err != nil {
		return err
	}
	if t.State == "done" {
		return bad("the thread already ended")
	}
	s.placeMu.Lock()
	_, running := s.q.ActiveRunForThread(ctx, t.ID)
	goOn := (running == nil && t.InTurn) || (t.State == "paused" && t.Reason != PausedByYou)
	if running == nil {
		s.CloseRun(ctx, t, "agent")
	}
	_, err := s.pool.Exec(ctx, `UPDATE threads SET harness = $2, provider = $3, model = $4, in_turn = false, updated_at = now() WHERE id = $1`,
		t.ID, harness, ProviderOf(harness, model), model)
	if err != nil {
		s.placeMu.Unlock()
		return err
	}
	t, _ = s.q.GetThread(ctx, t.ID)
	stream := eventlog.ThreadStream(t.ID)
	s.host.Emit(ctx, stream, &pb.StreamEvent{Body: &pb.StreamEvent_ModelChanged{ModelChanged: &pb.ModelChanged{Model: model, By: by, Harness: harness}}})
	s.host.Emit(ctx, stream, &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: PB(t)}}})
	if goOn {
		if t.State == "paused" {
			s.SetState(ctx, t.ID, "working", "", "")
			t, _ = s.q.GetThread(ctx, t.ID)
		}
		s.Place(ctx, t, nil, s.goOn(ctx, t))
	}
	s.placeMu.Unlock()
	return nil
}
