package backup

import (
	"testing"
	"time"
)

func TestDropBackup(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	week := 7 * 24 * time.Hour
	cases := []struct {
		name                 string
		deleted, read, known bool
		since                time.Time
		want                 bool
	}{
		{"deleted goes at once", true, true, true, now, true},
		{"in a place stays", false, true, true, now.Add(-30 * week), false},
		{"in no place for a week goes", false, true, false, now.Add(-week), true},
		{"in no place for a day stays", false, true, false, now.Add(-24 * time.Hour), false},
		{"places not read stays", false, false, false, now.Add(-30 * week), false},
		{"never seen gone stays", false, true, false, time.Time{}, false},
	}
	for _, c := range cases {
		if got := dropBackup(c.deleted, c.read, c.known, c.since, now, week); got != c.want {
			t.Errorf("%s: dropBackup = %v, want %v", c.name, got, c.want)
		}
	}
}
