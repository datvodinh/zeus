package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/fleet"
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

// forgeHost is what the forge package needs from the broker.
type forgeHost struct{ threadsHost }

func (h forgeHost) OwnRun(ctx context.Context, d *fleet.Machine, run string) (store.Run, error) {
	return h.s.ownRun(ctx, d, run)
}

func (h forgeHost) Repo(t store.Thread) string { return needsFromJSON(t.Needs).GetRepo() }

func (h forgeHost) Ask(ctx context.Context, d *fleet.Machine, a *pb.ApprovalAsk) (*pb.ApprovalDecision, error) {
	return h.s.inbox.Ask(ctx, d, a)
}
