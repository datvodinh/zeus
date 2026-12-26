package side

import (
	"context"
	"time"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// memoryHost is what the memory package may use from the rest of the broker.
type memoryHost struct{ s *Side }

func (h memoryHost) Wake(ctx context.Context, project, kind, id, subject, body string) error {
	defer h.s.Coordinator.KickWakes()
	return h.s.Coordinator.QueueWake(ctx, h.s.q, project, kind, Envelope(kind, id, "memory", "coordinator", subject, body))
}

func (h memoryHost) TimeZone(ctx context.Context) *time.Location { return h.s.workspaceTZ(ctx) }

func (h memoryHost) VisibleTo(ctx context.Context, from, to store.Thread) bool {
	return h.s.Sessions.VisibleTo(ctx, from, to)
}

func (h memoryHost) PendingApprovals(ctx context.Context) ([]*pb.Approval, error) {
	return h.s.Inbox.Pending(ctx)
}

func (h memoryHost) Schedules(ctx context.Context, project string) ([]*pb.Schedule, error) {
	return h.s.Schedules.List(ctx, project)
}

func (s *Side) workspaceTZ(ctx context.Context) *time.Location {
	loc, err := time.LoadLocation(s.Settings(ctx).TimeZone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// memoryTick runs from housekeeping every second; memory does its work every 15 seconds, files follow the bucket
// folders every 2 minutes and drop old versions once an hour.
func (s *Side) memoryTick(ctx context.Context) {
	if time.Since(s.lastMemoryTick) < 15*time.Second {
		return
	}
	s.lastMemoryTick = time.Now()
	s.Memory.Tick(ctx)
	every := time.Duration(s.filesEvery.Load())
	if every <= 0 {
		every = s.cfg.PullPoll
	}
	if time.Since(s.lastFilesSync) > min(2*time.Minute, every) {
		s.lastFilesSync = time.Now()
		s.Files.Sync(ctx)
	}
	if time.Since(s.lastFilesUpkeep) > time.Hour {
		s.lastFilesUpkeep = time.Now()
		s.Files.Upkeep(ctx)
	}
}
