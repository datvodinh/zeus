package snapshots

import (
	"testing"
	"time"
)

func TestTheIdleAndLockRules(t *testing.T) {
	t.Parallel()
	s := time.Second
	for _, c := range []struct {
		name      string
		sinceLast time.Duration
		have      bool
		in        Reading
		want      bool
	}{
		{"the first picture of a used screen", 0, false, Reading{SinceInput: 3 * s}, true},
		{"too soon after the last", 29 * s, true, Reading{SinceInput: 3 * s}, false},
		{"due exactly", 30 * s, true, Reading{SinceInput: 3 * s}, true},
		{"due long ago", 10 * time.Minute, true, Reading{SinceInput: 3 * s}, true},
		{"input just now", 31 * s, true, Reading{}, true},
		{"input at the edge of use", 31 * s, true, Reading{SinceInput: 2 * time.Minute}, true},
		{"input just past the edge", 31 * s, true, Reading{SinceInput: 2*time.Minute + s}, false},
		{"left alone", time.Hour, true, Reading{SinceInput: time.Hour}, false},
		{"locked while in use", 31 * s, true, Reading{SinceInput: s, Locked: true}, false},
		{"locked, never a first picture", 0, false, Reading{Locked: true}, false},
		{"a clock that moved", 31 * s, true, Reading{SinceInput: -s}, false},
	} {
		if got := Default.Take(c.sinceLast, c.have, c.in); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
