package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
)

// threadsHost is what the threads package needs from the broker.
type threadsHost struct{ s *Server }

func (h threadsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h threadsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h threadsHost) MachineName(ctx context.Context, id string) string {
	return h.s.machineName(ctx, id)
}
