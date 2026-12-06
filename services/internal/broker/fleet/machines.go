package fleet

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/pairing"
	txt "example.com/app/services/internal/common/text"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/eventlog"
)

// Machines are your computers as the apps see and manage them: the list, a setup code for a new one, approving or
// removing one, and where and with which agents it may work.
type Machines struct {
	q        *store.Queries
	pool     *pgxpool.Pool
	ca       *pairing.CA
	online   *computers.Online
	pairing  *Pairing
	installs *Installs
	host     MachinesHost
}

// MachinesHost is what managing computers needs from the rest of the broker.
type MachinesHost interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	// MoveRunsOff moves a computer's runs elsewhere; ReplacePaused places threads that were waiting for a computer.
	MoveRunsOff(ctx context.Context, machine, why string)
	ReplacePaused(ctx context.Context)
	// ClearPairing clears the Inbox item for a pairing that was decided.
	ClearPairing(ctx context.Context, machine, status string)
	// HostHarnesses are the coordinator's host harnesses; HostedProjects the projects whose coordinator runs on a computer.
	HostHarnesses(ctx context.Context) []string
	HostedProjects(ctx context.Context, machine string) []string
	// Runs is how many runs are going on a computer and when it last ran one, across every place that holds projects.
	Runs(ctx context.Context, machine string) (active int, last pgtype.Timestamptz)
	// EditorOn: the broker has an origin to show editors on.
	EditorOn() bool
}

func NewMachines(q *store.Queries, pool *pgxpool.Pool, ca *pairing.CA, online *computers.Online, pair *Pairing, installs *Installs, host MachinesHost) *Machines {
	return &Machines{q: q, pool: pool, ca: ca, online: online, pairing: pair, installs: installs, host: host}
}

// allowedHarnesses is what a computer has, narrowed by what you allowed there (scripts are the daemon's own runner).
func allowedHarnesses(m store.Machine, has []string) []string {
	var out []string
	for _, h := range has {
		if h == "script" || len(m.Allowed) == 0 || slices.Contains(m.Allowed, h) {
			out = append(out, h)
		}
	}
	return out
}

func (s *Machines) SetupCode(ctx context.Context, req *pb.SetupCodeCreate) (*pb.SetupCode, error) {
	role := req.Role
	if role == "" {
		role = "computer"
	}
	if role != "computer" && role != "code" && role != "capability" && role != computers.RoleCoordinator {
		return nil, wire.Errf("bad_request", "role is computer, code, capability or coordinator")
	}
	env := req.Env
	if env == "" {
		env = "dev"
	}
	name := strings.TrimSpace(req.Name)
	desc, err := checkedDescription(req.Description)
	if err != nil {
		return nil, err
	}
	code := pairing.NewCode()
	exp := time.Now().Add(10 * time.Minute)
	if err := s.q.CreateSetupCode(ctx, store.CreateSetupCodeParams{
		CodeHash: pairing.HashCode(code), Name: name, Role: role, Env: env, ExpiresAt: pgval.Tsz(exp), Description: desc,
	}); err != nil {
		return nil, err
	}
	full := code + "#" + s.ca.Fingerprint()
	unix, win := s.installs.PairCommands(full)
	return &pb.SetupCode{Code: full, Command: unix, WindowsCommand: win, ExpiresMs: exp.UnixMilli()}, nil
}

func (s *Machines) List(ctx context.Context) ([]*pb.Machine, error) {
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.Machine, 0, len(rows))
	for _, m := range rows {
		out = append(out, s.View(ctx, m))
	}
	return out, nil
}

func (s *Machines) View(ctx context.Context, m store.Machine) *pb.Machine {
	online := s.online.Is(m.ID)
	runs, last := s.host.Runs(ctx, m.ID)
	v := machinePB(m, online, runs, last)
	v.CanHost, v.HostBlocker = computers.CanHost(m, s.host.HostHarnesses(ctx))
	v.HostedProjects = s.host.HostedProjects(ctx, m.ID)
	if d := s.online.Get(m.ID); d != nil {
		v.Load = d.Load()
	}
	v.Editor = v.Editor && s.host.EditorOn()
	return v
}

func (s *Machines) Decide(ctx context.Context, who string, id, decision string) error {
	var status string
	switch decision {
	case "approve":
		status = "approved"
	case "revoke":
		status = "revoked"
	default:
		return wire.Errf("bad_request", "decision is approve or revoke")
	}
	m, err := s.q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: id, Status: status})
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	s.host.Audit(ctx, who, "machine."+decision, map[string]string{"machine": id, "name": m.Name})
	if status == "approved" {
		s.pairing.Approved(id)
	} else {
		if d := s.online.Get(id); d != nil {
			d.Conn.Close("revoked")
		}
		s.pairing.Denied(id)
		// A removed machine does not come back: its runs move now.
		s.host.MoveRunsOff(ctx, id, "the computer was removed")
	}
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.View(ctx, m)}}})
	// An approved approval item for this pairing clears from the Inbox.
	s.host.ClearPairing(ctx, id, status)
	return nil
}

// Repos is every repository a paired machine reported, by name, with the machines that have it.
func (s *Machines) Repos(ctx context.Context) (*pb.Repos, error) {
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	have := map[string][]string{}
	for _, m := range rows {
		if m.Status != "approved" {
			continue
		}
		for _, r := range computers.FactsOf(m).Repos {
			if !slices.Contains(have[r], m.ID) {
				have[r] = append(have[r], m.ID)
			}
		}
	}
	out := &pb.Repos{Repos: slices.Sorted(maps.Keys(have))}
	for _, r := range out.Repos {
		out.Items = append(out.Items, &pb.RepoItem{Repo: r, Machines: have[r]})
	}
	return out, nil
}

// Scope sets a machine's environment and allowed agents (from Add a Machine or the machine's page).
func (s *Machines) Scope(ctx context.Context, who string, id, env string, harnesses []string, hostScripts *bool) error {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	if env == "" {
		env = m.Env
	}
	if !slices.Contains([]string{"dev", "staging", "prod"}, env) {
		return wire.Errf("bad_request", "environment is dev, staging or prod")
	}
	allowed := m.Allowed
	if harnesses != nil {
		allowed = harnesses
	}
	if hostScripts != nil {
		f := computers.FactsOf(m)
		f.HostScripts = *hostScripts
		b, _ := json.Marshal(f)
		if _, err := s.pool.Exec(ctx, `UPDATE machines SET facts = $2 WHERE id = $1`, id, b); err != nil {
			return err
		}
		s.host.Audit(ctx, who, "machine.host_scripts", map[string]any{"machine": id, "on": *hostScripts})
	}
	m, err = s.q.SetMachineScope(ctx, store.SetMachineScopeParams{ID: id, Env: env, Allowed: txt.NonNil(allowed)})
	if err != nil {
		return err
	}
	s.host.Audit(ctx, who, "machine.scope", map[string]string{"machine": id, "env": env, "agents": strings.Join(allowed, ",")})
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.View(ctx, m)}}})
	go s.host.ReplacePaused(context.WithoutCancel(ctx))
	return nil
}

func machinePB(m store.Machine, online bool, running int, lastRun pgtype.Timestamptz) *pb.Machine {
	f := computers.FactsOf(m)
	activity := "off"
	if online {
		activity = "idle"
		if running > 0 {
			activity = "work"
		}
	}
	return &pb.Machine{
		Id: m.ID, Name: m.Name, Role: m.Role, Env: m.Env, Os: m.Os, Arch: m.Arch, Apps: f.Apps, Harnesses: allowedHarnesses(m, f.Harnesses),
		Repos: f.Repos, Status: m.Status, Online: online, Activity: activity, LastSeenMs: pgval.Ms(m.LastSeen), Version: m.Version,
		Sandbox: f.Sandbox, HostScripts: f.HostScripts, Commands: f.Commands, LastActiveMs: pgval.Ms(lastRun),
		Screen:   &pb.MachineScreen{Sandbox: f.Desktops, Host: f.HostScreen, HostOn: f.HostShown(), AgentsOnHost: f.AgentsOnScreen()},
		Hardware: f.Hardware, Description: f.Description, Labels: f.Labels, Editor: f.Editor, SignIns: f.SignIns,
	}
}
