package side

import (
	"context"

	"example.com/app/project/schedules"
	"example.com/app/project/threads"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// scheduleHost is what the schedules package may use from the rest of the broker.
type scheduleHost struct{ s *Side }

func (h scheduleHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.Emit(ctx, stream, ev)
}

func (h scheduleHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h scheduleHost) TimeZone(ctx context.Context) string { return h.s.Settings(ctx).TimeZone }

func (h scheduleHost) MachineName(ctx context.Context, id string) string {
	return h.s.Hub.MachineName(ctx, id)
}

func (h scheduleHost) StartThread(ctx context.Context, a schedules.StartArgs) (*pb.Thread, error) {
	return h.s.Hub.Start(ctx, threads.StartArgs{
		Project: a.Project, Title: a.Title, Goal: a.Goal, Needs: a.Needs,
		Harness: a.Harness, Label: a.Label, ScheduleRun: a.ScheduleRun, Hidden: a.Hidden,
	})
}

// ConnectionsSaved notes the connections a schedule's runs get: those it names once a person saved it (D17), none
// once it is deleted.
func (h scheduleHost) ConnectionsSaved(ctx context.Context, sc *pb.Schedule) {
	c := h.s.Hub.Credentials
	if c == nil {
		return
	}
	at := seam.ConnectionAt{Project: sc.Project, Schedule: sc.Id, Title: sc.Name}
	c.Release(ctx, at)
	if sc.State == "deleted" || !schedules.ConnectorsApproved(sc) {
		return
	}
	if p, err := h.s.q.GetProject(ctx, sc.Project); err == nil {
		at.ProjectName = p.Name
	}
	for _, name := range sc.Secrets {
		c.Allow(ctx, at, name)
	}
}

func (h scheduleHost) CancelRun(ctx context.Context, machine, run, reason string) {
	if d := h.s.online.Get(machine); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: run, Reason: reason}}})
	}
}

// AskSchedule puts a schedule that waits for the person in their Inbox, or takes its card away.
func (h scheduleHost) AskSchedule(ctx context.Context, sc *pb.Schedule, asking string) {
	if err := h.s.Inbox.ScheduleChange(ctx, sc, asking); err != nil {
		h.s.logger.Warn("schedule card", "schedule", sc.Id, "err", err)
	}
}
