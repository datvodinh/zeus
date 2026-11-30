package broker

import (
	"context"
	"net/http"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/common/wire"
)

// projectsHost is what the projects package may use from the rest of the broker.
type projectsHost struct{ s *Server }

func (h projectsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h projectsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h projectsHost) MachineOnline(machine string) bool { return h.s.online.Is(machine) }

// CheckHost refuses a computer that cannot run a coordinator.
func (h projectsHost) CheckHost(ctx context.Context, machine string) error {
	m, err := h.s.q.GetMachine(ctx, machine)
	if err != nil || m.Status != "approved" {
		return wire.Errf("bad_request", "no such computer")
	}
	if ok, why := fleet.CanHost(m, hostHarnesses(h.s.settings(ctx))); !ok {
		if why == "capability" {
			return wire.Errf("bad_request", "%s only answers commands: it cannot run a coordinator", m.Name)
		}
		return wire.Errf("bad_request", "%s has none of the coordinator's agents installed", m.Name)
	}
	return nil
}

func (h projectsHost) HostMoved(ctx context.Context, project, from, to string) {
	h.s.coordinator.HostMoved(ctx, project)
	for _, m := range []string{from, to} {
		if m != "" {
			h.s.machines.Changed(ctx, m)
		}
	}
}

// hostHarnesses are the harnesses the coordinator may run on, in the order you set.
func hostHarnesses(st *pb.Settings) []string {
	out := make([]string, 0, len(st.CoordinatorHosts))
	for _, h := range st.CoordinatorHosts {
		out = append(out, h.Harness)
	}
	return out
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
