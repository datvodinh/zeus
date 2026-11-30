package stack

import (
	"sync"
	"testing"

	"pgregory.net/rapid"
)

// Bug: two test brokers starting at once could be given the same port, and one died with "address already in use".
// The kernel may offer a port again as soon as its probe listener closes (PR 86, FreePort in 1b99451's branch).
// Property: however many stacks ask at once and however often, no port is handed out twice in one test process.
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
			if p <= 0 || p > 65535 {
				rt.Fatalf("port %d", p)
			}
			if _, dup := all.LoadOrStore(p, true); dup {
				rt.Fatalf("port %d handed out twice", p)
			}
		}
	})
}
