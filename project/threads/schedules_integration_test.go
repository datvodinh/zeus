//go:build integration

package threads_test

import (
	"slices"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

// again has a schedule's next time come, and gives the thread of the run that it has then.
func (w *world) again(schedule string) (state string, thread string) {
	w.t.Helper()
	if _, err := w.pool.Exec(w.ctx, `UPDATE schedules SET next_run_at = now() - interval '1 second' WHERE id = $1`, schedule); err != nil {
		w.t.Fatal(err)
	}
	w.side.Schedules.Tick(w.ctx)
	runs, err := w.side.Schedules.Runs(w.ctx, schedule)
	if err != nil || len(runs) == 0 {
		w.t.Fatalf("its runs are %v, %v", runs, err)
	}
	return runs[0].State, runs[0].Thread
}

func (w *world) outcome(thread string) (state, log string) {
	w.t.Helper()
	if err := w.pool.QueryRow(w.ctx, `SELECT state, log FROM schedule_runs WHERE thread_id = $1`, thread).Scan(&state, &log); err != nil {
		w.t.Fatal(err)
	}
	return state, log
}

// Bug: a scheduled thread that somebody resolved while it worked, or waited, left its run open for good, and its schedule
// skipped every later time.
func TestAScheduleGoesOnAfterItsThreadIsResolved(t *testing.T) {
	for name, stand := range map[string]func(w *world, c *pc, thread string){
		"while it works":              func(_ *world, c *pc, _ string) { c.began() },
		"while it is paused":          func(w *world, c *pc, thread string) { c.began(); w.act(thread, "pause") },
		"before its agent has begun":  func(*world, *pc, string) {},
		"while its machine is away":   func(_ *world, c *pc, _ string) { c.began(); c.away() },
		"while it waits for machines": func(w *world, c *pc, _ string) { c.away(); w.side.MachineLost(w.ctx, "m1", "offline") },
	} {
		w := projectWorld(t)
		c := w.pc("m1")
		id := w.schedule(&pb.Schedule{Name: "Triage", Kind: "agent", Goal: "Triage new issues", Every: "1h"})
		_, first := w.again(id)
		stand(w, c, first)
		if state, _ := w.again(id); state != "skipped" {
			t.Errorf("%s: a second run beside it is %s", name, state)
		}
		w.act(first, "resolve")
		w.side.Schedules.Tick(w.ctx)
		if state, _ := w.outcome(first); state != "succeeded" {
			t.Errorf("%s: resolved, its run is %s", name, state)
		}
		if state, next := w.again(id); state != "running" || next == first {
			t.Errorf("%s: the next time it is %s in %q", name, state, next)
		}
	}
}

// Bug: a run that a newer one replaced went on beside that one when its machine was away just then.
func TestAReplacedRunEndsWhereverItIs(t *testing.T) {
	for name, stand := range map[string]func(c *pc){
		"at work":                   func(c *pc) { c.began() },
		"on a machine that is away": func(c *pc) { c.began(); c.away() },
	} {
		w := projectWorld(t)
		c := w.pc("m1")
		id := w.schedule(&pb.Schedule{Name: "Triage", Kind: "agent", Goal: "Triage new issues", Every: "1h", Overlap: "replace"})
		_, first := w.again(id)
		run := w.activeRun(first).ID
		stand(c)
		if state, second := w.again(id); state != "running" || second == "" || second == first {
			t.Errorf("%s: the newer run is %s in %q", name, state, second)
		}
		if state, log := w.outcome(first); state != "failed" || log != "replaced by a newer run" {
			t.Errorf("%s: the older run is %s: %q", name, state, log)
		}
		c.back()
		w.side.Hub.ReconcileRuns(w.ctx, c.d, []string{run})
		if !slices.ContainsFunc(c.l.events(), func(ev *pb.Event) bool { return ev.GetRunCancel().GetRun() == run }) {
			t.Errorf("%s: its machine is not told to end it", name)
		}
		w.side.Hub.PlaceStrays(w.ctx)
		if th := w.thread(first); th.State != "working" || th.InTurn || len(w.runs(first)) != 1 {
			t.Errorf("%s: after %d runs the older thread is %s, in a turn: %v", name, len(w.runs(first)), th.State, th.InTurn)
		}
	}
}
