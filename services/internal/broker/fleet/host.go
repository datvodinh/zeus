package fleet

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/eventlog"
)

// SetRole changes what a computer takes: threads (computer, code) or coordinators only. A capability node stays one.
// A computer that stops taking threads hands its runs to the others.
func (s *Machines) SetRole(ctx context.Context, who, id, role string) error {
	if role != "computer" && role != "code" && role != computers.RoleCoordinator {
		return wire.Errf("bad_request", "role is computer, code or coordinator")
	}
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	if m.Role == "capability" {
		return wire.Errf("bad_request", "a capability node's role does not change")
	}
	if m.Role == role {
		return nil
	}
	m, err = s.q.SetMachineRole(ctx, store.SetMachineRoleParams{ID: id, Role: role})
	if err != nil {
		return err
	}
	s.host.Audit(ctx, who, "machine.role", map[string]string{"machine": id, "role": role})
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.View(ctx, m)}}})
	if role == computers.RoleCoordinator {
		s.host.MoveRunsOff(ctx, id, "the computer runs coordinators only now")
	} else {
		go s.host.ReplacePaused(context.WithoutCancel(ctx))
	}
	return nil
}

// Changed sends the computer's row again, for a change made elsewhere (the projects it hosts).
func (s *Machines) Changed(ctx context.Context, id string) {
	if m, err := s.q.GetMachine(ctx, id); err == nil && m.Status != "revoked" {
		s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.View(ctx, m)}}})
	}
}
