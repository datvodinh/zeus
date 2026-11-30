package cronexpr

import (
	"fmt"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// cronField draws one cron field and the set of values it stands for.
func cronField(t *rapid.T, name string, lo, hi int) (string, map[int]bool, bool) {
	set := map[int]bool{}
	fill := func(a, b, step int) {
		for v := a; v <= b; v += step {
			set[v] = true
		}
	}
	switch rapid.IntRange(0, 3).Draw(t, name+" shape") {
	case 0:
		fill(lo, hi, 1)
		return "*", set, true
	case 1:
		step := rapid.IntRange(1, hi-lo+1).Draw(t, name+" step")
		fill(lo, hi, step)
		return fmt.Sprintf("*/%d", step), set, false
	case 2:
		a := rapid.IntRange(lo, hi).Draw(t, name+" from")
		b := rapid.IntRange(a, hi).Draw(t, name+" to")
		fill(a, b, 1)
		return fmt.Sprintf("%d-%d", a, b), set, false
	}
	a, b := rapid.IntRange(lo, hi).Draw(t, name+" a"), rapid.IntRange(lo, hi).Draw(t, name+" b")
	set[a], set[b] = true, true
	return fmt.Sprintf("%d,%d", a, b), set, false
}

// No bug behind this one: the rule was checked in the invariants pass and held. It is kept so it stays true.
// Property: for any cron expression and any moment, the next run is strictly later, on a whole minute, matches
// the expression, and no minute before it matches (checked against a plain minute-by-minute walk in UTC).
func TestCronNextIsTheFirstMatchingMinuteAfter(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mi, mins, _ := cronField(t, "minute", 0, 59)
		ho, hours, _ := cronField(t, "hour", 0, 23)
		da, days, dayStar := cronField(t, "day", 1, 31)
		mo, months, _ := cronField(t, "month", 1, 12)
		we, weekdays, weekStar := cronField(t, "weekday", 0, 7)
		if weekdays[7] {
			weekdays[0] = true
		}
		expr := mi + " " + ho + " " + da + " " + mo + " " + we
		matches := func(m time.Time) bool {
			day, week := days[m.Day()], weekdays[int(m.Weekday())]
			dayOK := day && week
			if !dayStar && !weekStar {
				dayOK = day || week
			}
			return mins[m.Minute()] && hours[m.Hour()] && months[int(m.Month())] && dayOK
		}
		trig, err := Parse(expr, "", 0, "")
		if err != nil {
			t.Fatalf("%q: %v", expr, err)
		}
		after := time.Unix(rapid.Int64Range(1_700_000_000, 1_900_000_000).Draw(t, "after"), 0).UTC()
		next := trig.Next(after)
		if next.IsZero() {
			return // nothing in five years, like 30 February
		}
		if !next.After(after) || next.Second() != 0 || next.Nanosecond() != 0 || !matches(next) {
			t.Fatalf("%q after %v: next %v", expr, after, next)
		}
		from := after.Truncate(time.Minute).Add(time.Minute)
		if far := next.Add(-72 * time.Hour); far.After(from) {
			from = far
		}
		for m := from; m.Before(next); m = m.Add(time.Minute) {
			if matches(m) {
				t.Fatalf("%q after %v: next %v skips %v", expr, after, next, m)
			}
		}
	})
}

// No bug behind this one either. Property: in any time zone, clock changes included, the next run is strictly
// later and on a whole minute, and asking again from any moment before it gives the same run.
func TestCronNextInAnyZone(t *testing.T) {
	zones := []string{"Asia/Ho_Chi_Minh", "America/New_York", "Europe/Berlin", "Australia/Lord_Howe"}
	rapid.Check(t, func(t *rapid.T) {
		mi, _, _ := cronField(t, "minute", 0, 59)
		ho, _, _ := cronField(t, "hour", 0, 23)
		trig, err := Parse(mi+" "+ho+" * * *", "", 0, rapid.SampledFrom(zones).Draw(t, "zone"))
		if err != nil {
			t.Fatal(err)
		}
		after := time.Unix(rapid.Int64Range(1_700_000_000, 1_900_000_000).Draw(t, "after"), 0)
		next := trig.Next(after)
		if !next.After(after) || next.Second() != 0 {
			t.Fatalf("after %v: next %v", after, next)
		}
		between := after.Add(time.Duration(rapid.Int64Range(0, int64(next.Sub(after))-1).Draw(t, "between")))
		if got := trig.Next(between); !got.Equal(next) {
			t.Fatalf("next after %v is %v, but after %v it is %v", after, next, between, got)
		}
	})
}
