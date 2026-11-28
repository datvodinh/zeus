package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/projects"
)

// projectsHost is what the projects package may use from the rest of the broker.
type projectsHost struct{ s *Server }

func (h projectsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h projectsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

const projectsStream = projects.Stream
