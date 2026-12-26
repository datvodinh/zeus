package schedules

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"slices"
	"strings"
	"time"

	"example.com/app/project/cronexpr"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Tick records the runs whose time has come, and takes on every run that is not over (GoOn). The project side calls it
// each second. What is still to be done stands in the records only, so a stop at any moment loses nothing of it.
func (s *Service) Tick(ctx context.Context) {
	due, err := s.q.DueSchedules(ctx)
	if err != nil {
		return
	}
	now := time.Now()
	for _, row := range due {
		s.due(ctx, row, now)
	}
	s.GoOn(ctx)
}

// due records what comes of a schedule's time, together with its next one: a run, or that the time was missed, as it is
// older than the catch-up rule allows.
func (s *Service) due(ctx context.Context, row store.Schedule, now time.Time) {
	sc, at := Of(row), row.NextRunAt.Time
	trig, err := triggerOf(sc)
	late := now.Sub(at) - s.spread(sc, at)
	if err != nil || late < 0 {
		return
	}
	mode, window := catchup(sc.Catchup)
	next, runs := trig.Next(now), []store.ScheduleRun{{ForAt: row.NextRunAt}}
	if mode == "all" {
		next = trig.Next(at)
	}
	if late > window {
		runs[0].State = "missed"
		// The most recent time still inside the window runs once.
		if last := latestWithin(trig, at, now, window); mode == "latest" && !last.IsZero() {
			runs = append(runs, store.ScheduleRun{ForAt: pgval.Tsz(last)})
		}
	}
	then := pgval.Tsz(next)
	then.Valid = !next.IsZero()
	sc.NextRunMs = pgval.Ms(then)
	err = s.fire(ctx, sc, runs, func(q *store.Queries) error {
		return one(q.SetScheduleNext(ctx, store.SetScheduleNextParams{ID: sc.Id, Next: then, Due: row.NextRunAt}))
	})
	if err == nil && late <= window && s.cfg.Late != nil {
		s.cfg.Late(late)
	}
}

// spread is the small delay of a run that is due on the hour, so that they do not all start at once. It is always the
// same one for the same time, as a stop may come before it is over.
func (s *Service) spread(sc *pb.Schedule, at time.Time) time.Duration {
	most := s.jitter.Load() / int64(time.Millisecond)
	if sc.Cron == "" || at.Minute() != 0 || at.Second() != 0 || most <= 0 {
		return 0
	}
	return time.Duration(int64(crc32.ChecksumIEEE(fmt.Appendf(nil, "%s %d", sc.Id, at.Unix())))%most) * time.Millisecond
}

// catchup parses none | latest:<d> | all:<d>.
func catchup(v string) (string, time.Duration) {
	mode, win, _ := strings.Cut(v, ":")
	d, err := time.ParseDuration(win)
	if err != nil {
		d = time.Hour
	}
	// The tick runs every second; a minute of grace keeps "none" from missing runs on a busy broker.
	const grace = time.Minute
	switch mode {
	case "none":
		return "none", grace
	case "all":
		return "all", d + grace
	default:
		return "latest", d + grace
	}
}

func latestWithin(trig cronexpr.Trigger, from, now time.Time, window time.Duration) time.Time {
	var last time.Time
	for t := trig.Next(from); !t.IsZero() && !t.After(now); t = trig.Next(t) {
		if now.Sub(t) <= window {
			last = t
		}
	}
	return last
}

// fire records new runs of a schedule. One that was not missed begins by the overlap rule. What also writes is stored with
// them, or nothing is.
func (s *Service) fire(ctx context.Context, sc *pb.Schedule, runs []store.ScheduleRun, also func(*store.Queries) error) error {
	s.firing.Lock()
	defer s.firing.Unlock()
	open, err := s.q.RunningScheduleRuns(ctx, sc.Id)
	if err != nil {
		return err
	}
	for i := range runs {
		r := &runs[i]
		r.ID, r.ScheduleID, r.Attempt = ids.New("sr"), sc.Id, 1
		if r.State == "" {
			r.State = begins(sc.Overlap, open)
		}
	}
	return s.store(ctx, sc, runs, func(q *store.Queries) error {
		for _, r := range runs {
			if err := add(ctx, q, r); err != nil {
				return err
			}
		}
		return also(q)
	})
}

// begins is how a new run stands while older ones of its schedule are not over: it runs, waits for them or is skipped.
func begins(overlap string, open []store.ScheduleRun) string {
	waits := slices.ContainsFunc(open, func(r store.ScheduleRun) bool { return r.State == "queued" && r.Attempt == 1 })
	switch {
	case len(open) == 0, overlap == "allow", overlap == "replace":
		return "running"
	case overlap == "queue" && !waits:
		return "queued"
	}
	return "skipped"
}

// store writes how runs stand with what the apps are shown of that: all of it, or nothing.
func (s *Service) store(ctx context.Context, sc *pb.Schedule, runs []store.ScheduleRun, write func(*store.Queries) error) error {
	var evs []*pb.StreamEvent
	for _, r := range runs {
		evs = append(evs, s.shown(ctx, sc, r))
	}
	return s.host.EmitWith(ctx, eventlog.SchedulesStream(sc.Project), evs, write)
}

func add(ctx context.Context, q *store.Queries, r store.ScheduleRun) error {
	return q.AddScheduleRun(ctx, store.AddScheduleRunParams{ID: r.ID, ScheduleID: r.ScheduleID, ForAt: r.ForAt, State: r.State, Attempt: r.Attempt, Allowed: r.Allowed})
}

// one is an error when a write found no row any more to write to.
func one(rows int64, err error) error {
	if err == nil && rows == 0 {
		return errors.New("somebody else was there first")
	}
	return err
}
