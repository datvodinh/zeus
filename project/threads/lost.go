package threads

import (
	"context"

	"example.com/app/shared/common/text"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// lostAfter is how many heartbeats in a row must leave a running run out before it counts as lost. One is not
// enough: a heartbeat written just before a run was accepted is answered after it.
const lostAfter = 2

// findLost ends the runs we show as running on d that its daemon no longer has: the daemon died and came back before
// its runs would have moved (a crash, a reboot, a restart by hand). Nothing else ever ends such a run: its computer
// is online, so it does not move, and messages for it go to a daemon that drops them.
func (s *Hub) findLost(ctx context.Context, d *computers.Machine, runs []store.Run, running []string) {
	here := map[string]bool{}
	for _, id := range running {
		here[id] = true
	}
	var lost []store.Run
	s.mu.Lock()
	for _, r := range runs {
		if missed(s.missing, r.ID, r.State == "running" && !here[r.ID]) {
			lost = append(lost, r)
		}
	}
	s.mu.Unlock()
	for _, r := range lost {
		s.runLost(ctx, d, r)
	}
}

// letGone lets the agents go of the runs that are over and that their computer has no more: it brings nothing more of
// what those did.
func (s *Hub) letGone(ctx context.Context, d *computers.Machine, running []string) {
	over, _ := s.q.OverWithAgent(ctx, store.OverWithAgentParams{Machine: pgval.PText(d.ID), Here: text.NonNil(running)})
	for _, r := range over {
		s.mu.Lock()
		gone := missed(s.missing, r.ID, true)
		s.mu.Unlock()
		if !gone {
			continue
		}
		free := s.alone(r.ThreadID)
		err := s.letGo(ctx, r)
		if free(); err != nil {
			s.logger.Error("let an agent go", "run", r.ID, "err", err)
		}
	}
}

// missed counts one heartbeat for a run and reports whether the run is now lost. absent says the run is shown as
// running and the heartbeat did not list it; any other heartbeat starts the count again.
func missed(missing map[string]int, run string, absent bool) bool {
	if !absent {
		delete(missing, run)
		return false
	}
	missing[run]++
	if missing[run] < lostAfter {
		return false
	}
	delete(missing, run)
	return true
}

// runLost fails a lost run and, when the thread was mid-turn or has messages waiting, starts it again from the last
// run's summary and checkpoint (the same computer is preferred, which keeps the harness session).
func (s *Hub) runLost(ctx context.Context, d *computers.Machine, r store.Run) {
	free := s.alone(r.ThreadID)
	defer free()
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return
	}
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: s.LastAgentText(ctx, t.ID, r.ID)})
	held := s.takeHeld(ctx, r.ID)
	carryOn := (t.InTurn || len(held) > 0 || s.waits(ctx, r)) && !rests(t.State)
	state := "finished"
	if carryOn {
		state = "failed"
	}
	r2, err := s.SetRunState(ctx, r.ID, state)
	if err != nil {
		return
	}
	s.turns.Delete(r.ID)
	s.host.Audit(ctx, d.ID, "run.lost", map[string]string{"run": r.ID, "thread": t.ID})
	s.emitRun(ctx, r2, d.Name())
	if !carryOn {
		// Nothing to carry on: the run's slot goes to a thread that was waiting for one.
		go s.ReplacePaused(context.WithoutCancel(ctx))
		return
	}
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "lost:" + r.ID, Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
		Text: d.Name() + " restarted, so this run started again from where it stopped",
	}}})
	s.place(ctx, t, nil, s.goOn(ctx, t)+heldPrompt(held))
}
