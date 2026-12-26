//go:build integration

package threads_test

import (
	"slices"
	"testing"

	"example.com/app/project/threads"
	pb "example.com/app/shared/gen/protocolv1"
)

// comes is what can come from an agent in the middle of a turn.
var comes = map[string]func(c *pc){
	"another word":    func(c *pc) { c.say("I go on.") },
	"its turn's end":  func(c *pc) { c.end("done") },
	"a turn's error":  func(c *pc) { c.end("failed") },
	"a limit":         func(c *pc) { c.end("limited") },
	"its run's error": func(c *pc) { c.leave("it broke") },
}

// Bug: what an agent said while its thread was being resolved put the thread back to work, and it stayed there.
// Property: whatever comes from an agent while a person resolves or pauses its thread, and whichever of the two is in
// the middle of what it does, the thread stays as the person wants it.
func TestAThreadThatIsPutToRestStaysSo(t *testing.T) {
	t.Parallel()
	for act, state := range map[string]string{"resolve": "done", "pause": "paused"} {
		t.Run(act, func(t *testing.T) {
			t.Parallel()
			w := projectWorld(t)
			at := w.pc("m1")
			hook := w.inBetween()
			hook.Writes = true
			// one has both happen, the second right before the n-th write of the first, and says whether it has so many.
			one := func(what string, agentFirst bool, n int) bool {
				c := &pc{w: w, id: at.id, fail: t.Errorf, d: at.d, l: at.l, read: len(at.l.events())}
				thread := w.start("Make a page")
				for c.hear() {
				}
				c.say("I begin.")
				c.post(100, true)
				var refused error
				first, second := func() { refused = w.side.Hub.Act(w.ctx, thread, act) }, func() { comes[what](c); c.post(100, true) }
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

// Bug: a heartbeat that came while the database failed ended every agent of that computer, as a run that could not be read
// counted as one that is not there.
// Property: wherever the database fails while a heartbeat is answered, no agent is told to stop but one that is not known.
func TestAFailingDatabaseEndsNoAgent(t *testing.T) {
	t.Parallel()
	w := projectWorld(t)
	d, l := w.computer("m1")
	w.inBetween()
	runs := []string{"r_unknown", w.activeRun(w.start("Make a page")).ID, w.activeRun(w.start("Make another one")).ID}
	told := func() (out []string) {
		for _, ev := range l.events() {
			if c := ev.GetRunCancel(); c != nil {
				out = append(out, c.Run)
			}
		}
		return out
	}
	beat := func() {
		_, _, _ = w.side.FromMachine(w.ctx, d, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: runs}}})
	}
	for n := 1; w.stopped(n, beat); n++ {
		if slices.ContainsFunc(told(), func(run string) bool { return run != runs[0] }) {
			t.Fatalf("the database failed at query %d, and of %v these were told to stop: %v", n, runs, told())
		}
	}
	if beat(); !slices.Contains(told(), runs[0]) {
		t.Fatal("a run that nobody knows goes on")
	}
}

// Property: whenever you write while the last lines of a turn come, or those of something that the agent takes between
// two turns, the thread is in a turn after that. Nobody hears of an end that was none.
func TestAThreadIsInATurnWhileAMessageWaits(t *testing.T) {
	t.Parallel()
	w := projectWorld(t)
	w.models.listed = map[string]bool{"claude-code/n": true}
	at := w.pc("m1")
	hook := w.inBetween()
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
		w := projectWorld(t)
		w.pc("m1")
		if _, err := w.pool.Exec(w.ctx, `INSERT INTO threads (id, project_id, title, goal, state, reason, in_turn, harness, sign_in)
			VALUES ('th', 'p1', 'Pages', 'Make a page', $1, $2, $3, 'claude-code', 'login')`, c.state, c.reason, c.inTurn); err != nil {
			t.Fatal(err)
		}
		if err := w.side.Hub.SetModel(w.ctx, "th", "codex", "", "you"); err != nil {
			t.Fatal(err)
		}
		state, reason, runs := c.state, c.reason, 0
		if c.goesOn {
			state, reason, runs = "working", "", 1
		}
		if row := w.thread("th"); row.Harness != "codex" || row.SignIn != "" || row.State != state || row.Reason != reason || row.InTurn != c.goesOn || len(w.runs("th")) != runs {
			t.Errorf("%s: %s has it, it is %s (%s), in a turn: %v, waits for %q, with %d runs", name, row.Harness, row.State, row.Reason, row.InTurn, row.SignIn, len(w.runs("th")))
		}
	}
}
