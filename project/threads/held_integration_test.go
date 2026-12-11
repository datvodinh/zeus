//go:build integration

package threads_test

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/project/side"
	pb "example.com/app/shared/gen/protocolv1"
)

// heldAway is a working thread whose computer went away, with two messages held for its run, and the project side
// restarted since: nothing of the two is in its memory.
func heldAway(t *testing.T) (*world, *working) {
	t.Helper()
	w := newWorld(t)
	k := startWorking(t, w)
	w.online.Remove(k.d)
	w.side.Hub.Deliver(w.ctx, k.thread, "one", "human", false)
	w.side.Hub.Deliver(w.ctx, k.thread, "two", "peer", false)
	if n := w.count(`SELECT count(*) FROM held_inputs WHERE run_id = $1`, k.run); n != 2 {
		t.Fatalf("%d messages held in the records, want 2", n)
	}
	w.build(side.Config{})
	return w, k
}

func inputs(l *link) []string {
	var out []string
	for _, ev := range l.events() {
		if in := ev.GetRunInput(); in != nil {
			out = append(out, in.Run+":"+in.Text+":"+in.Trust)
		}
	}
	return out
}

// T3.2: messages held for a run whose computer is away survive a restart of the project side, and go in their order,
// once: into the run when it is seen alive, into the run it moves to, or into the next run when it ends.
func TestHeldInputsGoOnceInOrder(t *testing.T) {
	t.Run("the run is seen alive", func(t *testing.T) {
		w, k := heldAway(t)
		d, l := w.connect("m1")
		w.side.Hub.ReconcileRuns(w.ctx, d, []string{k.run})
		w.side.Hub.ReconcileRuns(w.ctx, d, []string{k.run})
		if got, want := inputs(l), []string{k.run + ":one:human", k.run + ":two:peer"}; !slices.Equal(got, want) {
			t.Fatalf("the run got %v, want %v", got, want)
		}
		if n := w.count(`SELECT count(*) FROM held_inputs`); n != 0 {
			t.Fatalf("%d messages still held", n)
		}
	})

	t.Run("the run moves", func(t *testing.T) {
		w, k := heldAway(t)
		_, l := w.computer("m2")
		w.side.Hub.MoveRun(w.ctx, w.run(k.run), "offline")
		as := l.assigned()
		if len(as) != 1 || !strings.HasSuffix(as[0].GetPrompt(), "\n\nNew message: one\n\nNew message: two") {
			t.Fatalf("assigned on m2: %v", as)
		}
		if n := w.count(`SELECT count(*) FROM held_inputs`); n != 0 {
			t.Fatalf("%d messages still held after the move", n)
		}
	})

	t.Run("the run ends and the next one starts", func(t *testing.T) {
		w, k := heldAway(t)
		d, l := w.connect("m1")
		if err := w.side.Hub.RunFinished(w.ctx, d, &pb.RunFinish{Run: k.run, State: "finished"}); err != nil {
			t.Fatal(err)
		}
		as := l.assigned()
		if len(as) != 1 || as[0].GetRun().GetId() == k.run || !strings.HasSuffix(as[0].GetPrompt(), "one") {
			t.Fatalf("the next run: %v", as)
		}
		if err := w.side.Hub.RunAccepted(w.ctx, d, &pb.RunAccept{Run: as[0].GetRun().GetId()}); err != nil {
			t.Fatal(err)
		}
		if got, want := inputs(l), []string{as[0].GetRun().GetId() + ":two:peer"}; !slices.Equal(got, want) {
			t.Fatalf("the next run got %v after its first message, want %v", got, want)
		}
		if n := w.count(`SELECT count(*) FROM held_inputs`); n != 0 {
			t.Fatalf("%d messages still held", n)
		}
	})
}
