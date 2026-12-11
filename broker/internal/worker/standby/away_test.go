package standby

import (
	"testing"
	"time"
)

func TestAwayTime(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	at := start.Add
	cases := []struct {
		name              string
		seen, before, now time.Time
		want              time.Duration
	}{
		{"seen since the start", at(10 * time.Second), at(-time.Hour), at(70 * time.Second), time.Minute},
		{"seen just now", at(70 * time.Second), at(-time.Hour), at(70 * time.Second), 0},
		{"seen before the last tick of the broker before", at(-90 * time.Second), at(-60 * time.Second), at(30 * time.Second), time.Minute},
		{"seen at the last tick", at(-time.Minute), at(-time.Minute), at(30 * time.Second), 30 * time.Second},
		{"seen after the last tick, while the broker was stopping", at(-50 * time.Second), at(-time.Minute), at(30 * time.Second), 30 * time.Second},
		{"seen before a start with no broker before", at(-time.Hour), time.Time{}, at(30 * time.Second), 30 * time.Second},
		{"never seen", time.Time{}, at(-time.Minute), at(30 * time.Second), 30 * time.Second},
		{"never seen, at the start", time.Time{}, time.Time{}, start, 0},
		{"seen at the start", start, at(-time.Minute), at(5 * time.Second), 5 * time.Second},
		{"seen after now (a clock that moved back)", at(time.Minute), at(-time.Minute), at(30 * time.Second), 0},
	}
	for _, c := range cases {
		if got := awayFor(c.seen, c.before, start, c.now); got != c.want {
			t.Errorf("%s: away %v, want %v", c.name, got, c.want)
		}
	}
}
