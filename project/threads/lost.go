package threads

import (
	"context"
	"slices"

	"example.com/app/shared/common/text"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// findLost looks after the runs of a computer that its heartbeats leave out. One that waited for its agent may have it by
// now (give), and one that got lost on its way is sent again. One that ran is over: its daemon died and came back before
// its runs would have moved, and nothing else ever ends it.
func (s *Hub) findLost(ctx context.Context, d *computers.Machine, running []string) {
	runs, err := s.q.ActiveRunsOnMachine(ctx, pgval.PText(d.ID))
	if err != nil {
		return
	}
	for _, r := range runs {
		switch out := s.unheard.Lost(r.ID, r.State != "queued" && !slices.Contains(running, r.ID)); {
		case r.State == "queued", out && r.State == "starting":
			s.again(ctx, r, r.State)
		case out:
			s.runLost(ctx, d, r)
		}
	}
}

// letGone lets the agents go of the runs that are over and that their computer has no more: it brings nothing more of
// what those did.
func (s *Hub) letGone(ctx context.Context, d *computers.Machine, running []string) {
	over, _ := s.q.OverWithAgent(ctx, store.OverWithAgentParams{Machine: pgval.PText(d.ID), Here: text.NonNil(running)})
	for _, r := range over {
		if !s.unheard.Lost(r.ID, true) {
			continue
		}
		free := s.alone(r.ThreadID)
		err := s.letGo(ctx, r)
		if free(); err != nil {
			s.logger.Error("let an agent go", "run", r.ID, "err", err)
		}
	}
}

// runLost fails a lost run and, when the thread was mid-turn or has messages waiting, gives its agent another one (the
// same computer is preferred, which has its session).
func (s *Hub) runLost(ctx context.Context, d *computers.Machine, r store.Run) {
	free := s.alone(r.ThreadID)
	defer free()
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return
	}
	_ = s.q.SetRunSummary(ctx, store.SetRunSummaryParams{ID: r.ID, Summary: s.LastAgentText(ctx, t.ID, r.ID)})
	_, waits, _ := s.waits(ctx, r)
	carryOn := (t.InTurn || waits) && !rests(t.State)
	state := "finished"
	if carryOn {
		state = "failed"
	}
	r2, err := s.SetRunState(ctx, r.ID, state)
	if err != nil {
		return
	}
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
	s.place(ctx, t, nil)
}
