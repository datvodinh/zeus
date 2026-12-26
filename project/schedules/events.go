package schedules

import (
	"context"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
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
		Run: str("run"), Goal: str("goal"), Machine: str("machine"), Secrets: list("secrets"), Egress: list("egress"),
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
	s.host.ConnectionsSaved(ctx, sc)
	s.host.Emit(ctx, eventlog.SchedulesStream(sc.Project), &pb.StreamEvent{
		Id: "sch:" + sc.Id, Kind: kind,
		Body: &pb.StreamEvent_ScheduleEvent{ScheduleEvent: &pb.ScheduleEvent{Schedule: sc}},
	})
}

// shown is what the apps are shown of a run as it stands (its log stays on the run's thread).
func (s *Service) shown(ctx context.Context, sc *pb.Schedule, r store.ScheduleRun) *pb.StreamEvent {
	sc = proto.CloneOf(sc)
	sc.LastState, sc.LastRunMs = r.State, pgval.Ms(r.ForAt)
	return &pb.StreamEvent{
		Id: "run:" + r.ID, Kind: kindOf(r),
		Body: &pb.StreamEvent_ScheduleEvent{ScheduleEvent: &pb.ScheduleEvent{Schedule: sc, Run: runPB(r, s.host.MachineName(ctx, pgval.Text(r.MachineID)))}},
	}
}

func runPB(r store.ScheduleRun, machine string) *pb.ScheduleRun {
	return &pb.ScheduleRun{
		Id: r.ID, Schedule: r.ScheduleID, ForMs: pgval.Ms(r.ForAt), StartedMs: pgval.Ms(r.StartedAt), EndedMs: pgval.Ms(r.EndedAt),
		MachineName: machine, State: r.State, ExitCode: r.ExitCode, Attempt: r.Attempt, Thread: pgval.Text(r.ThreadID),
	}
}

// kindOf names the event for how a run stands.
func kindOf(r store.ScheduleRun) string {
	switch {
	case r.State == "running" && r.ThreadID.Valid:
		return "schedule.run_started"
	case r.State == "succeeded":
		return "schedule.run_finished"
	case r.State == "failed", r.State == "timed_out":
		return "schedule.run_" + r.State
	case r.State == "missed":
		return "schedule.missed"
	}
	return "schedule.fired"
}
