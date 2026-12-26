package desktops

import (
	"fmt"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Bug: a desktop that was up when the connection to the broker broke, or whose project was away when it was reported, was
// shown nowhere until it changed again.
// Property: once both are there, the broker knows of each desktop here how it is, and one that is asked for is there.
func TestTheBrokerKnowsTheDesktopsThatAreUp(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	ids := []string{"host:a", "host:b"}
	rapid.Check(t, func(rt *rapid.T) {
		rt.Repeat(map[string]func(*rapid.T){
			"boot":      func(rt *rapid.T) { w.set.Get(rapid.SampledFrom(ids).Draw(rt, "which"), "").Boot() },
			"close":     func(rt *rapid.T) { w.set.Get(rapid.SampledFrom(ids).Draw(rt, "which"), "").Close() },
			"lend":      func(rt *rapid.T) { w.set.Get(rapid.SampledFrom(ids).Draw(rt, "which"), "").Lend("r1") },
			"take back": func(rt *rapid.T) { w.set.Get(rapid.SampledFrom(ids).Draw(rt, "which"), "").Release("r1") },
			"lend many times": func(rt *rapid.T) {
				k := w.set.Get(rapid.SampledFrom(ids).Draw(rt, "which"), "")
				for i := range 40 {
					k.Lend(fmt.Sprintf("r%d", i))
				}
			},
			"drop":     func(*rapid.T) { w.drop(t) },
			"a moment": func(*rapid.T) { time.Sleep(5 * time.Millisecond) },
			"the project is away or back": func(rt *rapid.T) {
				w.mu.Lock()
				defer w.mu.Unlock()
				w.away = rapid.Bool().Draw(rt, "away")
			},
		})
		if rapid.Bool().Draw(rt, "drop at last") {
			w.drop(t)
		}
		w.mu.Lock()
		w.away = false
		w.mu.Unlock()
		for _, id := range ids {
			for end := time.Now().Add(30 * time.Second); ; time.Sleep(time.Millisecond) {
				w.mu.Lock()
				knows := w.knows[id]
				w.mu.Unlock()
				is := w.set.Get(id, "").is()
				if knows == is || knows == "" && is == "off/" {
					break
				}
				if time.Now().After(end) {
					rt.Fatalf("%s is %s, and the broker knows of %q", id, is, knows)
				}
			}
			if _, err := w.set.Get(id, "").Client(t.Context()); err != nil {
				rt.Fatalf("%s: %v", id, err)
			}
		}
	})
}
