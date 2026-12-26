package side

import (
	"context"

	"example.com/app/project/schedules"
	"example.com/app/project/threads"
	"example.com/app/shared/db/gen/store"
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

func (h scheduleHost) EmitWith(ctx context.Context, stream string, evs []*pb.StreamEvent, also func(*store.Queries) error) error {
	return h.s.emitWith(ctx, stream, evs, also)
}

func (h scheduleHost) StartThread(ctx context.Context, a schedules.StartArgs) error {
	_, err := h.s.Hub.Start(ctx, threads.StartArgs{
		Project: a.Project, Title: a.Title, Goal: a.Goal, Needs: a.Needs,
		Harness: a.Harness, Label: a.Label, ScheduleRun: a.ScheduleRun, Hidden: a.Hidden, Store: a.Store,
	})
	return err
}

func (h scheduleHost) EndThread(ctx context.Context, thread, why string) error {
	return h.s.Hub.End(ctx, thread, why)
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

// AskSchedule puts a schedule that waits for the person in their Inbox, or takes its card away.
func (h scheduleHost) AskSchedule(ctx context.Context, sc *pb.Schedule, asking string) {
	if err := h.s.Inbox.ScheduleChange(ctx, sc, asking); err != nil {
		h.s.logger.Warn("schedule card", "schedule", sc.Id, "err", err)
	}
}
