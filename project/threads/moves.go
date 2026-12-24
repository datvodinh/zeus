package threads

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/journals"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Restart places a paused or failed thread again, continuing from the last run's summary.
func (s *Hub) Restart(ctx context.Context, id, from string) error {
	free := s.alone(id)
	defer free()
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
		if err := s.tell(ctx, run, t, journals.GoOn); err != nil {
			return err
		}
		s.SetTurn(ctx, t.ID, "working", true)
		return nil
	}
	if mailed, err := s.mailed(ctx, t); err != nil {
		return err
	} else if mailed {
		if err := s.tell(ctx, run, t, journals.GoOn); err != nil {
			return err
		}
	}
	t = s.SetTurn(ctx, t.ID, "working", true)
	s.place(ctx, t, nil, s.goOn(ctx, t))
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
		if waitsForRoom(t) {
			s.replace(ctx, t.ID, waitsForRoom)
		}
	}
}

func waitsForRoom(t store.Thread) bool {
	return t.State == "paused" && t.Reason != PausedByYou || t.State == "needs_you" && strings.HasPrefix(t.Reason, WaitsForMachine)
}

// PlaceStrays places the threads that nobody works on although they have something to do. The project's side was stopped
// in the middle of what would have given them a run.
func (s *Hub) PlaceStrays(ctx context.Context) {
	ts, err := s.q.StrayThreads(ctx, "")
	if err != nil {
		return
	}
	for _, t := range ts {
		s.replace(ctx, t.ID, func(t store.Thread) bool {
			still, err := s.q.StrayThreads(ctx, t.ID)
			return err == nil && len(still) == 1
		})
	}
}

// replace places a thread that has no run, if it still is what somebody took it for.
func (s *Hub) replace(ctx context.Context, thread string, is func(store.Thread) bool) {
	free := s.alone(thread)
	defer free()
	if t, err := s.q.GetThread(ctx, thread); err == nil && is(t) {
		s.place(ctx, t, nil, s.goOn(ctx, t))
	}
}

// MoveRunsOff ends every active run of a machine, and places its thread on another one from its last checkpoint if it has
// something to do. Those threads it returns.
func (s *Hub) MoveRunsOff(ctx context.Context, machine, reason string) (went []store.Thread) {
	runs, err := s.q.ActiveRunsOnMachine(ctx, pgval.PText(machine))
	if err != nil {
		return nil
	}
	for _, r := range runs {
		if t := s.MoveRun(ctx, r, reason); t != nil {
			went = append(went, *t)
		}
	}
	return went
}

// MoveRun ends a run and places its thread on another computer, if it has something to do. That thread it returns.
func (s *Hub) MoveRun(ctx context.Context, r store.Run, reason string) *store.Thread {
	free := s.alone(r.ThreadID)
	defer free()
	return s.move(ctx, r.ID, reason)
}

func (s *Hub) move(ctx context.Context, run, reason string) *store.Thread {
	r, err := s.q.GetRun(ctx, run)
	if err != nil || isOver(r) {
		return nil
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return nil
	}
	from := r
	from.State = "handing_off" // so the apps show it, and no record says it: the one who moves it may be stopped
	summary := s.LastAgentText(ctx, t.ID, r.ID)
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: summary})
	held := s.takeHeld(ctx, r.ID)
	goesOn, state := !rests(t.State) && (t.InTurn || len(held) > 0 || s.waits(ctx, r)), "finished"
	if goesOn {
		state = "failed"
	}
	r2, err := s.SetRunState(ctx, r.ID, state)
	if err != nil {
		return nil
	}
	if r.Core == durable {
		// A computer that is there brings the rest of its agent's work, and the next run waits for that (give).
		s.StopRun(ctx, pgval.Text(r.MachineID), r.ID, "moved")
	}
	if !goesOn {
		// Between turns there is nothing to carry on with now: the run closes, and the next message starts the thread
		// on another computer from its last checkpoint.
		s.emitRun(ctx, r2, s.MachineName(ctx, pgval.Text(r2.MachineID)))
		return nil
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
	s.place(ctx, t, []string{pgval.Text(r.MachineID)}, prompt)
	to, err := s.q.ActiveRunForThread(ctx, t.ID)
	if err != nil {
		return &t
	}
	toM, _ := s.q.GetMachine(ctx, pgval.Text(to.MachineID))
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "move:" + r.ID, Body: &pb.StreamEvent_RunMoved{RunMoved: &pb.RunMoved{From: RunPB(from, fromM.Name), To: RunPB(to, toM.Name), Reason: reason}}})
	s.host.Emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: t.Title + " moved to another computer, nothing lost"}}})
	return &t
}

// bringsFor is how long a thread's next run waits at most for the computer that had its agent.
const bringsFor = time.Minute

// give lets a run have its thread's agent, with all that waits for it. No journal comes back while the computer that had
// the agent still brings what that did last: the run waits until it has (letGo), or until the heartbeats of one of the
// two say that it brings nothing any more (ReconcileRuns).
func (s *Hub) give(ctx context.Context, t store.Thread, run store.Run) (store.Run, *journals.Journal, error) {
	past, err := s.talk(ctx, t, run.ID)
	if err != nil {
		return run, nil, err
	}
	waits := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		j, err := journals.Open(ctx, q, t.ProjectID, t.ID)
		if err != nil || j.Run == run.ID {
			return err
		}
		had, err := q.GetRun(ctx, j.Run)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if waits = s.brings(had, run); waits {
			return nil
		}
		words := run.Prompt
		if run, err = q.GiveRun(ctx, run.ID); err != nil {
			return err
		}
		if run.Harness == "script" {
			// Each run is its command once more, whatever was there before.
			err = journals.Say(ctx, q, t.ProjectID, t.ID, &pb.AgentItem{Id: "run:" + run.ID, Text: t.Goal})
		} else {
			err = begin(ctx, q, t, j, had, append(past, &pb.AgentItem{Id: "goal", Text: words}))
		}
		if err != nil {
			return err
		}
		return journals.Give(ctx, q, t.ID, run.ID)
	})
	if err != nil || waits {
		return run, nil, err
	}
	s.Journals.Changed(t.ID)
	j, err := s.Journals.Read(ctx, t.ID)
	return run, j, err
}

// brings says whether a computer may still bring what the agent of a run did last. The next one on the same computer has
// it there already.
func (s *Hub) brings(had, next store.Run) bool {
	return had.Core == durable && had.MachineID != next.MachineID && s.online.Is(pgval.Text(had.MachineID)) &&
		time.Since(next.CreatedAt.Time) < bringsFor
}

// letGo: a run adds nothing more to its agent's journal, and its work is here. The next one begins with it. The caller
// has the thread alone.
func (s *Hub) letGo(ctx context.Context, r store.Run) error {
	if r.Core != durable {
		return nil
	}
	if err := s.Journals.LetGo(ctx, r.ThreadID, r.ID); err != nil {
		return err
	}
	if next, err := s.q.ActiveRunForThread(ctx, r.ThreadID); err == nil && next.ID != r.ID && next.Core == durable && next.State == "queued" {
		s.assignAgain(ctx, next)
	}
	return nil
}

// again assigns a run once more, if it still is in one of these states.
func (s *Hub) again(ctx context.Context, r store.Run, states ...string) {
	free := s.alone(r.ThreadID)
	defer free()
	if r, err := s.q.GetRun(ctx, r.ID); err == nil && slices.Contains(states, r.State) {
		s.assignAgain(ctx, r)
	}
}

func (s *Hub) assignAgain(ctx context.Context, r store.Run) {
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil {
		s.assign(ctx, r, t)
	}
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
	goOn := t.InTurn || (t.State == "paused" && t.Reason != PausedByYou)
	t, err := s.closeRun(ctx, t, "agent", func(q *store.Queries, _ store.Run) (store.Thread, error) {
		return q.SetThreadAgent(ctx, store.SetThreadAgentParams{ID: t.ID, Harness: harness, Provider: ProviderOf(harness, model), Model: model, GoesOn: goOn})
	})
	if err != nil {
		return err
	}
	stream := eventlog.ThreadStream(t.ID)
	s.host.Emit(ctx, stream, &pb.StreamEvent{Body: &pb.StreamEvent_ModelChanged{ModelChanged: &pb.ModelChanged{Model: model, By: by, Harness: harness}}})
	s.EmitState(ctx, t)
	if goOn {
		s.place(ctx, t, nil, s.goOn(ctx, t))
	}
	return nil
}
