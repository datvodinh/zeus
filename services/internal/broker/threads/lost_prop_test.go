package threads

import (
	"testing"

	"pgregory.net/rapid"
)

// Bug: a daemon that died and came back before its runs would have moved no longer had them, and nothing ended
// them: the thread stayed "working" forever (PR 127). The fix ends a run that heartbeats stop listing.
// Property: for any run of heartbeats, a run is reported lost exactly at the heartbeat that makes lostAfter in a
// row without it, never while a heartbeat lists it, and one absence is reported once.
func TestRunIsLostAfterHeartbeatsInARowWithoutIt(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		missing := map[string]int{}
		streak := map[string]int{}
		beats := rapid.SliceOfN(rapid.SliceOfN(rapid.Bool(), 3, 3), 0, 40).Draw(t, "absent per heartbeat, per run")
		for i, beat := range beats {
			for r, absent := range beat {
				run := string(rune('a' + r))
				lost := missed(missing, run, absent)
				if absent {
					streak[run]++
				} else {
					streak[run] = 0
				}
				want := streak[run] == lostAfter
				if want {
					streak[run] = 0
				}
				if lost != want {
					t.Fatalf("heartbeat %d, run %s: lost = %v, want %v", i, run, lost, want)
				}
			}
		}
	})
}
