//go:build integration

package chat_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"example.com/app/project/side/sidetest"
	pb "example.com/app/shared/gen/protocolv1"
)

// atWork is a project whose coordinator is in a turn on your message, on m1.
func atWork(t *testing.T) (*sidetest.World, *office) {
	t.Helper()
	w := offices(t)
	durably(t, w, "p1")
	w.Online.Remove(w.Online.Get("m1"))
	o := opened(w, "m1", t.Fatalf)
	say(t, w, "Plan the trip")
	w.Side.Coordinator.Pass(context.Background(), 0)
	o.hearAll()
	o.say("I am at it.")
	o.post(100, true)
	return w, o
}

// states are the project's wakes, the oldest first.
func states(t *testing.T, w *sidetest.World) string {
	t.Helper()
	var out []string
	for _, r := range wakesOf(t, w, "p1") {
		out = append(out, r.State)
	}
	return strings.Join(out, " ")
}

// A turn whose time is up is over for its project at once: what it still calls is refused, and the next message waits
// until it has ended.
func TestATurnWhoseTimeIsUpMakesRoomFirst(t *testing.T) {
	ctx := context.Background()
	w, o := atWork(t)
	w.Side.Coordinator.Pass(ctx, time.Hour)
	say(t, w, "Or a shorter one")
	w.Side.Coordinator.Pass(ctx, 0)
	if got := states(t, w); got != "failed queued" {
		t.Fatalf("the wakes are %s", got)
	}
	call := &pb.AgentToolCall{Run: o.run(), Call: "c1", Line: uint64(o.stored), Tool: "post_message", ArgsJson: `{"text": "Here it is"}`}
	if res, code := o.ask(call); code != "" || !strings.Contains(res.GetAgentToolResult().GetRefused(), "this turn is over") {
		t.Fatalf("its call came to %v %s", res, code)
	}

	o.hearAll()
	o.post(100, true)
	w.Side.Coordinator.Pass(ctx, 0)
	o.hearAll()
	if got := states(t, w); got != "failed running" || !o.mind().some() || len(o.mind().open) > 0 {
		t.Fatalf("the wakes are %s, and the coordinator has %+v", got, o.mind())
	}
}

// Moved to a computer from before the durable core, a project has its coordinator there as ever, and what it was at is
// handed out again. Back on the other one it has a new journal, as the one from before lacks what was done meanwhile.
func TestAnOlderComputerHasTheCoordinatorAsEver(t *testing.T) {
	ctx := context.Background()
	w, o := atWork(t)
	before := o.agent
	move := func(to string) {
		set(t, w, `UPDATE projects SET coordinator_machine = $1`, to)
		w.Side.Coordinator.HostMoved(ctx, "p1")
		w.Side.Coordinator.Pass(ctx, 0)
		w.Side.Coordinator.Pass(ctx, 0)
	}
	older, link := w.Machine(t, "m3", "older", "claude-code")
	move("m3")
	wake := link.Next(t, func(ev *pb.Event) bool { return ev.GetWake() != nil }).GetWake()
	if !strings.Contains(wake.Envelope, "Plan the trip") || !strings.Contains(wake.ContextPack, "Plan the trip") {
		t.Fatalf("the older computer got %v", wake)
	}
	done := &pb.WakeDone{Wake: wake.Id, Attempt: wake.Attempt, Outcome: "ok", HostSession: "theirs"}
	if _, _, err := w.Side.FromMachine(ctx, older, &pb.Request{Params: &pb.Request_WakeDone{WakeDone: done}}); err != nil {
		t.Fatal(err)
	}

	coordinatorSays(t, w, "It is planned")
	say(t, w, "Book it")
	move("m1")
	o.hearAll()
	if m := o.mind(); states(t, w) != "done running" || o.agent == before || len(m.wait) != 1 {
		t.Fatalf("the wakes are %s, and the coordinator %s has %+v", states(t, w), o.agent, m)
	}
	if told := o.stay.Agent.Context; !strings.Contains(told, "It is planned") {
		t.Fatalf("it is told\n%s", told)
	}
}
