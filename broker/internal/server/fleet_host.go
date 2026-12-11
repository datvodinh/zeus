package server

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/project/side"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// pairHost is what fleet's pairing needs from the broker.
type pairHost struct{ s *Server }

func (h pairHost) RequestPair(ctx context.Context, m store.Machine) { h.s.Inbox.RequestPair(ctx, m) }

func (h pairHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h pairHost) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	return h.s.machines.View(ctx, m)
}

func (h pairHost) ClearPairing(ctx context.Context, machine, status string) {
	h.s.Inbox.ClearPairing(ctx, machine, status)
}

func (h pairHost) Facts(role, description string, f *pb.Machine) []byte {
	b, _ := json.Marshal(machineFacts{
		Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(),
		HostScreen: f.GetScreen().GetHost(), Commands: computers.CheckedCommands(role, f.Commands),
		Hardware: computers.CheckedHardware(f.Hardware), Description: description, Editor: f.Editor,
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
	done := h.s.homes.Own()
	h.s.Hub.MoveRunsOff(ctx, machine, why)
	done()
	// The computers that hold projects move their own runs off it, as for a computer that stayed away.
	h.s.homes.ComputerRemoved(ctx, machine, why)
}

// ComputerRemoved has the standby pass hand on the removed computer's projects at once, not at its next tick.
func (h machinesHost) ComputerRemoved(ctx context.Context, _ string) {
	go h.s.standby.ComputerRemoved(context.WithoutCancel(ctx))
}

func (h machinesHost) ReplacePaused(ctx context.Context) { h.s.replacePaused(ctx) }

func (h machinesHost) HostHarnesses(ctx context.Context) []string {
	return side.HostHarnesses(h.s.settings(ctx))
}

// HostedProjects are the projects whose coordinator runs on a computer: those in the broker's records, and those on
// a computer, as each last said or, before it said, the one its records reached.
func (h machinesHost) HostedProjects(ctx context.Context, machine string) []string {
	ps, _ := h.s.q.ProjectsHostedOn(ctx, machine)
	for _, p := range h.s.homes.HostedOn(ctx, machine) {
		if !slices.Contains(ps, p) {
			ps = append(ps, p)
		}
	}
	return ps
}

func (h machinesHost) Runs(ctx context.Context, machine string) (int, pgtype.Timestamptz) {
	return h.s.machineRuns(ctx, machine)
}

func (h machinesHost) ClearPairing(ctx context.Context, machine, status string) {
	h.s.Inbox.ClearPairing(ctx, machine, status)
}

func (h machinesHost) EditorOn() bool { return h.s.editors.On() }
