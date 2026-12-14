package workspaces

import (
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Closing idle workspaces is new (project-host-resilience H10), not a fix; its rule is the one a bug in it would
// break. Property: whatever sessions and computers come and go, a workspace something is in is never idle, and one
// that nothing was in for the whole wait always is.
func TestNoWorkspaceClosesInUse(t *testing.T) {
	const after = 10 * time.Minute
	rapid.Check(t, func(rt *rapid.T) {
		u := newUses()
		in := map[string]int{}
		left := map[string]time.Time{}
		now := time.Unix(0, 0)
		ids := []string{"w_a", "w_b", "w_c"}
		for i := range rapid.IntRange(1, 60).Draw(rt, "steps") {
			id := rapid.SampledFrom(ids).Draw(rt, "workspace")
			switch rapid.IntRange(0, 3).Draw(rt, "what") {
			case 0:
				u.take(id)
				in[id]++
			case 1:
				if in[id] > 0 {
					u.give(id, now)
					if in[id]--; in[id] == 0 {
						left[id] = now
					}
				}
			case 2:
				u.touch(id, now)
				if in[id] == 0 {
					left[id] = now
				}
			default:
				now = now.Add(time.Duration(rapid.IntRange(0, 15).Draw(rt, "minutes")) * time.Minute)
			}
			idle := u.idle(now, after)
			for _, id := range ids {
				want := in[id] == 0 && !left[id].IsZero() && now.Sub(left[id]) >= after
				if got := slices.Contains(idle, id); got != want {
					rt.Fatalf("step %d: %s idle %v, want %v (%d in it, last left %s ago)", i, id, got, want, in[id], now.Sub(left[id]))
				}
			}
			if id := rapid.SampledFrom(append(idle, "")).Draw(rt, "closed"); id != "" {
				u.forget(id)
				delete(left, id)
			}
		}
	})
}
