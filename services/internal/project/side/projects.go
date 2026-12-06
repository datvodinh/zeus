package side

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
)

// projectsHost is what the projects package may use from the rest of the broker.
type projectsHost struct{ s *Side }

func (h projectsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.Emit(ctx, stream, ev)
}

func (h projectsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h projectsHost) MachineOnline(machine string) bool { return h.s.online.Is(machine) }

// CheckHost refuses a computer that cannot run a coordinator.
func (h projectsHost) CheckHost(ctx context.Context, machine string) error {
	m, err := h.s.q.GetMachine(ctx, machine)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		// Not an answer about the computer: the records could not be read.
		return fmt.Errorf("read computer %s: %w", machine, err)
	}
	if err != nil || m.Status != "approved" {
		h.s.logger.Info("not a computer for a coordinator", "machine", machine, "status", m.Status, "found", err == nil)
		return wire.Errf("bad_request", "no such computer")
	}
	if ok, why := computers.CanHost(m, HostHarnesses(h.s.Settings(ctx))); !ok {
		if why == "capability" {
			return wire.Errf("bad_request", "%s only answers commands: it cannot run a coordinator", m.Name)
		}
		return wire.Errf("bad_request", "%s has none of the coordinator's agents installed", m.Name)
	}
	return nil
}

func (h projectsHost) HostMoved(ctx context.Context, project, from, to string) {
	h.s.Coordinator.HostMoved(ctx, project)
	h.s.control.MachinesChanged(ctx, from, to)
}

// hostHarnesses are the harnesses the coordinator may run on, in the order you set.
func HostHarnesses(st *pb.Settings) []string {
	out := make([]string, 0, len(st.CoordinatorHosts))
	for _, h := range st.CoordinatorHosts {
		out = append(out, h.Harness)
	}
	return out
}

// filesHost is what the files package may use from the rest of the broker.
type filesHost struct{ s *Side }

func (h filesHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.Emit(ctx, stream, ev)
}

func (h filesHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h filesHost) TimeZone(ctx context.Context) *time.Location { return h.s.workspaceTZ(ctx) }

func (h filesHost) MemoryVisible(e store.MemoryEntry, t *store.Thread) bool {
	return h.s.Memory.Visible(e, t)
}

func (h filesHost) CertMachine(r *http.Request) (string, int, string) {
	return h.s.control.CertMachine(r)
}

// Repository checks, or makes and checks, the GitHub repository a project names (ADR 0009).
func (h projectsHost) Repository(ctx context.Context, repo string, makeIt bool) error {
	return h.s.Forge.Repository(ctx, repo, makeIt)
}
