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

// Facts are what a joining computer said, with all of it allowed: approving it takes your passkey.
func (h pairHost) Facts(role, description string, f *pb.Machine) []byte {
	b, _ := json.Marshal(machineFacts{
		Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(),
		HostScreen: f.GetScreen().GetHost(), HostOn: true, AgentsOnHost: true, Commands: computers.CheckedCommands(role, f.Commands),
		Hardware: computers.CheckedHardware(f.Hardware), Description: description, Editor: f.Editor,
		SettingsSaid: computers.CheckedSettings(f.Settings),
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
	go h.s.dropKeys(context.WithoutCancel(ctx))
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

func (h machinesHost) CloseEditors(machine string) { h.s.editors.MachineGone(machine) }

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

// pickHost is the computer a new project's coordinator runs on when you named none, "" when no computer can: the choice
// the coordinator's first turn would make (chat.hostMachine), made when the project is created so its records start on
// that computer.
func (s *Server) pickHost(ctx context.Context) string {
	harnesses := side.HostHarnesses(s.settings(ctx))
	if len(harnesses) == 0 {
		return ""
	}
	ms, err := s.q.ListMachines(ctx)
	if err != nil {
		return ""
	}
	best := ""
	for _, m := range ms {
		if ok, _ := computers.CanHost(m, harnesses[:1]); !ok || !s.online.Is(m.ID) {
			continue
		}
		if best == "" || m.Role == computers.RoleCoordinator {
			best = m.ID
		}
		if m.Role == computers.RoleCoordinator {
			break
		}
	}
	return best
}

// machineName is a computer's name, or "" when it is not one of yours.
func (s *Server) machineName(ctx context.Context, machine string) string {
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil {
		return ""
	}
	return m.Name
}
