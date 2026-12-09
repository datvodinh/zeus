package memory

import (
	"testing"
	"time"
)

func TestParseWhenReadsATimeADateAndTimeOrADate(t *testing.T) {
	t.Parallel()
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Skip("no time zone data")
	}
	cases := []struct {
		in   string
		want time.Time
	}{
		{"2026-11-27T09:00:00Z", time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)},
		{"2026-11-27T09:00:00-05:00", time.Date(2026, 11, 27, 14, 0, 0, 0, time.UTC)},
		{"2026-11-27 09:00", time.Date(2026, 11, 27, 9, 0, 0, 0, paris)},
		{"2026-11-27T09:00", time.Date(2026, 11, 27, 9, 0, 0, 0, paris)},
		{"2026-11-27", time.Date(2026, 11, 27, 0, 0, 0, 0, paris)},
		{"2026-07-01 09:00", time.Date(2026, 7, 1, 7, 0, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		got, err := parseWhen(c.in, paris)
		if err != nil || !got.Equal(c.want) {
			t.Errorf("parseWhen(%q) = %v, %v, want %v", c.in, got, err, c.want)
		}
	}
}

func TestParseWhenRefusesWhatIsNotATime(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "tomorrow", "2026-13-01", "2026-02-30", "27/11/2026", "2026-11-27 9am", "2026-11-27 09:00:00", "2026-11-27T09:00:00", " 2026-11-27"} {
		got, err := parseWhen(in, time.UTC)
		if err == nil || !got.IsZero() {
			t.Errorf("parseWhen(%q) = %v, %v, want an error", in, got, err)
		}
	}
}
