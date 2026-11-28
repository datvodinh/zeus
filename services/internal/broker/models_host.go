package broker

import (
	"context"
	"slices"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/fleet"
)

// modelsHost is what the models package needs from the broker.
type modelsHost struct{ s *Server }

func (h modelsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h modelsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h modelsHost) ProviderOf(harness, model string) string { return providerOf(harness, model) }

// MachineWith is an online machine that has the harness (that machine only, when set).
func (h modelsHost) MachineWith(ctx context.Context, harness, only string) *fleet.Machine {
	var ds []*fleet.Machine
	for _, d := range h.s.online.All() {
		if only == "" || d.ID == only {
			ds = append(ds, d)
		}
	}
	slices.SortFunc(ds, func(a, b *fleet.Machine) int {
		if a.ID < b.ID {
			return -1
		}
		return 1
	})
	for _, d := range ds {
		m, err := h.s.q.GetMachine(ctx, d.ID)
		if err != nil || m.Status != "approved" {
			continue
		}
		if slices.Contains(usableHarnesses(m, factsOf(m).Harnesses, nil), harness) {
			return d
		}
	}
	return nil
}
