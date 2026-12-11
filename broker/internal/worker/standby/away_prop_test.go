package standby

import (
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Bug: the time away was in memory, so a broker restart started every standby's wait again (H2).
// Property: whatever brokers start and stop after a computer was last heard, the time away is never less than the
// time a broker ran since then, nor more than the time since then.
func TestARestartNeverStartsTheWaitAgain(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		base := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
		sec := func(label string, lo, hi int) time.Duration {
			return time.Duration(rapid.IntRange(lo, hi).Draw(rt, label)) * time.Second
		}
		// Brokers run one after another, each from its start to its last tick, with time down between.
		type life struct{ start, end time.Time }
		var lives []life
		at := base
		for range rapid.IntRange(1, 5).Draw(rt, "brokers") {
			at = at.Add(sec("down", 0, 600))
			start := at
			at = at.Add(sec("up", 0, 600))
			lives = append(lives, life{start, at})
		}
		last := lives[len(lives)-1]
		now := last.end
		// The computer was last heard while some broker ran.
		heard := lives[rapid.IntRange(0, len(lives)-1).Draw(rt, "heard in")]
		seen := heard.start.Add(time.Duration(rapid.Float64Range(0, 1).Draw(rt, "heard at") * float64(heard.end.Sub(heard.start))))
		var before time.Time
		if len(lives) > 1 {
			before = lives[len(lives)-2].end
		}

		var up time.Duration
		for _, l := range lives {
			if l.end.After(seen) {
				up += l.end.Sub(maxTime(l.start, seen))
			}
		}
		away := awayFor(seen, before, last.start, now)
		if away < up || away > now.Sub(seen) {
			rt.Fatalf("away %v; a broker ran %v of the %v since it was heard", away, up, now.Sub(seen))
		}
	})
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
