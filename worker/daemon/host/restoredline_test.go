package host

import (
	"testing"
	"time"
)

func TestABackupsTimeReadsAsTheBackupPageWritesIt(t *testing.T) {
	t.Parallel()
	at := func(s string, loc *time.Location) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	cases := []struct{ name, made, now, want string }{
		{"earlier today", "2026-05-10 09:05", "2026-05-10 18:00", "09:05"},
		{"the same minute", "2026-05-10 09:05", "2026-05-10 09:05", "09:05"},
		{"a clock that runs behind the broker's", "2026-05-11 00:10", "2026-05-10 23:50", "00:10"},
		{"yesterday", "2026-05-09 15:00", "2026-05-10 08:00", "Yesterday 15:00"},
		{"a minute before midnight, a minute after", "2026-05-09 23:59", "2026-05-10 00:01", "Yesterday 23:59"},
		{"two days ago", "2026-05-08 15:00", "2026-05-10 08:00", "8 May 15:00"},
		{"the first day of the year, from its second", "2026-01-01 07:30", "2026-01-02 07:30", "Yesterday 07:30"},
		{"last year, the day before", "2025-12-31 22:00", "2026-01-01 01:00", "Yesterday 22:00"},
		{"last year", "2025-12-30 22:00", "2026-01-01 01:00", "30 Dec 2025 22:00"},
		{"long ago", "2019-02-03 04:05", "2026-01-01 01:00", "3 Feb 2019 04:05"},
	}
	for _, c := range cases {
		if got := backupTime(at(c.made, time.UTC), at(c.now, time.UTC)); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestADayThatIsAnHourShortStillCountsAsYesterday(t *testing.T) {
	t.Parallel()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("this computer has no time zone data:", err)
	}
	// The clocks went forward on 8 March 2026: that day has 23 hours.
	made := time.Date(2026, 3, 8, 1, 30, 0, 0, loc)
	now := time.Date(2026, 3, 9, 12, 0, 0, 0, loc)
	if got := backupTime(made, now); got != "Yesterday 01:30" {
		t.Fatalf("%q, want Yesterday 01:30", got)
	}
	if got := backupTime(time.Date(2026, 3, 7, 1, 30, 0, 0, loc), now); got != "7 Mar 01:30" {
		t.Fatalf("%q, want 7 Mar 01:30", got)
	}
}
