package cronexpr

import (
	"strings"
	"testing"
	"time"
)

func TestParseAcceptsExactlyOneTrigger(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC).UnixMilli()
	cases := []struct {
		name, cron, every string
		at                int64
		wantErr           string
	}{
		{name: "cron only", cron: "0 8 * * *"},
		{name: "every only", every: "15m"},
		{name: "at only", at: at},
		{name: "none", wantErr: "exactly one"},
		{name: "blank cron and every", cron: "  ", every: "\t", wantErr: "exactly one"},
		{name: "cron and every", cron: "0 8 * * *", every: "15m", wantErr: "exactly one"},
		{name: "cron and at", cron: "0 8 * * *", at: at, wantErr: "exactly one"},
		{name: "every and at", every: "1h", at: at, wantErr: "exactly one"},
		{name: "negative at is no trigger", at: -5, wantErr: "exactly one"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := Parse(c.cron, c.every, c.at, "")
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("Parse: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("Parse error = %v, want one containing %q", err, c.wantErr)
			}
		})
	}
}

func TestParseTrimsAndKeepsTheTrigger(t *testing.T) {
	t.Parallel()
	tr, err := Parse("  0 8 * * 1-5 ", "", 0, "Asia/Tokyo")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if tr.Cron != "0 8 * * 1-5" {
		t.Errorf("Cron = %q, want it trimmed", tr.Cron)
	}
	if tr.Loc.String() != "Asia/Tokyo" {
		t.Errorf("Loc = %v, want Asia/Tokyo", tr.Loc)
	}
	tr, err = Parse("", " 90m ", 0, "")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if tr.Every != 90*time.Minute || tr.Loc != time.UTC {
		t.Errorf("trigger = %+v, want every 90m in UTC", tr)
	}
	tr, err = Parse("", "", 1767225600000, "")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !tr.At.Equal(time.UnixMilli(1767225600000)) {
		t.Errorf("At = %v", tr.At)
	}
}

func TestParseRefusesAnUnknownTimeZone(t *testing.T) {
	t.Parallel()
	_, err := Parse("0 8 * * *", "", 0, "Mars/Olympus")
	if err == nil || !strings.Contains(err.Error(), "unknown time zone") {
		t.Fatalf("Parse error = %v, want unknown time zone", err)
	}
}

func TestParseRefusesABadInterval(t *testing.T) {
	t.Parallel()
	for _, every := range []string{"30s", "59s", "0m", "-5m", "soon", "15", "1d"} {
		if _, err := Parse("", every, 0, ""); err == nil || !strings.Contains(err.Error(), "at least 1m") {
			t.Errorf("Parse(every=%q) error = %v, want the at-least-1m refusal", every, err)
		}
	}
	if _, err := Parse("", "1m", 0, ""); err != nil {
		t.Errorf("Parse(every=1m): %v", err)
	}
}

func TestParseRefusesMalformedCron(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"0 8 * *":                      "five fields",
		"0 8 * * * *":                  "five fields",
		"60 * * * *":                   "out of range",
		"* 24 * * *":                   "out of range",
		"* * 0 * *":                    "out of range",
		"* * 32 * *":                   "out of range",
		"* * * 0 *":                    "out of range",
		"* * * 13 *":                   "out of range",
		"* * * * 8":                    "out of range",
		"30-10 * * * *":                "out of range",
		"*/0 * * * *":                  "bad step",
		"*/-1 * * * *":                 "bad step",
		"*/x * * * *":                  "bad step",
		"a * * * *":                    "bad value",
		"1,,2 * * * *":                 "bad value",
		", * * * *":                    "bad value",
		"1-b * * * *":                  "bad range",
		"-5 * * * *":                   "bad range",
		"5- * * * *":                   "bad range",
		"99999999999999999999 * * * *": "bad value",
		"mon * * * *":                  "bad value",
	}
	for expr, want := range cases {
		if _, err := Parse(expr, "", 0, ""); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Parse(%q) error = %v, want one containing %q", expr, err, want)
		}
	}
	long := strings.Repeat("1,", 100000) + "1 * * * *"
	if _, err := Parse(long, "", 0, ""); err != nil {
		t.Errorf("a very long list of valid minutes was refused: %v", err)
	}
	if _, err := Parse(strings.Repeat("* ", 100000), "", 0, ""); err == nil {
		t.Error("100000 fields were accepted")
	}
}

func mustCron(t *testing.T, expr, tz string) Trigger {
	t.Helper()
	tr, err := Parse(expr, "", 0, tz)
	if err != nil {
		t.Fatalf("Parse(%q): %v", expr, err)
	}
	return tr
}

func TestNextCron(t *testing.T) {
	t.Parallel()
	utc := func(y int, mo time.Month, d, h, mi int) time.Time { return time.Date(y, mo, d, h, mi, 0, 0, time.UTC) }
	cases := []struct {
		name, expr  string
		after, want time.Time
	}{
		{"every minute is the next minute", "* * * * *", utc(2026, 1, 1, 10, 0), utc(2026, 1, 1, 10, 1)},
		{"strictly after an exact match", "0 8 * * *", utc(2026, 1, 1, 8, 0), utc(2026, 1, 2, 8, 0)},
		{"later the same day", "30 14 * * *", utc(2026, 1, 1, 8, 0), utc(2026, 1, 1, 14, 30)},
		{"step over minutes", "*/15 * * * *", utc(2026, 1, 1, 10, 16), utc(2026, 1, 1, 10, 30)},
		{"list of hours", "0 6,18 * * *", utc(2026, 1, 1, 7, 0), utc(2026, 1, 1, 18, 0)},
		{"range with step", "0 9-17/4 * * *", utc(2026, 1, 1, 13, 0), utc(2026, 1, 1, 17, 0)},
		{"weekday range skips the weekend", "0 9 * * 1-5", utc(2026, 1, 2, 10, 0), utc(2026, 1, 5, 9, 0)},
		{"7 is Sunday", "0 9 * * 7", utc(2026, 1, 1, 0, 0), utc(2026, 1, 4, 9, 0)},
		{"0 is Sunday", "0 9 * * 0", utc(2026, 1, 1, 0, 0), utc(2026, 1, 4, 9, 0)},
		{"month rolls over the year", "0 0 1 1 *", utc(2026, 1, 1, 0, 0), utc(2027, 1, 1, 0, 0)},
		{"day 31 skips short months", "0 0 31 * *", utc(2026, 1, 31, 0, 0), utc(2026, 3, 31, 0, 0)},
		{"29 February waits for a leap year", "0 0 29 2 *", utc(2026, 1, 1, 0, 0), utc(2028, 2, 29, 0, 0)},
		{"both day fields restricted: either matches", "0 0 15 * 1", utc(2026, 1, 1, 0, 0), utc(2026, 1, 5, 0, 0)},
		{"both day fields restricted: the date matches too", "0 0 15 * 1", utc(2026, 1, 12, 0, 0), utc(2026, 1, 15, 0, 0)},
		{"seconds in after do not skip the next minute", "* * * * *", time.Date(2026, 1, 1, 10, 0, 59, 0, time.UTC), utc(2026, 1, 1, 10, 1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := mustCron(t, c.expr, "").Next(c.after)
			if !got.Equal(c.want) {
				t.Fatalf("Next(%v) = %v, want %v", c.after, got, c.want)
			}
		})
	}
}

func TestNextCronThatNeverComesIsZero(t *testing.T) {
	t.Parallel()
	if got := mustCron(t, "0 0 31 2 *", "").Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); !got.IsZero() {
		t.Fatalf("31 February ran at %v", got)
	}
	if got := (Trigger{Cron: "not a cron", Loc: time.UTC}).Next(time.Now()); !got.IsZero() {
		t.Fatalf("a malformed trigger ran at %v", got)
	}
}

func TestNextCronUsesTheZonesWallClock(t *testing.T) {
	t.Parallel()
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Skip("no zone data")
	}
	got := mustCron(t, "0 8 * * *", "Asia/Tokyo").Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	want := time.Date(2026, 1, 2, 8, 0, 0, 0, tokyo)
	if !got.Equal(want) {
		t.Fatalf("Next = %v, want %v", got, want)
	}
}

func TestNextCronAcrossDaylightSaving(t *testing.T) {
	t.Parallel()
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no zone data")
	}
	// 2026-03-08 02:30 does not exist in New York: the run moves to 03:30 that day.
	got := mustCron(t, "30 2 * * *", "America/New_York").Next(time.Date(2026, 3, 8, 0, 0, 0, 0, ny))
	if want := time.Date(2026, 3, 8, 3, 30, 0, 0, ny); !got.Equal(want) {
		t.Errorf("spring forward: Next = %v, want %v", got, want)
	}
	// 2026-11-01 01:30 happens twice: the run fires at the first and not again that day.
	first := mustCron(t, "30 1 * * *", "America/New_York").Next(time.Date(2026, 11, 1, 0, 0, 0, 0, ny))
	if want := time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC); !first.Equal(want) {
		t.Errorf("fall back: Next = %v, want %v", first.UTC(), want)
	}
	second := mustCron(t, "30 1 * * *", "America/New_York").Next(first)
	if want := time.Date(2026, 11, 2, 1, 30, 0, 0, ny); !second.Equal(want) {
		t.Errorf("fall back: the run after = %v, want %v", second, want)
	}
}

func TestNextEveryAddsTheIntervalAndDropsFractions(t *testing.T) {
	t.Parallel()
	after := time.Date(2026, 1, 1, 10, 0, 0, 750_000_000, time.UTC)
	got := Trigger{Every: 15 * time.Minute, Loc: time.UTC}.Next(after)
	if want := time.Date(2026, 1, 1, 10, 15, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("Next = %v, want %v", got, want)
	}
}

func TestNextAtRunsOnceAndOnlyInTheFuture(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	tr := Trigger{At: at, Loc: time.UTC}
	if got := tr.Next(at.Add(-time.Minute)); !got.Equal(at) {
		t.Errorf("before the time: Next = %v, want %v", got, at)
	}
	if got := tr.Next(at); !got.IsZero() {
		t.Errorf("at the time: Next = %v, want none", got)
	}
	if got := tr.Next(at.Add(time.Hour)); !got.IsZero() {
		t.Errorf("after the time: Next = %v, want none", got)
	}
}

func TestLabel(t *testing.T) {
	t.Parallel()
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Skip("no zone data")
	}
	cases := []struct {
		tr   Trigger
		want string
	}{
		{Trigger{Every: 15 * time.Minute}, "Every 15m"},
		{Trigger{Every: time.Hour}, "Every 1h"},
		{Trigger{Every: 6 * time.Hour}, "Every 6h"},
		{Trigger{Every: 10 * time.Hour}, "Every 10h"},
		{Trigger{Every: 45 * time.Minute}, "Every 45m"},
		{Trigger{At: time.Date(2026, 3, 9, 0, 5, 0, 0, time.UTC), Loc: tokyo}, "Once Mar 9, 09:05"},
		{Trigger{Cron: "0 * * * *"}, "Every hour"},
		{Trigger{Cron: "5 * * * *"}, "Every hour at :05"},
		{Trigger{Cron: "0 8 * * *"}, "Every day 08:00"},
		{Trigger{Cron: "30 17 * * 1-5"}, "Weekdays 17:30"},
		{Trigger{Cron: "0 6 * * 1"}, "Mondays 06:00"},
		{Trigger{Cron: "0 6 * * 0"}, "Sundays 06:00"},
		{Trigger{Cron: "0 6 * * 7"}, "Sundays 06:00"},
		{Trigger{Cron: "0 6 * * 1,3"}, "Cron 0 6 * * 1,3"},
		{Trigger{Cron: "0 6 1 * *"}, "Cron 0 6 1 * *"},
		{Trigger{Cron: "*/15 * * * *"}, "Cron */15 * * * *"},
		{Trigger{Cron: "0 6 * 2 *"}, "Cron 0 6 * 2 *"},
		{Trigger{Cron: "not five fields"}, "not five fields"},
	}
	for _, c := range cases {
		if got := c.tr.Label(); got != c.want {
			t.Errorf("Label(%+v) = %q, want %q", c.tr, got, c.want)
		}
	}
}
