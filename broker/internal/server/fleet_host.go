package server

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/project/side"
	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// pairHost is what fleet's pairing needs from the broker.
type pairHost struct{ s *Server }

func (h pairHost) RequestPair(ctx context.Context, m store.Machine) { h.s.cards.Request(ctx, m) }

func (h pairHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h pairHost) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	return h.s.machines.View(ctx, m)
}

func (h pairHost) ClearPairing(ctx context.Context, machine, status string) {
	h.s.cards.Clear(ctx, machine, status)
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

// MoveRunsOff has the computers that hold projects move their runs off a removed computer, as for one that stayed
// away.
func (h machinesHost) MoveRunsOff(ctx context.Context, machine, why string) {
	h.s.homes.ComputerRemoved(ctx, machine, why)
}

// ComputerRemoved has the standby pass hand on the removed computer's projects at once, not at its next tick, and
// deletes its keys to the bucket.
func (h machinesHost) ComputerRemoved(ctx context.Context, machine string) {
	go h.s.standby.ComputerRemoved(context.WithoutCancel(ctx))
	go h.s.bucket.Revoke(context.WithoutCancel(ctx), machine)
	h.s.snapshots.Forget(context.WithoutCancel(ctx), machine)
}

func (h machinesHost) ReplacePaused(ctx context.Context) { h.s.replacePaused(ctx) }

func (h machinesHost) HostHarnesses(ctx context.Context) []string {
	return side.HostHarnesses(h.s.settings(ctx))
}

// HostedProjects are the projects whose coordinator runs on a computer, as each project's computer last said or,
// before it said, the one its records reached.
func (h machinesHost) HostedProjects(ctx context.Context, machine string) []string {
	return h.s.homes.HostedOn(ctx, machine)
}

func (h machinesHost) Runs(ctx context.Context, machine string) (int, pgtype.Timestamptz) {
	return h.s.machineRuns(ctx, machine)
}

func (h machinesHost) ClearPairing(ctx context.Context, machine, status string) {
	h.s.cards.Clear(ctx, machine, status)
}

func (h machinesHost) EditorOn() bool { return h.s.editors.On() }

// For the remote desktop: Changed sends a computer's current row to the apps, RemoteDesktop is its part of it.
func (h machinesHost) Changed(ctx context.Context, machine string) {
	h.s.machines.Changed(ctx, machine)
}

func (h machinesHost) RemoteDesktop(machine string, f computers.Facts, online bool) *pb.RemoteDesktop {
	return h.s.remote.View(machine, f, online)
}

func (h machinesHost) ScreenSnapshots(machine string, f computers.Facts, online bool) *pb.ScreenSnapshots {
	return h.s.snapshots.View(machine, f, online)
}

// cardsHost is what the pair cards need from the rest of the broker.
type cardsHost struct{ controlHost }

func (h cardsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h cardsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h cardsHost) SteppedUp(ctx context.Context, id who.Identity) bool {
	return h.s.auth.SteppedUp(ctx, id)
}
