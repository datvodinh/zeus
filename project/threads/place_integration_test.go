//go:build integration

package threads_test

import (
	"errors"
	"testing"

	"example.com/app/project/side"
	"example.com/app/project/threads"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestStartInAProjectThatDoesNotExistIsRefusedByTheStore(t *testing.T) {
	w := newWorld(t)
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "nope", Title: "T", Goal: "G"})
	if err == nil {
		t.Fatalf("Start = %v, want an error", th)
	}
	if n := w.count(`SELECT count(*) FROM threads`); n != 0 {
		t.Fatalf("%d threads were stored", n)
	}
}

func TestStartWithNoComputerPausesTheThreadWithAReasonAndAFix(t *testing.T) {
	cases := []struct {
		name  string
		setup func(w *world)
	}{
		{"no computer at all", func(*world) {}},
		{"the only computer is away", func(w *world) { w.machine("m1", computers.Facts{Harnesses: []string{"claude-code"}}) }},
		{"the only computer has no agent", func(w *world) {
			w.machine("m1", computers.Facts{})
			w.connect("m1")
		}},
		{"the only computer is not approved", func(w *world) {
			w.machine("m1", computers.Facts{Harnesses: []string{"claude-code"}})
			if _, err := w.q.SetMachineStatus(w.ctx, store.SetMachineStatusParams{ID: "m1", Status: "pending"}); err != nil {
				w.t.Fatal(err)
			}
			w.connect("m1")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			w.project()
			c.setup(w)
			th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
			if err != nil {
				t.Fatal(err)
			}
			if th.State != "paused" || th.Reason == "" || th.Fix == "" || th.PauseReason != "no_computer" {
				t.Fatalf("thread = %s, reason %q, fix %q, pause reason %q", th.State, th.Reason, th.Fix, th.PauseReason)
			}
			if rs := w.runs(th.Id); len(rs) != 0 {
				t.Fatalf("a paused thread got %d runs", len(rs))
			}
		})
	}
}

func TestPlaceNeverGivesAThreadASecondActiveRun(t *testing.T) {
	w := newWorld(t)
	w.project()
	_, l := w.computer("m1")
	w.computer("m2")
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
	if err != nil {
		t.Fatal(err)
	}
	row := w.thread(th.Id)
	w.side.Hub.Place(w.ctx, row, nil, "again")
	w.side.Hub.Place(w.ctx, row, []string{"m1"}, "elsewhere")
	if rs := w.runs(th.Id); len(rs) != 1 {
		t.Fatalf("the thread has %d runs, want 1", len(rs))
	}
	if n := len(l.assigned()); n > 1 {
		t.Fatalf("the computer was assigned %d runs", n)
	}
}

func TestPlaceStopsAtTheParallelCapOfAnAgent(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.computer("m1")
	var last *pb.Thread
	// The default cap is 3 runs per sign-in.
	for range 4 {
		th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
		if err != nil {
			t.Fatal(err)
		}
		last = th
	}
	if last.State != "paused" {
		t.Fatalf("the fourth thread is %s, want paused at the cap", last.State)
	}
	if n := w.count(`SELECT count(*) FROM runs`); n != 3 {
		t.Fatalf("%d runs, want 3", n)
	}
}

func TestAssignmentToAComputerThatDropsItStaysQueued(t *testing.T) {
	w := newWorld(t)
	w.project()
	_, l := w.computer("m1")
	l.err = errors.New("socket closed")
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
	if err != nil {
		t.Fatal(err)
	}
	if run := w.activeRun(th.Id); run.State != "queued" {
		t.Fatalf("run = %s, want queued until its computer takes it", run.State)
	}
	l.err = nil
	d := w.online.Get("m1")
	w.side.Hub.ResumeRunsOn(w.ctx, d)
	if run := w.activeRun(th.Id); run.State != "starting" {
		t.Fatalf("run = %s after the computer came back, want starting", run.State)
	}
	if n := len(l.assigned()); n != 2 {
		t.Fatalf("assigned %d times, want the first try and the resend", n)
	}
}

// Bug: a thread that started at the moment its computer came online stayed paused, as neither knew of the other.
// Property: whenever in the start of a thread its computer comes, the thread has a run.
func TestAThreadRunsWheneverItsComputerComes(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.machine("m1", computers.Facts{Harnesses: []string{"claude-code"}})
	hook := w.inBetween(side.Config{})
	for n, more := 1, true; more; n++ {
		var d *computers.Machine
		var th string
		more = hook.before(n, func() { d, _ = w.connect("m1"); w.side.MachineOnline(w.ctx, d) }, func() { th = w.start("G") })
		if row := w.thread(th); more && len(w.runs(th)) != 1 {
			t.Errorf("the computer came before query %d, and the thread is %s (%s) with %d runs", n, row.State, row.Reason, len(w.runs(th)))
		}
		if more {
			w.online.Remove(d)
			w.act(th, "resolve")
		}
	}
}
