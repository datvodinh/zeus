package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	txt "example.com/app/services/internal/common/text"
	"example.com/app/services/internal/common/wire"
)

// ---------- projects ----------

// repoList is every repository a paired machine reported.
func (s *Server) repoList(ctx context.Context) ([]string, error) {
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range rows {
		if m.Status != "approved" {
			continue
		}
		for _, r := range factsOf(m).Repos {
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// ---------- library ----------

func (s *Server) outputList(ctx context.Context, project string) (*pb.Outputs, error) {
	rows, err := s.q.ListProjectOutputs(ctx, project)
	if err != nil {
		return nil, err
	}
	out := &pb.Outputs{}
	seen := map[string]bool{}
	for _, r := range rows {
		ev := &pb.StreamEvent{}
		if jsonIn.Unmarshal(r.Body, ev) != nil || ev.GetOutputAdded().GetOutput() == nil {
			continue
		}
		o := ev.GetOutputAdded().GetOutput()
		if seen[o.Id] {
			continue
		}
		seen[o.Id] = true
		out.Outputs = append(out.Outputs, &pb.OutputItem{Output: o, Thread: r.ThreadID, ThreadTitle: r.ThreadTitle, CreatedMs: ms(r.Ts)})
	}
	return out, nil
}

// ---------- machines ----------

// scopeMachine sets a machine's environment and allowed agents (from Add a Machine or the machine's page).
func (s *Server) scopeMachine(ctx context.Context, who auth.Identity, id, env string, harnesses []string, hostScripts *bool) error {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	if env == "" {
		env = m.Env
	}
	if !slices.Contains([]string{"dev", "staging", "prod"}, env) {
		return bad("environment is dev, staging or prod")
	}
	allowed := m.Allowed
	if harnesses != nil {
		allowed = harnesses
	}
	if hostScripts != nil {
		f := factsOf(m)
		f.HostScripts = *hostScripts
		b, _ := json.Marshal(f)
		if _, err := s.pool.Exec(ctx, `UPDATE machines SET facts = $2 WHERE id = $1`, id, b); err != nil {
			return err
		}
		s.audit(ctx, who.UserID, "machine.host_scripts", map[string]any{"machine": id, "on": *hostScripts})
	}
	m, err = s.q.SetMachineScope(ctx, store.SetMachineScopeParams{ID: id, Env: env, Allowed: nonNil(allowed)})
	if err != nil {
		return err
	}
	s.audit(ctx, who.UserID, "machine.scope", map[string]string{"machine": id, "env": env, "agents": strings.Join(allowed, ",")})
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.machineView(ctx, m)}}})
	go s.replacePaused(context.WithoutCancel(ctx))
	return nil
}

// usableHarnesses is what placement may start on a machine: what it has, narrowed by what you allowed there and by
// each agent's "Runs on" list.
func usableHarnesses(m store.Machine, has []string, as []*pb.Agent) []string {
	var out []string
	for _, h := range has {
		// Scripts are the daemon's own runner, not an agent you switch on.
		if h == "script" {
			out = append(out, h)
			continue
		}
		if len(m.Allowed) > 0 && !slices.Contains(m.Allowed, h) {
			continue
		}
		if a := agentFor(as, h); a != nil && len(a.Machines) > 0 && !slices.Contains(a.Machines, m.Name) {
			continue
		}
		out = append(out, h)
	}
	return out
}

func plural(n int, w string) string {
	if n == 1 {
		return "1 " + w
	}
	return fmt.Sprintf("%d %ss", n, w)
}

func nonNil(v []string) []string { return txt.NonNil(v) }
