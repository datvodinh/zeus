//go:build integration

package threads_test

import (
	"fmt"
	"testing"

	"example.com/app/project/side"
	"example.com/app/project/threads"
	pb "example.com/app/shared/gen/protocolv1"
)

func turnEnd(why string) *pb.StreamEvent {
	return &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: why}}}
}

// comes is what can come from an agent in the middle of a turn, on each core.
var comes = map[string]struct {
	core0 func(k *working)
	core1 func(c *pc)
}{
	"another word":   {func(k *working) { k.send(say("a", "I go on.")) }, func(c *pc) { c.say("I go on.") }},
	"its turn's end": {func(k *working) { k.send(turnEnd("completed")) }, func(c *pc) { c.end("done") }},
	"a turn's error": {func(k *working) { k.send(turnEnd("error")) }, func(c *pc) { c.end("failed") }},
	"a limit":        {func(k *working) { k.send(turnEnd("limited")) }, func(c *pc) { c.end("limited") }},
	"its run's error": {func(k *working) {
		if err := k.w.side.Hub.RunFinished(k.w.ctx, k.d, &pb.RunFinish{Run: k.run, State: "failed"}); err != nil {
			k.w.t.Errorf("finish: %v", err)
		}
	}, func(c *pc) { c.leave("it broke") }},
}

// Bug: what an agent said while its thread was being resolved put the thread back to work, and it stayed there.
// Property: whatever comes from an agent while a person resolves or pauses its thread, and whichever of the two is in
// the middle of what it does, the thread stays as the person wants it, on both cores.
func TestAThreadThatIsPutToRestStaysSo(t *testing.T) {
	t.Parallel()
	for core := range 2 {
		for act, state := range map[string]string{"resolve": "done", "pause": "paused"} {
			t.Run(fmt.Sprintf("%s on core %d", act, core), func(t *testing.T) {
				t.Parallel()
				w := durableWorld(t)
				at := w.durably("m1")
				hook := w.inBetween(side.Config{Core: 1})
				hook.Writes = true
				w.core(core)
				// one has both happen, the second right before the n-th write of the first, and says whether it has so many.
				one := func(what string, agentFirst bool, n int) bool {
					var thread string
					var agent func()
					if core == 0 {
						k := startWorking(t, w)
						k.send(say("a", "I begin."))
						thread, agent = k.thread, func() { comes[what].core0(k) }
					} else {
						c := &pc{w: w, id: at.id, fail: t.Errorf, d: at.d, l: at.l, read: len(at.l.events())}
						thread = w.start("Make a page")
						for c.hear() {
						}
						c.say("I begin.")
						c.post(100, true)
						agent = func() { comes[what].core1(c); c.post(100, true) }
					}
					var refused error
					first, second := func() { refused = w.side.Hub.Act(w.ctx, thread, act) }, agent
					if agentFirst {
						first, second = second, first
					}
					more := hook.Before(n, second, first)
					row := w.thread(thread)
					switch _, err := w.q.ActiveRunForThread(w.ctx, thread); {
					case !more:
					case refused != nil && act == "pause" && row.State == "failed":
						// It failed first, and there is nothing to pause any more.
					case refused != nil:
						t.Errorf("%s: the person could not: %v", what, refused)
					case row.State != state, row.InTurn, act == "pause" && row.Reason != threads.PausedByYou:
						t.Errorf("%s, write %d, the agent first: %v: the thread is %s (%s), in a turn: %v", what, n, agentFirst, row.State, row.Reason, row.InTurn)
					case err == nil:
						t.Errorf("%s, write %d, the agent first: %v: it still runs", what, n, agentFirst)
					}
					w.act(thread, "resolve")
					return more
				}
				for what := range comes {
					for _, agentFirst := range []bool{false, true} {
						n := 1
						for one(what, agentFirst, n) {
							n++
						}
					}
				}
			})
		}
	}
}

// Property: whenever you write while the last lines of a turn come, or those of something that the agent takes between
// two turns, the thread is in a turn after that. Nobody hears of an end that was none.
func TestAThreadIsInATurnWhileAMessageWaits(t *testing.T) {
	t.Parallel()
	w := durableWorld(t)
	w.models.listed = map[string]bool{"claude-code/n": true}
	at := w.durably("m1")
	hook := w.inBetween(side.Config{Core: 1})
	for _, between := range []bool{false, true} {
		for n, more := 1, true; more; n++ {
			c := &pc{w: w, id: at.id, fail: t.Errorf, d: at.d, l: at.l, read: len(at.l.events())}
			thread := w.start("Make a page")
			for c.hear() {
			}
			c.say("I am at it.")
			c.end("done")
			ended := w.turnsHeardOf() + 1
			if between {
				c.post(100, true)
				if err := w.side.Hub.SetModel(w.ctx, thread, "claude-code", "n", "you"); err != nil {
					t.Fatal(err)
				}
				for c.hear() {
				}
			}
			more = hook.Before(n, func() { w.message(thread, "In blue") }, func() { c.post(100, true) })
			if row := w.thread(thread); more && (!row.InTurn || row.State != "working" || w.turnsHeardOf() > ended) {
				t.Errorf("between two turns: %v, query %d: the thread is %s, in a turn: %v, and %d ends are heard of, not %d", between, n, row.State, row.InTurn, w.turnsHeardOf(), ended)
			}
			w.act(thread, "resolve")
		}
	}
}

// Another agent goes on with a thread at once when the last one had something to do, else with your next message. What
// that one waited for is nothing to it.
func TestAnotherAgentGoesOnWithAThread(t *testing.T) {
	for name, c := range map[string]struct {
		state, reason  string
		inTurn, goesOn bool
	}{
		"in a turn":             {"working", "", true, true},
		"it waited for a limit": {"paused", "Waiting for the limit reset at 15:04", false, true},
		"you paused it":         {"paused", threads.PausedByYou, false, false},
		"between two turns":     {"review_ready", "", false, false},
	} {
		w := durableWorld(t)
		w.durably("m1")
		for core := range 2 {
			w.core(core)
			id := fmt.Sprintf("th%d", core)
			if _, err := w.pool.Exec(w.ctx, `INSERT INTO threads (id, project_id, title, goal, state, reason, in_turn, harness, sign_in)
				VALUES ($1, 'p1', 'Pages', 'Make a page', $2, $3, $4, 'claude-code', 'login')`, id, c.state, c.reason, c.inTurn); err != nil {
				t.Fatal(err)
			}
			if err := w.side.Hub.SetModel(w.ctx, id, "codex", "", "you"); err != nil {
				t.Fatal(err)
			}
			state, reason, runs := c.state, c.reason, 0
			if c.goesOn {
				state, reason, runs = "working", "", 1
			}
			if row := w.thread(id); row.Harness != "codex" || row.SignIn != "" || row.State != state || row.Reason != reason || row.InTurn != c.goesOn || len(w.runs(id)) != runs {
				t.Errorf("%s, core %d: %s has it, it is %s (%s), in a turn: %v, waits for %q, with %d runs", name, core, row.Harness, row.State, row.Reason, row.InTurn, row.SignIn, len(w.runs(id)))
			}
		}
	}
}
