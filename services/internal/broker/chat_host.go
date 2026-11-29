package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
)

// chatHost is what the coordinator's side needs from the rest of the broker.
type chatHost struct{ hubHost }

func (h chatHost) Usages(ctx context.Context) ([]*pb.Usage, error) { return h.s.hub.Usages(ctx) }

func (h chatHost) Machines(ctx context.Context) ([]*pb.Machine, error) { return h.s.machines.List(ctx) }

// wake queues one coordinator turn for a project.
func (s *Server) wake(ctx context.Context, project, kind, env string) {
	s.coordinator.Wake(ctx, project, kind, env)
}

func (s *Server) replyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error) {
	return s.messages.ReplyRef(ctx, stream, id)
}
