package agent

import (
	"testing"

	"pgregory.net/rapid"
)

// Whatever happens on the way, the project side gets every line, in order, and hears that a stay is over only after its
// last one. That side can also come back from a copy that is older.
func TestTheProjectSideGetsEveryLine(t *testing.T) {
	few := rapid.IntRange(1, 5)
	lines := rapid.OneOf(few, few, few, rapid.IntRange(window-1, window+1))
	rapid.Check(t, func(t *rapid.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		var has uint64
		online := false
		arrives := func() {
			p := b.way[0]
			b.way = b.way[1:]
			for _, l := range p.lines {
				if p.after <= has && l.N == has+1 {
					has++
				}
			}
			b.must(b.a.Stored(has))
		}
		connects := func() {
			b.way, online = nil, true
			b.must(b.a.Online())
			b.must(b.a.Stored(has))
		}
		t.Repeat(map[string]func(t *rapid.T){
			"lines": func(t *rapid.T) {
				for range lines.Draw(t, "lines") {
					b.must(b.a.Say(says("m:1", "hm").Event))
				}
			},
			"some arrive": func(t *rapid.T) {
				if !online || len(b.way) == 0 {
					t.Skip("none is on its way")
				}
				arrives()
			},
			"the connection drops": func(*rapid.T) { online = false }, // which the agent hears of only when it is there again
			"it is there again": func(*rapid.T) { connects() },
			"an older copy": func(t *rapid.T) {
				has = rapid.Uint64Range(0, has).Draw(t, "has")
				connects()
			},
			"another daemon": func(*rapid.T) {
				b.load()
				b.must(b.a.Lost("", "there was no box"))
				b.way, online = nil, false
			},
			"": func(t *rapid.T) {
				on := 0
				for _, p := range b.way {
					on += len(p.lines)
				}
				if on > 2*window {
					t.Fatalf("%d lines are on their way", on)
				}
				if b.left > 0 {
					t.Fatal("the stay is said to be over")
				}
			},
		})
		b.must(b.a.Over("paused"))
		if !online {
			connects()
		}
		for len(b.way) > 0 {
			if b.left > 0 {
				t.Fatalf("the stay is said to be over, and the project side has %d of %d lines", has, b.a.s.N)
			}
			arrives()
		}
		if has != b.a.s.N || b.left == 0 {
			t.Fatalf("the project side has %d of %d lines, and was told %d times that the stay is over", has, b.a.s.N, b.left)
		}
	})
}
