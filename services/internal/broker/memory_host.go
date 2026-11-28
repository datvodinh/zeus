package broker

import (
	"context"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
)

// memoryHost is what the memory package may use from the rest of the broker.
type memoryHost struct{ s *Server }

func (h memoryHost) Wake(ctx context.Context, project, kind, id, subject, body string) {
	h.s.wake(ctx, project, kind, envelope(kind, id, "memory", "coordinator", subject, body))
}

func (h memoryHost) TimeZone(ctx context.Context) *time.Location { return h.s.workspaceTZ(ctx) }

func (h memoryHost) Env(t store.Thread) string { return envOf(t) }

func (h memoryHost) VisibleTo(ctx context.Context, from, to store.Thread) bool {
	return h.s.sessions.VisibleTo(ctx, from, to)
}

func (h memoryHost) PendingApprovals(ctx context.Context) ([]*pb.Approval, error) {
	return h.s.inbox.Pending(ctx)
}

func (h memoryHost) Schedules(ctx context.Context, project string) ([]*pb.Schedule, error) {
	return h.s.schedules.List(ctx, project)
}

func (s *Server) workspaceTZ(ctx context.Context) *time.Location {
	loc, err := time.LoadLocation(s.settings(ctx).TimeZone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// memoryTick runs from housekeeping every second; memory does its work every 15 seconds and files once an hour.
func (s *Server) memoryTick(ctx context.Context) {
	if time.Since(s.lastMemoryTick) < 15*time.Second {
		return
	}
	s.lastMemoryTick = time.Now()
	s.memory.Tick(ctx)
	if time.Since(s.lastFilesUpkeep) > time.Hour {
		s.lastFilesUpkeep = time.Now()
		s.files.Upkeep(ctx)
	}
}
