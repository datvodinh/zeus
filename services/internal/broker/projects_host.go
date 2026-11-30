package broker

import (
	"context"
	"net/http"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
)

// projectsHost is what the projects package may use from the rest of the broker.
type projectsHost struct{ s *Server }

func (h projectsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h projectsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

// filesHost is what the files package may use from the rest of the broker.
type filesHost struct{ s *Server }

func (h filesHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h filesHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h filesHost) TimeZone(ctx context.Context) *time.Location { return h.s.workspaceTZ(ctx) }

func (h filesHost) MemoryVisible(e store.MemoryEntry, t *store.Thread) bool {
	return h.s.memory.Visible(e, t)
}

func (h filesHost) CertMachine(r *http.Request) (string, int, string) {
	m, _, code, why := h.s.pairing.CertMachine(r)
	return m.ID, code, why
}
