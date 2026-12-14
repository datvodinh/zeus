package media

import (
	"testing"
	"time"

	"pgregory.net/rapid"
)

// TestKeyframeAsksAreLimited: whatever viewers join, lose packets or wait, the computer is asked for a keyframe at
// most once a second, and a wish is never lost: an ask goes out within a second of it unless a keyframe came first.
func TestKeyframeAsksAreLimited(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		var a asks
		start := time.Unix(1_700_000_000, 0)
		now := start
		var sent []time.Time
		var owed time.Time // the earliest wish not yet answered by an ask or a keyframe
		n := rapid.IntRange(1, 200).Draw(t, "steps")
		for range n {
			now = now.Add(time.Duration(rapid.IntRange(0, 1500).Draw(t, "ms")) * time.Millisecond)
			if due := a.due(); !due.IsZero() && !now.Before(due) {
				if a.tick(due) {
					sent = append(sent, due)
					owed = time.Time{}
				}
			}
			switch rapid.IntRange(0, 2).Draw(t, "event") {
			case 0:
				if owed.IsZero() {
					owed = now
				}
				if a.want(now) {
					sent = append(sent, now)
					owed = time.Time{}
				}
			case 1:
				a.keyframe()
				owed = time.Time{}
			}
			if !owed.IsZero() && now.Sub(owed) > time.Second {
				t.Fatalf("a wish at %v still unanswered at %v", owed.Sub(start), now.Sub(start))
			}
		}
		for i := 1; i < len(sent); i++ {
			if gap := sent[i].Sub(sent[i-1]); gap < time.Second {
				t.Fatalf("asks %v apart at %v", gap, sent[i].Sub(start))
			}
		}
	})
}
