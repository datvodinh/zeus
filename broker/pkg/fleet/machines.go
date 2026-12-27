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

	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/common"
	"example.com/app/shared/common/ids"
	txt "example.com/app/shared/common/text"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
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
	// ComputerRemoved hands on the projects whose records a removed computer held, in the background.
	ComputerRemoved(ctx context.Context, machine string)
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
	// RemoteDesktop is a computer's remote desktop as the broker knows it now, nil when it has none.
	RemoteDesktop(machine string, f computers.Facts, online bool) *pb.RemoteDesktop
	// ScreenSnapshots is where the pictures of a computer's own screen stand, nil when its daemon does not say.
	ScreenSnapshots(machine string, f computers.Facts, online bool) *pb.ScreenSnapshots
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
	name := strings.TrimSpace(req.Name)
	desc, err := checkedDescription(req.Description)
	if err != nil {
		return nil, err
	}
	if why := s.installs.Refusal(); why != "" {
		return nil, wire.Errf("failed_precondition", "%s", why)
	}
	code := pairing.NewCode()
	exp := time.Now().Add(10 * time.Minute)
	id := ids.New("sc")
	if err := s.q.CreateSetupCode(ctx, store.CreateSetupCodeParams{
		CodeHash: pairing.HashCode(code), Name: name, Role: role, ExpiresAt: pgval.Tsz(exp), Description: desc, ID: pgval.PText(id),
	}); err != nil {
		return nil, err
	}
	emitCode(ctx, s.host.Emit, &pb.SetupCode{Id: id, State: stateWaiting, ExpiresMs: exp.UnixMilli()})
	full := code + "#" + s.ca.Fingerprint()
	unix, win := s.installs.PairCommands(full)
	return &pb.SetupCode{Code: full, Command: unix, WindowsCommand: win, ExpiresMs: exp.UnixMilli(), Id: id, State: stateWaiting}, nil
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
	v.Screen.Remote = s.host.RemoteDesktop(m.ID, computers.FactsOf(m), online)
	v.Screen.Snapshots = s.host.ScreenSnapshots(m.ID, computers.FactsOf(m), online)
	v.CanHost, v.HostBlocker = computers.CanHost(m, s.host.HostHarnesses(ctx))
	v.HostedProjects = s.host.HostedProjects(ctx, m.ID)
	if d := s.online.Get(m.ID); d != nil {
		v.Load = d.Load()
		if items := d.Setup(); len(items) > 0 {
			v.Setup = s.installs.Setup(items, m.Os)
		}
		if to := computers.FactsOf(m).UpdateTo; to != "" {
			v.Setup = append([]*pb.SetupItem{s.installs.updateItem(to, m.Os)}, v.Setup...)
		}
	}
	v.Editor = v.Editor && s.host.EditorOn()
	v.Settings = computers.SettingsView(m.Role, computers.FactsOf(m), s.host.EditorOn())
	return v
}

func (s *Machines) Decide(ctx context.Context, who string, id, decision string) error {
	var (
		status string
		m      store.Machine
		err    error
	)
	switch decision {
	case "approve":
		status = "approved"
		m, err = s.approve(ctx, id)
	case "revoke":
		status = "revoked"
		m, err = s.q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: id, Status: status})
	default:
		return wire.Errf("bad_request", "decision is approve or revoke")
	}
	if err != nil {
		return err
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
		s.host.MoveRunsOff(ctx, id, "the machine was removed")
		s.host.ComputerRemoved(ctx, id)
	}
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.View(ctx, m)}}})
	// An approved approval item for this pairing clears from the Inbox.
	s.host.ClearPairing(ctx, id, status)
	return nil
}

// approve lets a computer in that is waiting for you. One whose pairing ended is refused: nothing waits for the
// answer, so it pairs again with a new code.
func (s *Machines) approve(ctx context.Context, id string) (store.Machine, error) {
	cur, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return cur, wire.Errf("not_found", "no such machine")
	}
	if !approvable(cur.Status) {
		return cur, wire.Errf("conflict", "this machine is not waiting for approval; run a new setup command on it")
	}
	m, err := s.q.ApproveMachine(ctx, id)
	if err != nil {
		return m, wire.Errf("conflict", "this machine is not waiting for approval; run a new setup command on it")
	}
	return m, nil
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

// Scope sets a machine's allowed agents (from Add a Machine or the machine's page).
func (s *Machines) Scope(ctx context.Context, who string, id string, harnesses []string, hostScripts *bool) error {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	allowed := m.Allowed
	if harnesses != nil {
		allowed = harnesses
	}
	if hostScripts != nil {
		patch, _ := json.Marshal(map[string]any{"hostScripts": *hostScripts})
		if _, err := s.q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: id, Patch: patch}); err != nil {
			return err
		}
		s.host.Audit(ctx, who, "machine.host_scripts", map[string]any{"machine": id, "on": *hostScripts})
	}
	m, err = s.q.SetMachineScope(ctx, store.SetMachineScopeParams{ID: id, Allowed: txt.NonNil(allowed)})
	if err != nil {
		return err
	}
	s.host.Audit(ctx, who, "machine.scope", map[string]string{"machine": id, "agents": strings.Join(allowed, ",")})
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
		Id: m.ID, Name: m.Name, Role: m.Role, Os: m.Os, Arch: m.Arch, Apps: f.Apps, Harnesses: allowedHarnesses(m, f.Harnesses),
		Repos: f.Repos, Status: m.Status, Online: online, Activity: activity, LastSeenMs: pgval.Ms(m.LastSeen), Version: m.Version,
		Sandbox: f.Sandbox, HostScripts: f.HostScripts, Commands: f.Commands, LastActiveMs: pgval.Ms(lastRun),
		Screen:   &pb.MachineScreen{Sandbox: f.Desktops, Host: f.HostScreen, HostOn: f.HostShown(), AgentsOnHost: f.AgentsOnScreen()},
		Hardware: f.Hardware, Description: f.Description, Labels: f.Labels, Editor: f.Editor, SignIns: f.SignIns,
		Fingerprint: common.MachineFingerprint(m.PublicKey),
	}
}
