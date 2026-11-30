package schedules

import (
	"context"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
)

func arg(project string, args map[string]any) *pb.Schedule {
	str := func(k string) string { v, _ := args[k].(string); return v }
	list := func(k string) []string {
		var out []string
		if a, ok := args[k].([]any); ok {
			for _, x := range a {
				if s, ok := x.(string); ok {
					out = append(out, s)
				}
			}
		}
		return out
	}
	sc := &pb.Schedule{
		Id: str("id"), Project: project, Name: str("name"), Cron: str("cron"), Every: str("every"), Tz: str("tz"), Kind: str("kind"),
		Run: str("run"), Goal: str("goal"), Env: str("env"), Machine: str("machine"), Secrets: list("secrets"), Egress: list("egress"),
		Commands: list("commands"), Overlap: str("overlap"), Catchup: str("catchup"), Notify: str("notify"),
		Runtime: str("runtime"),
	}
	if at := str("at"); at != "" {
		if t, err := time.Parse(time.RFC3339, at); err == nil {
			sc.AtMs = t.UnixMilli()
		}
	}
	if v, ok := args["timeout_s"].(float64); ok {
		sc.TimeoutS = int32(v)
	}
	if v, ok := args["retries"].(float64); ok {
		sc.Retries = int32(v)
	}
	return sc
}

// ---------- events (Schedules screen, live) ----------

// scheduleChanged puts a schedule change on its project's schedules stream.
func (s *Service) scheduleChanged(ctx context.Context, kind string, sc *pb.Schedule) {
	s.host.Emit(ctx, eventlog.SchedulesStream(sc.Project), &pb.StreamEvent{
		Id: "sch:" + sc.Id, Kind: kind,
		Body: &pb.StreamEvent_ScheduleEvent{ScheduleEvent: &pb.ScheduleEvent{Schedule: sc}},
	})
}

// scheduleRunChanged puts a run's state on its project's schedules stream (its log stays on the run's thread).
func (s *Service) scheduleRunChanged(ctx context.Context, runID, kind string) {
	r, err := s.q.GetScheduleRun(ctx, runID)
	if err != nil {
		return
	}
	row, err := s.q.GetSchedule(ctx, r.ScheduleID)
	if err != nil {
		return
	}
	sc := Of(row)
	sc.LastState, sc.LastRunMs = r.State, pgval.Ms(r.ForAt)
	run := &pb.ScheduleRun{
		Id: r.ID, Schedule: r.ScheduleID, ForMs: pgval.Ms(r.ForAt), StartedMs: pgval.Ms(r.StartedAt), EndedMs: pgval.Ms(r.EndedAt),
		MachineName: s.host.MachineName(ctx, pgval.Text(r.MachineID)), State: r.State, ExitCode: r.ExitCode, Attempt: r.Attempt, Thread: pgval.Text(r.ThreadID),
	}
	s.host.Emit(ctx, eventlog.SchedulesStream(sc.Project), &pb.StreamEvent{
		Id: "run:" + r.ID, Kind: kind,
		Body: &pb.StreamEvent_ScheduleEvent{ScheduleEvent: &pb.ScheduleEvent{Schedule: sc, Run: run}},
	})
}

// finishedKind names the event for a run's end state.
func finishedKind(state string) string {
	switch state {
	case "succeeded":
		return "schedule.run_finished"
	case "timed_out":
		return "schedule.run_timed_out"
	}
	return "schedule.run_failed"
}
