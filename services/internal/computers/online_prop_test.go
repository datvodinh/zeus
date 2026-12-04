package computers

import (
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Bug: a computer that came back and left again had its runs moved by the first leaving's timer, after less than
// the waiting time (PR 127). The fix asks how long the computer has been away without a break.
// Property: for any run of sessions connecting and ending (the current one or an older one) and any waits, a
// computer is away exactly when its current session ended, the time away counts from that ending, and an older
// session ending changes nothing.
func TestAwayCountsFromTheLastLeaving(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		now := time.Unix(1_800_000_000, 0)
		o := NewOnline()
		o.now = func() time.Time { return now }
		var cur *Machine
		var old []*Machine
		var leftAt time.Time
		away := false
		for range rapid.IntRange(0, 50).Draw(t, "steps") {
			switch rapid.SampledFrom([]string{"connect", "end", "end old", "wait"}).Draw(t, "step") {
			case "connect":
				if cur != nil {
					old = append(old, cur)
				}
				cur = NewMachine("m", "m", nil)
				o.Add(cur)
				away = false
			case "end":
				if cur == nil {
					continue
				}
				if !o.Remove(cur) {
					t.Fatal("the current session ending was refused")
				}
				old, cur = append(old, cur), nil
				away, leftAt = true, now
			case "end old":
				if len(old) == 0 {
					continue
				}
				if o.Remove(rapid.SampledFrom(old).Draw(t, "old session")) {
					t.Fatal("an older session ending was taken as the computer leaving")
				}
			case "wait":
				now = now.Add(time.Duration(rapid.IntRange(1, 600).Draw(t, "seconds")) * time.Second)
			}
			d, ok := o.AwayFor("m")
			if ok != away || (ok && d != now.Sub(leftAt)) {
				t.Fatalf("away %v for %v, want %v for %v", ok, d, away, now.Sub(leftAt))
			}
		}
	})
}
