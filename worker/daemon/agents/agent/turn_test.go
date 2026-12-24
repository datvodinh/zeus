package agent

import (
	"fmt"
	"slices"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

// A program reads when it wants to, and can begin a turn of its own. What it has read is not given again, and an end is
// that of the turn it was in.
func TestWhatAProgramDoesByItself(t *testing.T) {
	handed := func(t *testing.T) (*bench, string) {
		b := newBench(t, "claude-code")
		begins(b)
		b.say(person("m2", "two"))
		return b, b.next(Send).ID
	}
	idles := func(t *testing.T, b *bench) {
		t.Helper()
		if took := b.wait(never); took != Usual.Idle {
			t.Errorf("after %d ms it orders %+v", took, b.orders)
		}
	}
	for _, c := range []struct {
		what  string
		reads func(text string) []Record
	}{
		{"it reads a text in the middle of a turn", func(text string) []Record {
			return []Record{{Took: text}, says("m:2", "done"), ends("completed", 5), state("idle")}
		}},
		{"it reads a text after the turn", func(text string) []Record {
			return []Record{ends("completed", 5), state("idle"), state("running"), {Took: text}, says("m:2", "done"), ends("completed", 5), state("idle")}
		}},
		{"it says so before it runs again", func(text string) []Record {
			return []Record{ends("completed", 5), state("idle"), {Took: text}, state("running"), says("m:2", "done"), ends("completed", 5), state("idle")}
		}},
	} {
		t.Run(c.what, func(t *testing.T) {
			b, text := handed(t)
			for _, r := range c.reads(text) {
				if b.hear(r); len(b.orders) > 0 {
					t.Fatalf("after %+v it orders %+v", r, b.orders)
				}
			}
			idles(t, b)
		})
	}
	t.Run("it does something of its own", func(t *testing.T) {
		b := newBench(t, "claude-code")
		begins(b)
		b.hear(ends("completed", 5), state("idle"), state("running"), says("m:2", "By the way"))
		if b.say(person("m2", "two")); b.next(Send).ID != "item:m2" || !b.a.s.Turn.Own {
			t.Error("its own turn is not seen")
		}
	})
	t.Run("the end of its own turn is not that of the next", func(t *testing.T) {
		b := newBench(t, "claude-code")
		begins(b)
		b.hear(ends("completed", 5), state("idle"))
		b.say(person("m2", "two"))
		turn := b.next(Send)
		b.hear(state("running"), says("m:2", "By the way"), ends("completed", 5), state("idle"))
		if s := b.a.s; !s.InTurn || len(s.Open) != 1 {
			t.Fatalf("the turn that it did not read yet is over: %+v", b.last(KindEnd))
		}
		b.hear(state("running"), Record{Took: turn.ID}, says("m:3", "done"), ends("completed", 5), state("idle"))
		idles(t, b)
	})
	t.Run("it does not say what it reads", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.up()
		b.next(Send)
		b.hear(state("running"), says("m:1", "I begin"))
		if b.say(person("m2", "two")); len(b.orders) > 0 {
			t.Errorf("in the middle of the turn it is told %+v", b.orders)
		}
		b.hear(ends("completed", 5), state("idle"))
		if b.next(Send); !slices.Equal(b.taken(), []string{"m2"}) {
			t.Errorf("the next turn takes %v", b.taken())
		}
	})
	t.Run("it does not take a text in the middle of a turn", func(t *testing.T) {
		b, text := handed(t)
		b.hear(Record{Did: text, Err: "no such request"})
		if b.say(person("m3", "three")); len(b.orders) > 0 {
			t.Errorf("it is told more: %+v", b.orders)
		}
		b.hear(ends("completed", 5), state("idle"))
		if b.next(Send); !slices.Equal(b.taken(), []string{"m2", "m3"}) {
			t.Errorf("the next turn takes %v", b.taken())
		}
	})
	t.Run("it takes one text and not the next", func(t *testing.T) {
		b, text := handed(t)
		b.say(person("m3", "three"))
		b.hear(Record{Did: b.next(Send).ID, Err: "no such request"}, ends("completed", 5), state("idle"))
		if len(b.orders) > 0 {
			t.Errorf("it is told again what it has: %+v", b.orders)
		}
		b.hear(state("running"), Record{Took: text}, says("m:2", "done"), ends("completed", 5), state("idle"))
		if b.next(Send); !slices.Equal(b.taken(), []string{"m3"}) {
			t.Errorf("the next turn takes %v", b.taken())
		}
	})
}

// The apps are told of every end, whatever it was, once, and of nothing that they had not seen begin.
func TestTheAppsHearOfEveryEnd(t *testing.T) {
	stop := func(b *bench) { b.say(Item{ID: "s1", Do: Stop, From: Human}) }
	dies := func(b *bench) { b.hear(over("exit status 1")) }
	for _, c := range []struct {
		what   string
		happen func(b *bench)
		events []string
	}{
		{"a turn", func(b *bench) { begins(b); b.hear(ends("completed", 5), state("idle")) }, []string{"state running", "m:1", "turn completed", "state idle"}},
		{"a turn that is stopped", func(b *bench) { begins(b); stop(b); b.hear(ends("interrupted", 5), state("idle")) }, []string{
			"state running", "m:1", "turn interrupted", "state idle",
		}},
		{"an error of a turn that is stopped", func(b *bench) { begins(b); stop(b); b.hear(ends("error", 5), state("idle")) }, []string{
			"state running", "m:1", "turn interrupted", "state idle",
		}},
		{"a turn that is stopped before a word", func(b *bench) {
			b.say(person("m1", "one"))
			b.given()
			stop(b)
			b.hear(ends("completed", 0), state("idle"))
		}, []string{"state running", "turn interrupted", "state idle"}},
		{"a turn without a word, twice", func(b *bench) {
			b.say(person("m1", "one"))
			for range 2 {
				b.given()
				b.hear(ends("completed", 0), state("idle"))
			}
		}, []string{"state running", "state idle", "state running", "turn error", "state idle"}},
		{"a program that ends in the middle of a step", func(b *bench) {
			begins(b)
			b.hear(runs("t:1", "in_progress", "make", ""), runs("t:2", "in_progress", "ls", ""), runs("t:2", "completed", "", "a file"))
			dies(b)
			b.given()
			b.hear(says("m:1", "Again"), ends("completed", 5), state("idle"))
		}, []string{
			"state running", "m:1", "t:1 in_progress", "t:2 in_progress", "t:2 completed", "t:1 failed",
			"state running", "p2-m:1", "p2-turn completed", "state idle",
		}},
		{"a stop while no program runs", func(b *bench) { begins(b); dies(b); stop(b) }, []string{"state running", "m:1", "halt:13 interrupted", "state idle"}},
		{"a stop before a program runs", func(b *bench) { b.say(person("m1", "one")); stop(b) }, []string{"halt:4 interrupted", "state idle"}},
		{"a stop of a result that is still to come", func(b *bench) { waits(b, "c1"); b.hear(ends("completed", 5), state("idle")); stop(b) }, []string{
			"state running", "m:1", "state running", "p2-turn completed", "state idle",
		}},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := newBench(t, "claude-code")
			c.happen(b)
			var events []string
			for _, l := range b.d.lines {
				if ev := l.Event; ev != nil {
					how := ev.GetSessionState().GetState() + ev.GetTurnEnd().GetReason() + ev.GetToolCall().GetStatus()
					events = append(events, trimmed(ev, how))
				}
			}
			if !slices.Equal(events, c.events) {
				t.Errorf("the events are\n%q, not\n%q", events, c.events)
			}
		})
	}
}

func trimmed(ev *pb.StreamEvent, how string) string {
	if how == "" {
		return ev.Id
	}
	return fmt.Sprintf("%s %s", ev.Id, how)
}

// waits is a turn whose calls were made by a program that is gone, so that their results come as messages.
func waits(b *bench, calls ...string) {
	b.t.Helper()
	begins(b)
	for _, id := range calls {
		b.hear(Record{Call: &Call{ID: id, Tool: "wait_for"}})
	}
	b.hear(over("exit status 1"))
	b.given()
}

// A turn that ends at a limit is read together with what was used: when that is over. What was said before that is there
// before it too.
func TestWhereInAJournalSomethingWasUsed(t *testing.T) {
	b := newBench(t, "codex")
	begins(b)
	b.must(b.a.Online())
	b.must(b.a.Stored(b.a.s.N))
	b.way = nil
	b.hear(says("m1", "Before it"), Record{Usage: &pb.Usage{Status: "limited"}}, ends("limited", 3))
	if len(b.way) != 2 || b.way[0].lines != nil || b.way[0].after != b.way[1].after+1 || len(b.way[1].lines) != 2 {
		t.Errorf("the project side is told %+v", b.way)
	}
}

// A stop is for all that the agent was about to do. A message that wants to be first only ends the turn.
func TestWhatAStopEnds(t *testing.T) {
	stop, first := Item{ID: "s1", Do: Stop, From: Human}, Item{ID: "m2", From: Human, Text: "two", Now: true}
	for _, c := range []struct {
		what  string
		stops func(b *bench)
		waits []string
	}{
		{"a stop", func(b *bench) { b.say(stop); b.hear(ends("interrupted", 5), state("idle")) }, nil},
		{"a message that wants to be first", func(b *bench) { b.say(first); b.hear(ends("interrupted", 5), state("idle")) }, []string{"c1"}},
		{"a stop, and then that message", func(b *bench) { b.say(stop, first); b.hear(ends("interrupted", 5), state("idle")) }, nil},
		{"a stop that comes as the turn ends by itself", func(b *bench) { b.say(stop); b.hear(ends("completed", 5), state("idle")) }, nil},
		{"a stop after the turn", func(b *bench) { b.hear(ends("completed", 5), state("idle")); b.say(stop) }, nil},
		{"no stop", func(b *bench) { b.hear(ends("completed", 5), state("idle")) }, []string{"c1"}},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := newBench(t, "claude-code")
			waits(b, "c1")
			c.stops(b)
			if l := b.last(KindEnd); !slices.Equal(l.Waits, c.waits) {
				t.Errorf("it still waits for %v, not %v", l.Waits, c.waits)
			}
		})
	}
	t.Run("a call that it dropped is not sent again", func(t *testing.T) {
		b := newBench(t, "claude-code")
		waits(b, "c1")
		a, err := Begin(b.d, b, &b.opt, &Stay{ID: "st2", Computer: "A", Harness: "codex"}, b.past(b.d.lines), stop)
		b.must(err)
		b.a, b.calls = a, nil
		if b.must(b.a.Online()); len(b.calls) > 0 {
			t.Errorf("the next stay asks for %+v", b.calls)
		}
	})
	t.Run("a stop is for the turn that ran", func(t *testing.T) {
		b := newBench(t, "claude-code")
		begins(b)
		b.say(stop)
		if o := b.next(Interrupt); o.Heard != b.rec {
			t.Errorf("the stop is for what was heard until record %d, not %d", o.Heard, b.rec)
		}
	})
	t.Run("a program that cannot be stopped is ended", func(t *testing.T) {
		b := newBench(t, "claude-code")
		begins(b)
		b.say(stop)
		b.hear(Record{Did: b.next(Interrupt).ID, Err: "broken pipe"})
		b.next(Kill)
	})
	t.Run("what comes after the stay is for the next", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.must(b.a.Over("paused"))
		b.say(person("m1", "one"))
		if b.a.s.Known["m1"] {
			t.Error("a stay that is over takes it")
		}
	})
}
