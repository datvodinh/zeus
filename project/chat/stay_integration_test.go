//go:build integration

package chat_test

import (
	"context"
	"slices"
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
	hosted(t, w, "p1")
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

// Bug (2026-12-25): a program that met its usage limit in a turn that no wake waited for rests until its next stay. That did
// not come, as nothing followed from such a turn, and the messages after it ran out of time.
func TestALimitThatEndedNoWakeKeepsNobodyWaiting(t *testing.T) {
	ctx := context.Background()
	for name, known := range map[string]bool{"before your message": true, "with it": false} {
		t.Run("the project hears of it "+name, func(t *testing.T) {
			w, o := atWork(t)
			o.end("completed")
			o.post(100, true)
			o.begin()
			o.say("What I began is over.")
			o.end("limited")
			if known {
				o.post(100, true)
			}
			say(t, w, "Or a shorter one")
			w.Side.Coordinator.Pass(ctx, 0)
			o.hearAll()
			o.post(100, true)
			w.Side.Coordinator.Pass(ctx, 0)
			o.hearAll()
			if got := states(t, w); got != "done running" || !o.mind().some() {
				t.Fatalf("the wakes are %s, and the coordinator has\n%s", got, in(o.log))
			}
		})
	}
}

// Bug (2026-12-26): a coordinator answered, what it began by itself after that failed, and its project heard of both at once.
// It took the failure for that of the answer, and had the next host try again what was done already.
func TestAnAnswerCountsWhateverFailsAfterIt(t *testing.T) {
	for name, fail := range map[string]func(*office){
		"an error":              func(o *office) { o.end("error") },
		"a limit":               func(o *office) { o.end("limited") },
		"its program is broken": func(o *office) { o.leave("it ended 6 times in one turn") },
	} {
		t.Run(name, func(t *testing.T) {
			w, o := atWork(t)
			o.end("completed")
			o.begin()
			o.say("What I began is over.")
			fail(o)
			o.post(100, true)
			w.Side.Coordinator.Pass(context.Background(), 0)
			if got := states(t, w); got != "done" {
				t.Fatalf("the wake is %s, and the coordinator has\n%s", got, in(o.log))
			}
		})
	}
}

// What a coordinator was at by itself when your message came is not the answer to it, whether that ended before or after.
func TestATurnOfItsOwnAnswersNothing(t *testing.T) {
	for name, before := range map[string]bool{"it ended before your message came": true, "and after": false} {
		t.Run(name, func(t *testing.T) {
			w, o := atWork(t)
			o.end("completed")
			o.post(100, true)
			o.begin()
			o.say("What I began is over.")
			if before {
				o.end("completed")
			}
			say(t, w, "Or a shorter one")
			w.Side.Coordinator.Pass(context.Background(), 0)
			o.hearAll()
			if !before {
				o.end("completed")
			}
			o.post(100, true)
			if got := states(t, w); got != "done running" || !o.mind().some() {
				t.Fatalf("the wakes are %s, and the coordinator has\n%s", got, in(o.log))
			}
		})
	}
}

// A computer with an older version of the app has no coordinator before it has updated itself: a project without a
// computer does not take it, and in one that moved there the coordinator ends what it is at where it is.
func TestACoordinatorWaitsForItsComputerToUpdateItself(t *testing.T) {
	ctx := context.Background()
	w, o := atWork(t)
	o.away()
	w.Online.Remove(w.Online.Get("m2"))
	w.Machine(t, "m3", "older", "claude-code")
	w.Online.Remove(w.Online.Get("m3"))
	set(t, w, `UPDATE machines SET facts = facts - 'allAgents' WHERE id = 'm3'`)
	w.Project(t, "p2", "p2")
	older := opened(w, "m3", t.Fatalf)
	w.Side.Coordinator.TakeHosts(ctx)
	if pr, err := w.Q.GetProject(ctx, "p2"); err != nil || pr.CoordinatorMachine != "" {
		t.Fatalf("it is for %q: %v", pr.CoordinatorMachine, err)
	}

	o.back()
	set(t, w, `UPDATE projects SET coordinator_machine = 'm3' WHERE id = 'p1'`)
	w.Side.Coordinator.HostMoved(ctx, "p1")
	say(t, w, "Book it")
	w.Side.Coordinator.Pass(ctx, 0)
	o.hearAll()
	o.say("It is planned.")
	o.end("completed")
	o.post(100, true)
	w.Side.Coordinator.Pass(ctx, 0)
	older.hearAll()
	if got := states(t, w); got != "done queued" || older.stay != nil {
		t.Fatalf("the wakes are %s, and the older computer has %v", got, older.stay)
	}

	set(t, w, `UPDATE machines SET facts = facts || '{"allAgents": true}' WHERE id = 'm3'`)
	w.Side.Coordinator.Pass(ctx, 0)
	older.hearAll()
	if got := states(t, w); got != "done running" || !older.mind().some() || !slices.Contains(words(older.log), "It is planned.") {
		t.Fatalf("the wakes are %s, and the coordinator has\n%s", got, in(older.log))
	}
}
