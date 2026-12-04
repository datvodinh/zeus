package schedules

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/cronexpr"
)

func (s *Service) Tick(ctx context.Context) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	due, err := q.ClaimDueSchedules(ctx)
	if err != nil || len(due) == 0 {
		return
	}
	now := time.Now()
	type fire struct {
		sc    *pb.Schedule
		forAt time.Time
	}
	var fires []fire
	var missed []string
	for _, row := range due {
		sc := Of(row)
		trig, err := triggerOf(sc)
		forAt := row.NextRunAt.Time
		if err != nil {
			continue
		}
		mode, window := catchup(sc.Catchup)
		late := now.Sub(forAt)
		var next time.Time
		switch {
		case late > window:
			// Too old: recorded as missed, never run.
			missedID := ids.New("sr")
			if _, err := q.AddScheduleRun(ctx, store.AddScheduleRunParams{ID: missedID, ScheduleID: sc.Id, ForAt: pgval.Tsz(forAt), State: "missed", Attempt: 1}); err == nil {
				missed = append(missed, missedID)
			}
			if mode == "all" {
				next = trig.Next(forAt)
			} else {
				next = trig.Next(now)
			}
			// latest:<window>: the most recent missed time still inside the window runs once.
			if mode == "latest" && window > 0 {
				if prev := latestWithin(trig, forAt, now, window); !prev.IsZero() {
					fires = append(fires, fire{sc, prev})
				}
			}
		default:
			fires = append(fires, fire{sc, forAt})
			if mode == "all" {
				next = trig.Next(forAt)
			} else {
				next = trig.Next(now)
			}
		}
		nt := pgval.Tsz(next)
		nt.Valid = !next.IsZero()
		_ = q.SetScheduleNext(ctx, store.SetScheduleNextParams{ID: sc.Id, NextRunAt: nt})
	}
	if tx.Commit(ctx) != nil {
		return
	}
	for _, id := range missed {
		s.scheduleRunChanged(ctx, id, "schedule.missed")
	}
	for _, f := range fires {
		delay := time.Duration(0)
		// Runs on the hour get a small random delay so they don't all start at once.
		if f.sc.Cron != "" && f.forAt.Minute() == 0 && f.forAt.Second() == 0 && s.cfg.Jitter > 0 {
			delay = time.Duration(rand.Int64N(int64(s.cfg.Jitter))) //nolint:gosec // G404: spreads start times, not a secret
		}
		sc, at := f.sc, f.forAt
		time.AfterFunc(delay, func() { s.fireSchedule(context.WithoutCancel(ctx), sc, at, 1) })
	}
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

// fireSchedule starts one run, honoring the overlap policy.
func (s *Service) fireSchedule(ctx context.Context, sc *pb.Schedule, forAt time.Time, attempt int32) {
	running, _ := s.q.RunningScheduleRuns(ctx, sc.Id)
	if len(running) > 0 && attempt == 1 {
		switch sc.Overlap {
		case "allow":
		case "replace":
			for _, r := range running {
				s.cancelScheduleRun(ctx, r, "replaced by a newer run")
			}
		case "queue":
			for _, r := range running {
				if r.State == "queued" {
					s.recordRun(ctx, sc, forAt, "skipped", attempt)
					return
				}
			}
			s.recordRun(ctx, sc, forAt, "queued", attempt)
			return
		default:
			s.recordRun(ctx, sc, forAt, "skipped", attempt)
			return
		}
	}
	sr, ok := s.recordRun(ctx, sc, forAt, "running", attempt)
	if !ok {
		return
	}
	s.startScheduleRun(ctx, sc, sr)
}

func (s *Service) recordRun(ctx context.Context, sc *pb.Schedule, forAt time.Time, state string, attempt int32) (store.ScheduleRun, bool) {
	sr, err := s.q.AddScheduleRun(ctx, store.AddScheduleRunParams{ID: ids.New("sr"), ScheduleID: sc.Id, ForAt: pgval.Tsz(forAt), State: state, Attempt: attempt})
	if err != nil {
		// Already recorded (another replica, or a duplicate Run Now in the same instant).
		return store.ScheduleRun{}, false
	}
	s.scheduleRunChanged(ctx, sr.ID, "schedule.fired")
	return sr, true
}

func (s *Service) startScheduleRun(ctx context.Context, sc *pb.Schedule, sr store.ScheduleRun) {
	needs := &pb.Needs{Kind: "code", Env: sc.Env, Secrets: sc.Secrets, Runtime: sc.Runtime}
	if sc.Machine != "" {
		needs.Prefer = []string{sc.Machine}
	}
	a := StartArgs{Project: sc.Project, Title: sc.Name, Needs: needs, Label: "Scheduled · " + sc.Label, ScheduleRun: sr.ID}
	if sc.Kind == "script" {
		a.Goal, a.Harness, a.Hidden = sc.Run, "script", true
	} else {
		a.Goal = sc.Goal
	}
	t, err := s.host.StartThread(ctx, a)
	if err != nil {
		s.finishScheduleRun(ctx, sr.ID, "failed", 1, err.Error())
		return
	}
	_ = s.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: sr.ID, State: "running", ThreadID: pgval.PText(t.Id)})
	s.scheduleRunChanged(ctx, sr.ID, "schedule.run_started")
}

func (s *Service) cancelScheduleRun(ctx context.Context, r store.ScheduleRun, why string) {
	if r.ThreadID.Valid {
		if run, err := s.q.LastRunForThread(ctx, r.ThreadID.String); err == nil {
			s.host.CancelRun(ctx, pgval.Text(run.MachineID), run.ID, why)
		}
	}
	s.finishScheduleRun(ctx, r.ID, "failed", 1, why)
}

// ThreadEnded is called when a thread ends; if a schedule started it, the run is recorded and reported.
func (s *Service) ThreadEnded(ctx context.Context, t store.Thread, failed bool, infra bool) {
	sr, err := s.q.ScheduleRunByThread(ctx, pgval.PText(t.ID))
	if err != nil || sr.State != "running" {
		return
	}
	exit, log := s.scriptResult(ctx, t.ID)
	if failed && exit == 0 {
		exit = 1
	}
	state := "succeeded"
	switch {
	case failed && exit == 124 && t.Harness == "script":
		// The script runner stops a script at the schedule's time limit and reports exit 124.
		state = "timed_out"
	case failed:
		state = "failed"
	}
	s.finishScheduleRun(ctx, sr.ID, state, exit, log)
	row, err := s.q.GetSchedule(ctx, sr.ScheduleID)
	if err != nil {
		return
	}
	sc := Of(row)
	// Infrastructure failures retry with backoff; a script's own non-zero exit does not.
	if failed && infra && sr.Attempt <= sc.Retries {
		at := sr.ForAt.Time
		time.AfterFunc(time.Duration(sr.Attempt)*s.cfg.RetryBackoff, func() {
			s.fireSchedule(context.WithoutCancel(ctx), sc, at, sr.Attempt+1)
		})
		return
	}
	s.notifySchedule(ctx, sc, sr.ID, state, exit)
	// A queued run starts now.
	if rs, err := s.q.RunningScheduleRuns(ctx, sc.Id); err == nil {
		for _, r := range rs {
			if r.State == "queued" {
				_ = s.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: r.ID, State: "running"})
				s.startScheduleRun(ctx, sc, r)
				break
			}
		}
	}
}

func (s *Service) finishScheduleRun(ctx context.Context, id, state string, exit int32, log string) {
	// The machine first: whoever sees the run finished also sees where it ran.
	if sr, err := s.q.GetScheduleRun(ctx, id); err == nil && sr.ThreadID.Valid {
		if r, err := s.q.LastRunForThread(ctx, sr.ThreadID.String); err == nil && r.MachineID.Valid {
			_, _ = s.pool.Exec(ctx, `UPDATE schedule_runs SET machine_id = $2 WHERE id = $1`, id, r.MachineID.String)
		}
	}
	_ = s.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: id, State: state, ExitCode: exit, Log: log})
	s.scheduleRunChanged(ctx, id, finishedKind(state))
}

// scriptResult reads the exit code and output of a script thread's last tool call.
func (s *Service) scriptResult(ctx context.Context, thread string) (int32, string) {
	evs, err := s.log.Last(ctx, eventlog.ThreadStream(thread), []string{"tool_call", "agent_message"}, 200)
	if err != nil {
		return 0, ""
	}
	var exit int32
	var out, summary string
	for _, ev := range evs {
		if tc := ev.GetToolCall(); tc != nil && strings.HasSuffix(ev.Id, "t:script") {
			exit, out = tc.ExitCode, tc.Output
		}
		if m := ev.GetAgentMessage(); m != nil {
			summary = m.Text
		}
	}
	if out == "" {
		out = summary
	}
	return exit, out
}

// notifySchedule posts in chat per the schedule's notify setting: always, on_failure (default) or never (digest, from when there was a daily brief, is never).
func (s *Service) notifySchedule(ctx context.Context, sc *pb.Schedule, runID, state string, exit int32) {
	failed := state != "succeeded"
	switch sc.Notify {
	case "never", "digest":
		return
	case "always":
	default:
		if !failed {
			return
		}
	}
	text := sc.Name + " finished."
	if state == "timed_out" {
		text = fmt.Sprintf("%s timed out after %ds.", sc.Name, sc.TimeoutS)
	} else if failed {
		text = sc.Name + " failed."
		if exit != 0 {
			text = fmt.Sprintf("%s failed (exit %d).", sc.Name, exit)
		}
	}
	s.host.Emit(ctx, eventlog.ChatStream(sc.Project), &pb.StreamEvent{Id: "sched:" + runID, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
		Author: "coordinator", AuthorName: "Coordinator", Text: text,
		Outputs: []*pb.Output{{Id: runID, Kind: "log", Name: "Log", Url: "schedule:" + sc.Id + ":" + runID}},
	}}})
}

// OfThread is the schedule a script thread runs for (empty when none).
func (s *Service) OfThread(ctx context.Context, thread string) *pb.Schedule {
	sr, err := s.q.ScheduleRunByThread(ctx, pgval.PText(thread))
	if err != nil {
		return &pb.Schedule{}
	}
	row, err := s.q.GetSchedule(ctx, sr.ScheduleID)
	if err != nil {
		return &pb.Schedule{}
	}
	return Of(row)
}

// Arg reads coordinator tool args into a schedule.
