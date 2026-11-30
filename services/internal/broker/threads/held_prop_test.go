package threads

import (
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// Bug: a message for a thread whose run was on a computer that was away started a second run on another computer,
// or was lost when there was no other (PR 127). The fix holds the message for the run.
// Property: for any mix of holding and taking over several runs, every held message comes out exactly once, for
// the run it was held for, in the order it arrived.
func TestHeldMessagesComeOutOnceInOrder(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		h := &Hub{held: map[string][]input{}}
		want := map[string][]string{}
		got := map[string][]string{}
		runs := []string{"r1", "r2", "r3"}
		n := 0
		take := func(run string) {
			for _, in := range h.takeHeld(run) {
				got[run] = append(got[run], in.text)
			}
		}
		for range rapid.IntRange(0, 60).Draw(t, "steps") {
			run := rapid.SampledFrom(runs).Draw(t, "run")
			if rapid.Bool().Draw(t, "hold") {
				n++
				text := string(rune('a'+n%26)) + run
				h.hold(run, input{text: text})
				want[run] = append(want[run], text)
			} else {
				take(run)
			}
		}
		for _, run := range runs {
			take(run)
			if !reflect.DeepEqual(got[run], want[run]) {
				t.Fatalf("run %s: took %v, held %v", run, got[run], want[run])
			}
		}
	})
}
