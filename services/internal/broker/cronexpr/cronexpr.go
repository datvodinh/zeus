package cronexpr

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Trigger is one of: a 5-field cron expression, a fixed interval, or a single time.
type Trigger struct {
	Cron  string
	Every time.Duration
	At    time.Time
	Loc   *time.Location
}

// Parse builds a trigger. tz is an IANA zone ("" = UTC). every is like "15m" or "1h"; atMs is unix ms.
func Parse(cron, every string, atMs int64, tz string) (Trigger, error) {
	loc := time.UTC
	if tz != "" {
		l, err := time.LoadLocation(tz)
		if err != nil {
			return Trigger{}, fmt.Errorf("unknown time zone %q", tz)
		}
		loc = l
	}
	t := Trigger{Loc: loc}
	n := 0
	if strings.TrimSpace(cron) != "" {
		if _, err := parseCron(cron); err != nil {
			return Trigger{}, err
		}
		t.Cron = strings.TrimSpace(cron)
		n++
	}
	if strings.TrimSpace(every) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(every))
		if err != nil || d < time.Minute {
			return Trigger{}, errors.New("every is a duration of at least 1m, like 15m or 6h")
		}
		t.Every = d
		n++
	}
	if atMs > 0 {
		t.At = time.UnixMilli(atMs)
		n++
	}
	if n != 1 {
		return Trigger{}, errors.New("a schedule needs exactly one of cron, every or at")
	}
	return t, nil
}

// Next returns the first run strictly after `after`, or the zero time when there is none (a past "at").
// Cron times are wall-clock times in the trigger's zone: when daylight saving skips an hour, the run moves
// forward to the first minute that exists; when it repeats an hour, the run fires once.
func (t Trigger) Next(after time.Time) time.Time {
	switch {
	case t.Every > 0:
		return after.Add(t.Every).Truncate(time.Second)
	case !t.At.IsZero():
		if t.At.After(after) {
			return t.At
		}
		return time.Time{}
	}
	c, err := parseCron(t.Cron)
	if err != nil {
		return time.Time{}
	}
	return c.next(after, t.Loc)
}

// Label is the plain words for the trigger ("daily 8 AM", "every 15m", "Mondays 6:00 AM").
func (t Trigger) Label() string {
	switch {
	case t.Every > 0:
		return "every " + strings.TrimSuffix(strings.TrimSuffix(t.Every.String(), "0s"), "0m")
	case !t.At.IsZero():
		return "once " + t.At.In(t.Loc).Format("Jan 2, 3:04 PM")
	}
	f := strings.Fields(t.Cron)
	if len(f) != 5 {
		return t.Cron
	}
	min, hr, dom, mon, dow := f[0], f[1], f[2], f[3], f[4]
	m, merr := strconv.Atoi(min)
	if merr == nil && hr == "*" && dom == "*" && mon == "*" && dow == "*" {
		if m == 0 {
			return "hourly"
		}
		return fmt.Sprintf("hourly at :%02d", m)
	}
	h, herr := strconv.Atoi(hr)
	if herr != nil || merr != nil || dom != "*" || mon != "*" {
		return "cron " + t.Cron
	}
	clock := time.Date(2000, 1, 1, h, m, 0, 0, time.UTC).Format("3:04 PM")
	clock = strings.Replace(clock, ":00 ", " ", 1)
	switch dow {
	case "*":
		return "daily " + clock
	case "1-5":
		return "weekdays " + clock
	}
	if d, err := strconv.Atoi(dow); err == nil && d >= 0 && d <= 7 {
		return time.Weekday(d%7).String() + "s " + clock
	}
	return "cron " + t.Cron
}

type cron struct {
	min, hour, dom, mon, dow uint64
	domStar, dowStar         bool
}

func parseCron(s string) (cron, error) {
	f := strings.Fields(s)
	if len(f) != 5 {
		return cron{}, errors.New("cron has five fields: minute hour day month weekday")
	}
	var c cron
	var err error
	if c.min, err = field(f[0], 0, 59); err != nil {
		return cron{}, err
	}
	if c.hour, err = field(f[1], 0, 23); err != nil {
		return cron{}, err
	}
	if c.dom, err = field(f[2], 1, 31); err != nil {
		return cron{}, err
	}
	if c.mon, err = field(f[3], 1, 12); err != nil {
		return cron{}, err
	}
	if c.dow, err = field(f[4], 0, 7); err != nil {
		return cron{}, err
	}
	if c.dow&(1<<7) != 0 {
		c.dow |= 1
	}
	c.domStar, c.dowStar = f[2] == "*", f[4] == "*"
	return c, nil
}

func field(s string, lo, hi int) (uint64, error) {
	var bits uint64
	for _, part := range strings.Split(s, ",") {
		step := 1
		if i := strings.Index(part, "/"); i >= 0 {
			n, err := strconv.Atoi(part[i+1:])
			if err != nil || n <= 0 {
				return 0, fmt.Errorf("bad step in %q", s)
			}
			step, part = n, part[:i]
		}
		a, b := lo, hi
		if part != "*" {
			if i := strings.Index(part, "-"); i >= 0 {
				x, err1 := strconv.Atoi(part[:i])
				y, err2 := strconv.Atoi(part[i+1:])
				if err1 != nil || err2 != nil {
					return 0, fmt.Errorf("bad range in %q", s)
				}
				a, b = x, y
			} else {
				x, err := strconv.Atoi(part)
				if err != nil {
					return 0, fmt.Errorf("bad value in %q", s)
				}
				a, b = x, x
			}
		}
		if a < lo || b > hi || a > b {
			return 0, fmt.Errorf("%q is out of range %d-%d", s, lo, hi)
		}
		for v := a; v <= b; v += step {
			bits |= 1 << uint(v)
		}
	}
	return bits, nil
}

func (c cron) dayOK(day time.Time) bool {
	dom := c.dom&(1<<uint(day.Day())) != 0
	dow := c.dow&(1<<uint(day.Weekday())) != 0
	// Standard cron: when both day fields are restricted, either may match.
	if !c.domStar && !c.dowStar {
		return dom || dow
	}
	return dom && dow
}

// next walks calendar days, hours and minutes as wall-clock fields and builds the instant with time.Date in loc.
// A wall time that does not exist (spring forward) becomes the instant just after the gap, so the run moves
// forward; a repeated wall time (fall back) maps to its first instant, so the run fires once.
func (c cron) next(after time.Time, loc *time.Location) time.Time {
	w := after.In(loc)
	day := time.Date(w.Year(), w.Month(), w.Day(), 0, 0, 0, 0, time.UTC)
	end := day.AddDate(5, 0, 0)
	h, mi := w.Hour(), w.Minute()+1
	for day.Before(end) {
		if c.mon&(1<<uint(day.Month())) == 0 {
			day = time.Date(day.Year(), day.Month()+1, 1, 0, 0, 0, 0, time.UTC)
			h, mi = 0, 0
			continue
		}
		if c.dayOK(day) {
			for ; h < 24; h++ {
				if c.hour&(1<<uint(h)) != 0 {
					for ; mi < 60; mi++ {
						if c.min&(1<<uint(mi)) == 0 {
							continue
						}
						cand := time.Date(day.Year(), day.Month(), day.Day(), h, mi, 0, 0, loc)
						if cand.Hour() != h || cand.Minute() != mi {
							// In a spring-forward gap: shift by the jump so the run lands just after it.
							_, before := cand.Zone()
							_, later := cand.Add(3 * time.Hour).Zone()
							cand = cand.Add(time.Duration(later-before) * time.Second)
						}
						if cand.After(after) {
							return cand
						}
					}
				}
				mi = 0
			}
		}
		day = day.AddDate(0, 0, 1)
		h, mi = 0, 0
	}
	return time.Time{}
}
