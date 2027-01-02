// Package projects is the projects: creating and changing them, and the row each one shows in the list.
package projects

import (
	"context"
	"slices"
	"strings"

	"example.com/app/shared/common/who"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/secrets"
	"example.com/app/shared/common/text"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Host is what projects needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	// MachineOnline says whether a computer is connected; CheckHost whether it may run a coordinator.
	MachineOnline(machine string) bool
	CheckHost(ctx context.Context, machine string) error
	// HostMoved: the project's coordinator runs on another computer from now on.
	HostMoved(ctx context.Context, project, from, to string)
	// Repository checks that the broker's GitHub App reaches repo and may push to it, making it first with makeIt.
	Repository(ctx context.Context, repo string, makeIt bool) error
	// Readable checks that the broker's GitHub App reads repo for this workspace.
	Readable(ctx context.Context, repo string) error
	// ReadableSet follows repositories added in the settings: readable is all the project may read now.
	ReadableSet(ctx context.Context, who who.Identity, project string, readable []string)
	// WriteInstructions keeps the project's instructions in its repository's .zeus/instructions.md.
	WriteInstructions(ctx context.Context, project, text string) error
	// SteppedUp says the person confirmed with their passkey a moment ago; always allowing a machine needs it.
	SteppedUp(ctx context.Context, id who.Identity) bool
	// OnceWaiting are the machines of an Allow Once no thread has taken yet.
	OnceWaiting(ctx context.Context, project string) []string
	// MachinesSet follows a settings save that allowed machines or took some back: asks no longer needed fold, threads
	// on a machine that was taken back leave it, and threads that waited for a machine are placed again.
	MachinesSet(ctx context.Context, project, by string, allowed, revoked []string)
	// StopRun tells a run's computer to end it: its project is being deleted.
	StopRun(ctx context.Context, machine, run string)
}

type Service struct {
	q    *store.Queries
	log  *eventlog.Log
	host Host
	// rows paces project.changed on the projects stream.
	rows rowPacer
}

func New(q *store.Queries, log *eventlog.Log, host Host) *Service {
	return &Service{q: q, log: log, host: host}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

func (s *Service) Create(ctx context.Context, who who.Identity, p *pb.ProjectCreate) (*pb.Project, error) {
	f, err := projectFields(p.Name, p.SessionVisibility, p.Icon, p.Color)
	if err != nil {
		return nil, err
	}
	look, err := checkLook(p.Avatar)
	if err != nil {
		return nil, err
	}
	if err := checkInstructions(p.Instructions); err != nil {
		return nil, err
	}
	if p.CoordinatorMachine != "" {
		if err := s.host.CheckHost(ctx, p.CoordinatorMachine); err != nil {
			return nil, err
		}
	}
	repo, err := s.freeRepository(ctx, p.Repository)
	if err != nil {
		return nil, err
	}
	if err := s.host.Repository(ctx, repo, p.MakeRepository); err != nil {
		return nil, err
	}
	id := ids.New("p")
	if look == "" {
		look = s.pickLook(ctx, id)
	}
	machines := s.approved(ctx, p.Machines)
	if len(machines) > 0 && !s.host.SteppedUp(ctx, who) {
		return nil, &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to always allow a machine", Reason: "passkey"}
	}
	pr, err := s.q.CreateProjectScoped(ctx, store.CreateProjectScopedParams{
		ID: id, Name: f.name, Instructions: p.Instructions, Repos: []string{repo}, Machines: machines,
		SessionVisibility: f.vis, Icon: p.Icon, Color: p.Color, Avatar: look, Repository: repo,
	})
	if err != nil {
		return nil, err
	}
	if p.CoordinatorMachine != "" {
		if err := s.q.SetProjectCoordinatorMachine(ctx, store.SetProjectCoordinatorMachineParams{ID: pr.ID, CoordinatorMachine: p.CoordinatorMachine}); err != nil {
			return nil, err
		}
		pr.CoordinatorMachine = p.CoordinatorMachine
		s.host.HostMoved(ctx, pr.ID, "", p.CoordinatorMachine)
	}
	if pr.Instructions != "" {
		if err := s.host.WriteInstructions(ctx, pr.ID, pr.Instructions); err != nil {
			return nil, err
		}
	}
	s.host.Audit(ctx, who.UserID, "project.create", map[string]string{"id": pr.ID, "name": pr.Name})
	s.Changed(ctx, pr.ID, true)
	return s.Row(ctx, pr), nil
}

// updateProject writes a project's settings from the project panel, with the same rules as a new project.
func (s *Service) Update(ctx context.Context, who who.Identity, p *pb.ProjectUpdate) (*pb.Project, error) {
	old, err := s.q.GetProject(ctx, p.Id)
	if err != nil {
		return nil, wire.Missing(err, "no such project")
	}
	move := p.CoordinatorMachine != "" && p.CoordinatorMachine != old.CoordinatorMachine
	if move {
		if err := s.host.CheckHost(ctx, p.CoordinatorMachine); err != nil {
			return nil, err
		}
	}
	standby, err := s.standbyChoice(ctx, old, p)
	if err != nil {
		return nil, err
	}
	f, err := projectFields(p.Name, p.SessionVisibility, p.Icon, p.Color)
	if err != nil {
		return nil, err
	}
	look, err := checkLook(p.Avatar)
	if err != nil {
		return nil, err
	}
	if err := checkInstructions(p.Instructions); err != nil {
		return nil, err
	}
	if err := s.takeRepository(ctx, &old, p.Repository); err != nil {
		return nil, err
	}
	added, err := s.newReadable(ctx, old, p.AddReadable)
	if err != nil {
		return nil, err
	}
	if p.Instructions != old.Instructions {
		if err := s.host.WriteInstructions(ctx, p.Id, p.Instructions); err != nil {
			return nil, err
		}
	}
	repos := text.NonNil(p.Repos)
	if old.Repository != "" {
		repos = []string{old.Repository}
	}
	if look != "" {
		if err := s.q.SetProjectAvatar(ctx, store.SetProjectAvatarParams{ID: p.Id, Avatar: look}); err != nil {
			return nil, err
		}
	}
	pr, err := s.q.UpdateProject(ctx, store.UpdateProjectParams{
		ID: p.Id, Name: f.name, Instructions: p.Instructions, Repos: repos,
		SessionVisibility: f.vis, Icon: p.Icon, Color: p.Color,
	})
	if err != nil {
		return nil, err
	}
	allowed, revoked, err := s.setMachines(ctx, who, &pr, p.AllowMachines, p.RevokeMachines)
	if err != nil {
		return nil, err
	}
	if err := s.setReadable(ctx, who, &pr, added, p.RemoveReadable); err != nil {
		return nil, err
	}
	if move {
		if err := s.q.SetProjectCoordinatorMachine(ctx, store.SetProjectCoordinatorMachineParams{ID: pr.ID, CoordinatorMachine: p.CoordinatorMachine}); err != nil {
			return nil, err
		}
		pr.CoordinatorMachine = p.CoordinatorMachine
		s.keepMachine(ctx, &pr, old.CoordinatorMachine)
		s.host.Audit(ctx, who.UserID, "project.coordinator_machine", map[string]string{"id": pr.ID, "from": old.CoordinatorMachine, "to": p.CoordinatorMachine})
		s.host.HostMoved(ctx, pr.ID, old.CoordinatorMachine, p.CoordinatorMachine)
	}
	if standby != old.CoordinatorStandby {
		if err := s.q.SetProjectCoordinatorStandby(ctx, store.SetProjectCoordinatorStandbyParams{ID: pr.ID, CoordinatorStandby: standby}); err != nil {
			return nil, err
		}
		s.host.Audit(ctx, who.UserID, "project.coordinator_standby", map[string]string{"id": pr.ID, "from": old.CoordinatorStandby, "to": standby})
	}
	pr.CoordinatorStandby = standby
	s.host.Audit(ctx, who.UserID, "project.update", map[string]string{"id": pr.ID, "name": pr.Name})
	if len(allowed)+len(revoked) > 0 {
		s.host.MachinesSet(ctx, pr.ID, who.Name, allowed, revoked)
	}
	s.Changed(ctx, pr.ID, true)
	return s.Row(ctx, pr), nil
}

// checkInstructions refuses instructions that hold a secret: they are committed to the project's repository.
func checkInstructions(text string) error {
	if secrets.Match([]byte(text)) {
		return wire.Errf("secret_in_state", "the instructions hold what looks like a secret: they are kept in the project's repository, so they are refused")
	}
	return nil
}

type projectSettings struct{ name, vis string }

// projectFields checks a project's name, thread visibility and appearance keys, filling the defaults.
func projectFields(name, vis, icon, color string) (projectSettings, error) {
	f := projectSettings{name: strings.TrimSpace(name), vis: vis}
	if f.name == "" {
		return f, bad("a project needs a name")
	}
	if f.vis == "" || f.vis == "env" {
		f.vis = "project"
	}
	if !slices.Contains([]string{"tree", "project"}, f.vis) {
		return f, bad("session visibility is tree or project")
	}
	if icon != "" && !projectIcons[icon] {
		return f, bad("unknown project icon %s", icon)
	}
	if color != "" && !projectColors[color] {
		return f, bad("unknown project color %s", color)
	}
	return f, nil
}
