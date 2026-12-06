package computers

import (
	"context"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Bug: a project made right after its computer was approved was kept on the broker for twenty seconds: the broker
// asked the computer to wake once, before its daemon had connected, and never again (2026-12-06). The fix waits for
// the computer's session before asking.
// Property: for any run of sessions connecting and ending, waiting with no time left gives the current session or
// none, and a wait that began while the computer was away gives the session it connects with next.
func TestWaitGivesTheSessionAComputerConnectsWith(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		o := NewOnline()
		over, cancel := context.WithCancel(context.Background())
		cancel()
		var cur *Machine
		for range rapid.IntRange(0, 30).Draw(t, "steps") {
			switch rapid.SampledFrom([]string{"connect", "end", "other connects"}).Draw(t, "step") {
			case "connect":
				ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
				got := make(chan *Machine, 1)
				go func() { got <- o.Wait(ctx, "m") }()
				was := cur
				cur = NewMachine("m", "m", nil)
				o.Add(cur)
				// Waiting began with the old session, with none, or after the new one: never anything else.
				if d := <-got; d != cur && (was == nil || d != was) {
					t.Fatalf("the wait gave %p, want the session that connected %p", d, cur)
				}
				stop()
			case "end":
				if cur != nil {
					o.Remove(cur)
					cur = nil
				}
			case "other connects":
				o.Add(NewMachine("other", "other", nil))
			}
			if d := o.Wait(over, "m"); d != cur {
				t.Fatalf("with no time left the wait gave %p, want %p", d, cur)
			}
		}
	})
}
