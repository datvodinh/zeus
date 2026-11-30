package threads

import (
	"context"
	"fmt"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/logins"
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
	s.SetState(ctx, t.ID, "working", "", "")
	t, _ = s.q.GetThread(ctx, t.ID)
	s.Place(ctx, t, nil, prompt)
	return nil
}

// ReplacePaused tries to place every paused thread again.
func (s *Hub) ReplacePaused(ctx context.Context) {
	s.placeMu.Lock()
	defer s.placeMu.Unlock()
	ts, err := s.q.ListThreadsByState(ctx, []string{"paused"})
	if err != nil {
		return
	}
	for _, t := range ts {
		if t.Reason == PausedByYou {
			continue
		}
		if t.Reason == logins.PausedSignedOut {
			if b, err := s.Logins.Shared(ctx, t.Harness); err != nil || b.State != "ok" {
				continue
			}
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
		s.Place(ctx, t, nil, prompt)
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
	held := s.takeHeld(r.ID)
	if !t.InTurn && len(held) == 0 {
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
	prompt := t.Goal + "\n\nYou are continuing on another computer."
	if summary != "" {
		prompt += " Where the last one stopped: " + summary
	}
	if cl := s.Checkpoints.ChecklistText(ctx, t.ID); cl != "" {
		prompt += "\n\nYour checklist so far:\n" + cl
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
	s.host.Emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: fmt.Sprintf("%s moved to another computer, nothing lost", t.Title)}}})
}
