package broker

import (
	"context"
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/project/side"
)

// pairHost is what fleet's pairing needs from the broker.
type pairHost struct{ s *Server }

func (h pairHost) RequestPair(ctx context.Context, m store.Machine) { h.s.Inbox.RequestPair(ctx, m) }

func (h pairHost) Facts(role string, f *pb.Machine) []byte {
	b, _ := json.Marshal(machineFacts{
		Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(),
		HostScreen: f.GetScreen().GetHost(), Commands: computers.CheckedCommands(role, f.Commands),
	})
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
	h.s.Hub.MoveRunsOff(ctx, machine, why)
}

func (h machinesHost) ReplacePaused(ctx context.Context) { h.s.Hub.ReplacePaused(ctx) }

func (h machinesHost) HostHarnesses(ctx context.Context) []string {
	return side.HostHarnesses(h.s.settings(ctx))
}

func (h machinesHost) HostedProjects(ctx context.Context, machine string) []string {
	ps, _ := h.s.q.ProjectsHostedOn(ctx, machine)
	return ps
}

func (h machinesHost) ClearPairing(ctx context.Context, machine, status string) {
	h.s.Inbox.ClearPairing(ctx, machine, status)
}
