package inbox

import (
	"context"
	"slices"
	"strings"
	"time"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// The coordinator's side of machine access: what its fleet tool shows, and its request_machine tool. It learns a
// machine's apps, hardware and activity only once you allowed the machine to its project.

// MachineAccess is how a project stands with each approved machine: always, once (one of its open threads, or the
// next one, may use it) or ask.
func (s *Service) MachineAccess(ctx context.Context, project string) (map[string]string, error) {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return nil, bad("no such project")
	}
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	once, _ := s.q.MachinesOnceIn(ctx, project)
	once = append(once, s.OnceUnused(ctx, project)...)
	out := map[string]string{}
	for _, m := range rows {
		switch {
		case m.Status != "approved":
		case m.ID == pr.CoordinatorMachine || slices.Contains(pr.Machines, m.ID) || m.Role == "capability":
			out[m.ID] = "always"
		case slices.Contains(once, m.ID):
			out[m.ID] = "once"
		default:
			out[m.ID] = "ask"
		}
	}
	return out, nil
}

// FleetFor is the coordinator's fleet tool: every approved machine with its access, and the rest of what is known
// about it only where the project may use it.
func (s *Service) FleetFor(ctx context.Context, project string, ms []*pb.Machine) (map[string]any, error) {
	access, err := s.MachineAccess(ctx, project)
	if err != nil {
		return nil, err
	}
	return fleetRows(access, ms), nil
}

// fleetRows is the fleet tool's answer for the machines access names, by Machine id.
func fleetRows(access map[string]string, ms []*pb.Machine) map[string]any {
	list := []map[string]any{}
	for _, m := range ms {
		a, ok := access[m.Id]
		if !ok {
			continue
		}
		row := map[string]any{"name": m.Name, "os": m.Os, "online": m.Online, "access": a}
		if a == "ask" {
			list = append(list, row)
			continue
		}
		row["role"], row["activity"], row["apps"] = m.Role, m.Activity, m.Apps
		// What you wrote about the computer, and what it has: for the coordinator to read, not a rule for placing work.
		if m.Description != "" {
			row["description"] = m.Description
		}
		if len(m.Labels) > 0 {
			row["labels"] = m.Labels
		}
		if h := m.Hardware; h != nil {
			row["hardware"] = map[string]any{"cpu": h.Cpu, "cores": h.Cores, "memory_gb": h.MemoryBytes >> 30, "disk_gb": h.DiskBytes >> 30, "gpu": h.Gpu}
		}
		list = append(list, row)
	}
	return map[string]any{
		"machines": list,
		"how":      "access always: threads run there. once: one thread may. ask: closed to this project; request_machine asks the person, and a thread that fits nowhere else asks by itself.",
	}
}

// RequestMachines is the coordinator's request_machine tool: it asks you to let the project use up to 4 machines,
// named as fleet names them. A machine you refused is not asked for again until you have written in the chat since.
func (s *Service) RequestMachines(ctx context.Context, project string, names []string) (map[string]any, error) {
	if len(names) == 0 || len(names) > 4 {
		return nil, bad("machines is a list of 1 to 4 machine names")
	}
	access, err := s.MachineAccess(ctx, project)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	var ask []store.Machine
	var asked []string
	skipped := map[string]string{}
	for _, name := range names {
		i := slices.IndexFunc(rows, func(m store.Machine) bool {
			return strings.EqualFold(m.Name, strings.TrimSpace(name)) && access[m.ID] != ""
		})
		if i < 0 {
			return nil, bad("no machine named %s: fleet lists them", name)
		}
		m := rows[i]
		no, at := s.MachineRefused(ctx, project, m.ID)
		switch {
		case access[m.ID] != "ask":
			skipped[m.Name] = "already allowed (" + access[m.ID] + ")"
		case s.MachineAsked(ctx, project, m.ID):
			skipped[m.Name] = "already asked: the person has not answered yet"
		case no && !s.spokeSince(ctx, project, at):
			skipped[m.Name] = "the person said no: ask again only when they bring it up"
		default:
			ask = append(ask, m)
			asked = append(asked, m.Name)
		}
	}
	out := map[string]any{"asked": asked, "skipped": skipped}
	if len(ask) == 0 {
		return out, nil
	}
	q, err := s.AskMachines(ctx, project, "", "coordinator", ask)
	if err != nil {
		return nil, err
	}
	if q != nil {
		out["question"] = q.Id
		out["note"] = "The person answers in the app; the answer arrives as a wake. Until then the machine is closed to this project."
	}
	return out, nil
}

// spokeSince says the person wrote in the project's chat after a moment.
func (s *Service) spokeSince(ctx context.Context, project string, at time.Time) bool {
	var yes bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM wakes WHERE project_id = $1 AND kind = 'chat.message' AND created_at > $2)`, project, at).Scan(&yes)
	return err == nil && yes
}
