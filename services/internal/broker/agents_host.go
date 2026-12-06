package broker

import (
	"context"
	"slices"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
)

// credentialsHost is what the credentials package may use from the rest of the broker.
type credentialsHost struct{ s *Server }

func (h credentialsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h credentialsHost) ReplacePaused(ctx context.Context) { h.s.replacePaused(ctx) }

func (h credentialsHost) CancelRevoked(ctx context.Context, r store.Run) {
	if home := h.s.homes.Owner(ctx, "run", r.ID); home != "" {
		// The run's project is on a computer: its project side stops the run and places the thread again.
		_, _ = h.s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideCancelRevoked, Run: r.ID})
		return
	}
	d := h.s.daemonFor(text(r.MachineID))
	if d == nil {
		return
	}
	h.s.Hub.ReleaseWhenStopped(r.ID)
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: r.ID, Reason: "credential revoked"}}})
}

func (h credentialsHost) Run(ctx context.Context, id string) (store.Run, error) {
	return h.s.runAnywhere(ctx, id)
}

// modelsHost is what the models package needs from the broker.
type modelsHost struct{ s *Server }

func (h modelsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h modelsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h modelsHost) ProviderOf(harness, model string) string { return providerOf(harness, model) }

// MachineWith is an online machine that has the harness (that machine only, when set), one whose own look says the
// harness is signed in there before one that does not. One paired only to run coordinators is left out: agents
// never run there.
func (h modelsHost) MachineWith(ctx context.Context, harness, only string) *computers.Machine {
	var ds []*computers.Machine
	for _, d := range h.s.online.All() {
		if only == "" || d.ID == only {
			ds = append(ds, d)
		}
	}
	slices.SortFunc(ds, func(a, b *computers.Machine) int {
		if a.ID < b.ID {
			return -1
		}
		return 1
	})
	var first *computers.Machine
	for _, d := range ds {
		m, err := h.s.q.GetMachine(ctx, d.ID)
		if err != nil || m.Status != "approved" || m.Role == computers.RoleCoordinator {
			continue
		}
		f := factsOf(m)
		if !slices.Contains(usableHarnesses(m, f.Harnesses, nil), harness) {
			continue
		}
		if computers.SignInState(f.SignIns, harness) == "yes" {
			return d
		}
		if first == nil {
			first = d
		}
	}
	return first
}
