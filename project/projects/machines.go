package projects

import (
	"context"
	"slices"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
)

// A project runs threads on the machine its coordinator runs on and on the machines you allowed it: always (the
// project's list, kept here) or for one thread (kept with that thread). Any other machine is asked for first.

// approved keeps the approved machines of a list of Machine ids, each once.
func (s *Service) approved(ctx context.Context, ids []string) []string {
	out := []string{}
	for _, id := range ids {
		if m, err := s.q.GetMachine(ctx, id); err == nil && m.Status == "approved" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// AllowAlways puts a machine on the project's list: you answered Always Allow, there or in its settings.
func (s *Service) AllowAlways(ctx context.Context, project, machine string) {
	if err := s.q.AllowProjectMachine(ctx, store.AllowProjectMachineParams{ID: project, Machine: machine}); err != nil {
		return
	}
	s.Changed(ctx, project, true)
}

// keepMachine leaves the computer a project's coordinator moved off on the project's list: you chose it for this
// project once, and moving the coordinator takes nothing away.
func (s *Service) keepMachine(ctx context.Context, pr *store.Project, machine string) {
	if machine == "" || slices.Contains(pr.Machines, machine) {
		return
	}
	if err := s.q.AllowProjectMachine(ctx, store.AllowProjectMachineParams{ID: pr.ID, Machine: machine}); err == nil {
		pr.Machines = append(pr.Machines, machine)
	}
}

// setMachines applies the machine changes of a settings save to the project row and says what was allowed and what
// was taken back. Allowing takes the passkey: it lets every later thread run commands there without asking.
func (s *Service) setMachines(ctx context.Context, who who.Identity, pr *store.Project, allow, revoke []string) (allowed, revoked []string, err error) {
	if len(s.approved(ctx, allow)) != len(slices.Compact(slices.Sorted(slices.Values(allow)))) {
		return nil, nil, &wire.Error{Code: "not_found", Message: "That machine is not one of yours"}
	}
	allow = slices.DeleteFunc(s.approved(ctx, allow), func(m string) bool { return slices.Contains(pr.Machines, m) })
	if len(allow) > 0 && !s.host.SteppedUp(ctx, who) {
		return nil, nil, &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to always allow a machine", Reason: "passkey"}
	}
	for _, m := range allow {
		if err := s.q.AllowProjectMachine(ctx, store.AllowProjectMachineParams{ID: pr.ID, Machine: m}); err != nil {
			return nil, nil, err
		}
		pr.Machines = append(pr.Machines, m)
		s.host.Audit(ctx, who.UserID, "project.machine.always", map[string]string{"project": pr.ID, "machine": m, "from": "settings"})
	}
	if len(revoke) > 0 {
		row, err := s.q.RevokeProjectMachines(ctx, store.RevokeProjectMachinesParams{ID: pr.ID, Machines: revoke})
		if err != nil {
			return nil, nil, err
		}
		pr.Machines = row.Machines
		for _, m := range revoke {
			s.host.Audit(ctx, who.UserID, "project.machine.revoke", map[string]string{"project": pr.ID, "machine": m})
		}
	}
	return allow, revoke, nil
}

// machinesOnce are the machines one of the project's open threads may use and no other: an Allow Once a thread has,
// and one given before any thread was named that still waits for its thread.
func (s *Service) machinesOnce(ctx context.Context, p store.Project) []string {
	out, _ := s.q.MachinesOnceIn(ctx, p.ID)
	for _, m := range s.host.OnceWaiting(ctx, p.ID) {
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return slices.DeleteFunc(out, func(m string) bool { return slices.Contains(p.Machines, m) })
}
