package fleet

import (
	"context"
	"slices"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/wire"
)

// CanHost says whether a computer may run a project's coordinator on one of the host harnesses: approved, not a
// capability node, and it has one of them. why names what stops it for good (capability, no_agent); it is empty for a
// computer that only waits for approval.
func CanHost(m store.Machine, harnesses []string) (ok bool, why string) {
	if m.Role == "capability" {
		return false, "capability"
	}
	has := FactsOf(m).Harnesses
	if !slices.ContainsFunc(harnesses, func(h string) bool { return slices.Contains(has, h) }) {
		return false, "no_agent"
	}
	return m.Status == "approved", ""
}

// SetRole changes what a computer takes: threads (computer, code) or coordinators only. A capability node stays one.
// A computer that stops taking threads hands its runs to the others.
func (s *Machines) SetRole(ctx context.Context, who, id, role string) error {
	if role != "computer" && role != "code" && role != RoleCoordinator {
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
	if role == RoleCoordinator {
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
