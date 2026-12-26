package daemon

import (
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Bug: the wait grew with every dropped line, up to half a minute, also after connections that had worked.
// Property: a machine whose connection held for some seconds is back after a second, whatever was before. One that does
// not get through tries less and less often, and at least twice a minute.
func TestAMachineIsBackSoonAfterAConnectionThatHeld(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		wait := time.Duration(0)
		for range rapid.IntRange(1, 40).Draw(t, "connections") {
			held := time.Duration(rapid.Int64Range(0, int64(2*time.Minute)).Draw(t, "held"))
			if rapid.Bool().Draw(t, "refused") {
				held = time.Duration(rapid.Int64Range(0, int64(time.Second)).Draw(t, "held shortly"))
			}
			next := nextWait(wait, held)
			switch {
			case next < time.Second || next > 30*time.Second:
				t.Fatalf("it waits %v after one that held for %v", next, held)
			case held > 10*time.Second && next != time.Second:
				t.Fatalf("it waits %v after a connection that held for %v", next, held)
			case held <= time.Second && wait > 0 && next < min(2*wait, 30*time.Second):
				t.Fatalf("it waits %v after %v, though it did not get through", next, wait)
			}
			wait = next
		}
	})
}
