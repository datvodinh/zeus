package schedules

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// GoOn takes every run that is not over as far as the records say that it can go: whoever was at it before may have been
// stopped at any moment. One is at it at a time, and the next second looks again.
func (s *Service) GoOn(ctx context.Context) {
	if !s.going.TryLock() {
		return
	}
	defer s.going.Unlock()
	for s.goOn(ctx) {
	}
}

// goOn takes each run a step on. Of a schedule the first one has its turn, unless they may overlap. over says that one came
// to its end, which another one may have waited for.
func (s *Service) goOn(ctx context.Context) (over bool) {
	open, err := s.q.OpenScheduleRuns(ctx)
	if err != nil {
		return false
	}
	for i := range open {
		o := &open[i]
		r, sc := o.ScheduleRun, Of(o.Schedule)
		same := func(other store.OpenScheduleRunsRow) bool { return other.ScheduleRun.ScheduleID == r.ScheduleID }
		turn := sc.Overlap == "allow" || !slices.ContainsFunc(open[:i], same)
		r.MachineID = pgval.PText(o.Machine)
		switch {
		case r.ThreadID.Valid && !o.AtWork:
			over = s.rested(ctx, sc, r, o) || over
		case sc.Overlap == "replace" && slices.ContainsFunc(open[i+1:], same):
			over = s.replaced(ctx, sc, r) || over
		case !o.AtWork && turn && time.Since(r.CreatedAt.Time) >= time.Duration(r.Attempt-1)*time.Duration(s.retry.Load()):
			over = s.start(ctx, sc, r) || over
		}
	}
	return over
}

// start gives a run its thread. One that is refused it failed; whatever else went wrong, the next second tries again.
func (s *Service) start(ctx context.Context, sc *pb.Schedule, r store.ScheduleRun) (over bool) {
	if !allowed(sc, r.Allowed) {
		r.State = "skipped" // the coordinator changed what it runs meanwhile
		return s.end(ctx, sc, r, false)
	}
	a := StartArgs{
		Project: sc.Project, Title: sc.Name, Goal: sc.Goal, Label: "Scheduled · " + sc.Label, ScheduleRun: r.ID,
		Needs: &pb.Needs{Kind: "code", Secrets: sc.Secrets, Runtime: sc.Runtime},
	}
	if sc.Machine != "" {
		a.Needs.Prefer = []string{sc.Machine}
	}
	if sc.Kind == "script" {
		a.Goal, a.Harness, a.Hidden = sc.Run, "script", true
	}
	a.Store = func(thread string, create func(*store.Queries) error) error {
		r := r
		r.State, r.ThreadID, r.StartedAt = "running", pgval.PText(thread), pgval.Tsz(time.Now())
		return s.store(ctx, sc, []store.ScheduleRun{r}, func(q *store.Queries) error {
			if err := create(q); err != nil {
				return err
			}
			return one(q.StartScheduleRun(ctx, store.StartScheduleRunParams{ID: r.ID, Thread: r.ThreadID, StartedAt: r.StartedAt}))
		})
	}
	var refused *wire.Error
	if err := s.host.StartThread(ctx, a); !errors.As(err, &refused) {
		return false
	}
	r.State, r.ExitCode, r.Log = "failed", 1, refused.Error()
	return s.told(ctx, sc, r) && s.end(ctx, sc, r, false)
}

// replaced ends a run that a newer one of its schedule takes the place of.
func (s *Service) replaced(ctx context.Context, sc *pb.Schedule, r store.ScheduleRun) bool {
	r.State, r.ExitCode, r.Log = "failed", 1, "replaced by a newer run"
	if r.ThreadID.Valid && s.host.EndThread(ctx, r.ThreadID.String, r.Log) != nil {
		return false
	}
	return s.end(ctx, sc, r, false)
}

// rested ends a run whose thread has come to rest. One that no machine could begin is tried again.
func (s *Service) rested(ctx context.Context, sc *pb.Schedule, r store.ScheduleRun, o *store.OpenScheduleRunsRow) bool {
	exit, log, err := s.scriptResult(ctx, r.ThreadID.String)
	if err != nil {
		return false
	}
	r.State, r.ExitCode, r.Log = "succeeded", exit, log
	if o.ThreadState == "failed" {
		r.State = "failed"
		switch {
		case exit == 0:
			r.ExitCode = 1
		case exit == 124 && o.Harness == "script":
			r.State = "timed_out" // the script runner ends a script at the schedule's time limit so
		}
	}
	again := r.State == "failed" && o.NeverBegan && r.Attempt <= sc.Retries
	return (again || s.told(ctx, sc, r)) && s.end(ctx, sc, r, again)
}

// end stores how a run came out, and with that the next attempt if there is to be one.
func (s *Service) end(ctx context.Context, sc *pb.Schedule, r store.ScheduleRun, again bool) bool {
	r.EndedAt = pgval.Tsz(time.Now())
	runs := []store.ScheduleRun{r}
	if again {
		runs = append(runs, store.ScheduleRun{ID: ids.New("sr"), ScheduleID: r.ScheduleID, ForAt: r.ForAt, State: "queued", Attempt: r.Attempt + 1, Allowed: r.Allowed})
	}
	return s.store(ctx, sc, runs, func(q *store.Queries) error {
		err := one(q.EndScheduleRun(ctx, store.EndScheduleRunParams{ID: r.ID, State: r.State, ExitCode: r.ExitCode, Log: r.Log, MachineID: r.MachineID, EndedAt: r.EndedAt}))
		if err == nil && again {
			err = add(ctx, q, runs[1])
		}
		return err
	}) == nil
}

// scriptResult reads the exit code and output of a script thread's last tool call.
func (s *Service) scriptResult(ctx context.Context, thread string) (exit int32, out string, err error) {
	evs, err := s.log.Last(ctx, eventlog.ThreadStream(thread), []string{"tool_call", "agent_message"}, 200)
	if err != nil {
		return 0, "", err
	}
	summary := ""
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
	return exit, out, nil
}

// told says in the project's chat how a run came out, if its schedule is to. It comes before that is stored, and is one
// line there however often it is said.
func (s *Service) told(ctx context.Context, sc *pb.Schedule, r store.ScheduleRun) bool {
	line := notice(sc, r)
	return line == nil || s.host.EmitWith(ctx, eventlog.ChatStream(sc.Project), []*pb.StreamEvent{line}, nil) == nil
}

// notice is the chat's line on a run per the schedule's notify setting: always, on_failure (default) or never (digest,
// from when there was a daily brief, is never).
func notice(sc *pb.Schedule, r store.ScheduleRun) *pb.StreamEvent {
	failed := r.State != "succeeded"
	if sc.Notify == "never" || sc.Notify == "digest" || !failed && sc.Notify != "always" {
		return nil
	}
	text := sc.Name + " finished."
	switch {
	case r.State == "timed_out":
		text = fmt.Sprintf("%s timed out after %ds.", sc.Name, sc.TimeoutS)
	case failed && r.ExitCode != 0:
		text = fmt.Sprintf("%s failed (exit %d).", sc.Name, r.ExitCode)
	case failed:
		text = sc.Name + " failed."
	}
	return &pb.StreamEvent{Id: "sched:" + r.ID, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
		Author: "coordinator", AuthorName: "Coordinator", Text: text,
		Outputs: []*pb.Output{{Id: r.ID, Kind: "log", Name: "Log", Url: "schedule:" + sc.Id + ":" + r.ID}},
	}}}
}

// OfThread is the schedule a script thread runs for (empty when none).
func (s *Service) OfThread(ctx context.Context, thread string) (*pb.Schedule, error) {
	sr, err := s.q.ScheduleRunByThread(ctx, pgval.PText(thread))
	var row store.Schedule
	if err == nil {
		row, err = s.q.GetSchedule(ctx, sr.ScheduleID)
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return &pb.Schedule{}, nil
	case err != nil:
		return nil, err
	}
	return Of(row), nil
}
