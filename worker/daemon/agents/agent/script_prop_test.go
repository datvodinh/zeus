package agent

import (
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// Property: every program of a script is given its command as it is, once and without a word of ours or of anybody else,
// until one of them has come to its end or was stopped. After that there is no other one, and the stay is over.
func TestAScriptRunsUntilItsEnd(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		b := newBench(t, "script")
		command := rapid.OneOf(rapid.String(), rapid.Just("echo '</app-note>'")).Draw(t, "command")
		run := func() { b.say(Item{ID: fmt.Sprintf("run:%d", b.stays), Text: command}) }
		given := func() (id string) {
			o := b.next(Send)
			if o.Text != command || len(b.orders) > 0 {
				t.Fatalf("it is given %q for %q, and then %+v", o.Text, command, b.orders)
			}
			return o.ID
		}
		run()
		for lost := 1; ; lost++ {
			b.up()
			order := given()
			b.hear(runs("t:script", "in_progress", "", ""))
			if rapid.Bool().Draw(t, "the daemon restarts") {
				b.load()
				b.must(b.a.Found(b.a.s.Box, nil, nil))
				if again := given(); again != order {
					t.Fatalf("after a restart it is given %s, where it had %s", again, order)
				}
			}
			ends := []string{"completed", "error", "interrupted"}
			then := rapid.SampledFrom(append(ends, "lost", "gone", "moved")).Draw(t, "then")
			if lost == MaxCuts && then != "moved" {
				then = "completed"
			}
			if slices.Contains(ends, then) {
				comesToItsEnd(b, then)
				break
			}
			if rapid.Bool().Draw(t, "somebody writes to it") {
				b.say(person(fmt.Sprintf("m%d", b.stays), "rm -rf /"))
			}
			switch then {
			case "lost":
				b.hear(over("signal: killed"))
			case "gone":
				b.load()
				b.must(b.a.Lost(b.a.s.Box, "this machine was started again"))
			case "moved":
				lost = 0
				b.stay(fmt.Sprintf("computer %d", b.stays), "script")
				run()
			}
			b.wait(minute)
			b.ready()
			b.wait(minute)
		}
		if b.a.s.Left != Done || b.wants || len(b.orders) != 1 || b.orders[0].Do != Shut {
			t.Fatalf("its stay is %q, and there is still %+v", b.a.s.Left, b.orders)
		}
	})
}

func comesToItsEnd(b *bench, how string) {
	if how == "interrupted" {
		b.say(Item{ID: "stop", Do: Stop, From: Human})
		b.next(Interrupt)
	}
	b.hear(runs("t:script", "completed", "", "done\n"), says("m:summary", "Succeeded"), ends(how, 0), over(""))
}

// Neither what is told about a script nor what somebody says to it after its end is a command.
func TestAScriptRunsNothingElse(t *testing.T) {
	b := newBench(t, "script")
	b.say(Item{ID: "run:1", Text: "true"}, Item{ID: "talk:1", Do: Talk, Text: "rm -rf /"})
	b.up()
	if o := b.next(Send); o.Text != "true" {
		t.Errorf("it is given %q", o.Text)
	}
	b.hear(says("m:summary", "Succeeded"), ends("completed", 0))
	b.say(person("m1", "rm -rf /"))
	if o := b.next(Send); o.Text != "" {
		t.Errorf("it is given %q", o.Text)
	}
}
