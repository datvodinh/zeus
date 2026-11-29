package broker

import (
	"context"
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/fleet"
)

// pairHost is what fleet's pairing needs from the broker.
type pairHost struct{ s *Server }

func (h pairHost) RequestPair(ctx context.Context, m store.Machine) { h.s.inbox.RequestPair(ctx, m) }

func (h pairHost) Facts(role string, f *pb.Machine) []byte {
	b, _ := json.Marshal(machineFacts{Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(),
		HostScreen: f.GetScreen().GetHost(), Commands: fleet.CheckedCommands(role, f.Commands)})
	return b
}

// machinesHost is what managing computers needs from the rest of the broker.
type machinesHost struct{ s *Server }

func (h machinesHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h machinesHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h machinesHost) MoveRunsOff(ctx context.Context, machine, why string) {
	h.s.hub.MoveRunsOff(ctx, machine, why)
}

func (h machinesHost) ReplacePaused(ctx context.Context) { h.s.hub.ReplacePaused(ctx) }

func (h machinesHost) ClearPairing(ctx context.Context, machine, status string) {
	h.s.inbox.ClearPairing(ctx, machine, status)
}
