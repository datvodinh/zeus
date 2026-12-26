package schedules

import (
	"fmt"
	"testing"
	"time"

	"example.com/app/project/cronexpr"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestCatchupReadsTheModeAndItsWindow(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in     string
		mode   string
		window time.Duration
	}{
		{"none", "none", time.Minute},
		{"none:6h", "none", time.Minute},
		{"latest:1h", "latest", time.Hour + time.Minute},
		{"latest:30m", "latest", 31 * time.Minute},
		{"all:2h", "all", 2*time.Hour + time.Minute},
		{"all", "all", time.Hour + time.Minute},
		{"", "latest", time.Hour + time.Minute},
		{"latest:soon", "latest", time.Hour + time.Minute},
		{"sometimes:5m", "latest", 6 * time.Minute},
		{"latest:1h:extra", "latest", time.Hour + time.Minute},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			t.Parallel()
			mode, window := catchup(c.in)
			if mode != c.mode || window != c.window {
				t.Errorf("catchup(%q) = %s %s, want %s %s", c.in, mode, window, c.mode, c.window)
			}
		})
	}
}

func TestLatestWithinIsTheLastMissedTimeStillInTheWindow(t *testing.T) {
	t.Parallel()
	trig, err := cronexpr.Parse("", "1h", 0, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		now    time.Time
		window time.Duration
		want   time.Time
	}{
		{"five hours late", from.Add(5*time.Hour + 20*time.Minute), time.Hour, from.Add(5 * time.Hour)},
		{"exactly on a fire time", from.Add(3 * time.Hour), time.Hour, from.Add(3 * time.Hour)},
		{"the last one fell out of the window", from.Add(5*time.Hour + 20*time.Minute), 10 * time.Minute, time.Time{}},
		{"nothing fired since", from.Add(30 * time.Minute), time.Hour, time.Time{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := latestWithin(trig, from, c.now, c.window); !got.Equal(c.want) {
				t.Errorf("latestWithin = %v, want %v", got, c.want)
			}
		})
	}
}

func TestARunOnTheHourWaitsALittleAndAlwaysAsLong(t *testing.T) {
	t.Parallel()
	hour := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	daily := func(id string) *pb.Schedule { return &pb.Schedule{Id: id, Cron: "0 8 * * *"} }
	s := New(Config{Jitter: time.Minute}, nil, nil, nil, newHost(), nil, quiet())
	waits := map[time.Duration]bool{}
	for i := range 50 {
		id := fmt.Sprintf("sch_%d", i)
		d := s.spread(daily(id), hour)
		if d < 0 || d >= time.Minute || d != s.spread(daily(id), hour) {
			t.Errorf("%s waits %v, and then %v", id, d, s.spread(daily(id), hour))
		}
		waits[d] = true
	}
	if len(waits) < 40 {
		t.Errorf("50 schedules begin at %d times", len(waits))
	}
	for name, d := range map[string]time.Duration{
		"off the hour": s.spread(daily("sch_1"), hour.Add(time.Minute)),
		"every hour":   s.spread(&pb.Schedule{Id: "sch_1", Every: "1h"}, hour),
		"no jitter":    newService(newHost()).spread(daily("sch_1"), hour),
	} {
		if d != 0 {
			t.Errorf("%s: it waits %v", name, d)
		}
	}
}

func TestTheChatHearsOfARunAsTheSettingSays(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, notify, state string
		exit                int32
		want                string
	}{
		{"default says nothing on success", "", "succeeded", 0, ""},
		{"on_failure says nothing on success", "on_failure", "succeeded", 0, ""},
		{"on_failure with an exit code", "on_failure", "failed", 3, "Nightly failed (exit 3)."},
		{"on_failure without an exit code", "on_failure", "failed", 0, "Nightly failed."},
		{"a time-out names the limit", "on_failure", "timed_out", 124, "Nightly timed out after 90s."},
		{"always says it finished", "always", "succeeded", 0, "Nightly finished."},
		{"always says it failed", "always", "failed", 1, "Nightly failed (exit 1)."},
		{"never says nothing", "never", "failed", 1, ""},
		{"digest says nothing", "digest", "failed", 1, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ev := notice(&pb.Schedule{Id: "sch_1", Project: "p1", Name: "Nightly", Notify: c.notify, TimeoutS: 90}, store.ScheduleRun{ID: "sr_1", State: c.state, ExitCode: c.exit})
			if c.want == "" {
				if ev != nil {
					t.Fatalf("posts %v, want nothing", ev)
				}
				return
			}
			m := ev.GetChatMessage()
			if ev.GetId() != "sched:sr_1" || m.GetText() != c.want || m.GetAuthor() != "coordinator" {
				t.Errorf("message = %v", ev)
			}
			if len(m.GetOutputs()) != 1 || m.Outputs[0].Url != "schedule:sch_1:sr_1" || m.Outputs[0].Kind != "log" {
				t.Errorf("outputs = %v, want a link to the run's log", m.GetOutputs())
			}
		})
	}
}
