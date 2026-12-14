package hardware

import (
	"testing"

	"pgregory.net/rapid"
)

// Property: whatever two readings the system gives, the processor load is a share in 0..1 or -1 ("not known"), so a
// meter never draws past its ends.
func TestBusyShareIsAShareOrUnknownWhateverTheReadings(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		times := func(label string) cpuTimes {
			return cpuTimes{
				idle:   rapid.Uint64().Draw(t, label+" idle"),
				kernel: rapid.Uint64().Draw(t, label+" kernel"),
				user:   rapid.Uint64().Draw(t, label+" user"),
			}
		}
		v := busyShare(times("prev"), times("now"), rapid.Bool().Draw(t, "ok"))
		if v != -1 && (v < 0 || v > 1) {
			t.Fatalf("busyShare = %v, want 0..1 or -1", v)
		}
	})
}
