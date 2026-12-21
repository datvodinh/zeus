package stack

import (
	"sync"
	"testing"

	"pgregory.net/rapid"
)

// Bug: two brokers were given one port, or an outbound connection took a broker's port between probe and bind.
// Property: however many stacks ask at once and however often, no port is handed out twice in one test process,
// and none is in an ephemeral range.
func TestFreePortNeverRepeats(t *testing.T) {
	var all sync.Map // every port this test was given, across rapid's runs
	rapid.Check(t, func(rt *rapid.T) {
		askers := rapid.IntRange(1, 16).Draw(rt, "stacks starting at once")
		each := rapid.IntRange(1, 12).Draw(rt, "ports each")
		ports := make(chan int, askers*each)
		var wg sync.WaitGroup
		for range askers {
			wg.Go(func() {
				for range each {
					ports <- FreePort(t)
				}
			})
		}
		wg.Wait()
		close(ports)
		for p := range ports {
			if p < FreePortLow || p > FreePortHigh {
				rt.Fatalf("port %d is outside %d-%d, where an outbound connection can take it", p, FreePortLow, FreePortHigh)
			}
			if _, dup := all.LoadOrStore(p, true); dup {
				rt.Fatalf("port %d handed out twice", p)
			}
		}
	})
}
