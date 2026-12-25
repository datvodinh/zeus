package chat

import (
	"context"
	"strings"
	"time"

	"example.com/app/project/threads"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Loop gives each project's coordinator its next wake, one at a time, and looks after those that are at work. A project
// whose computer is away keeps its wakes queued until it is back.
func (s *Coordinator) Loop(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	looked := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wakeKick:
		case <-t.C:
		}
		passed := time.Since(looked)
		looked = time.Now()
		s.pass(ctx, passed)
	}
}

// pass looks after the coordinators that are at work, for whom so much time has passed, and gives the others their next
// wake.
func (s *Coordinator) pass(ctx context.Context, passed time.Duration) {
	s.watch(ctx, passed)
	projects, err := s.q.WaitingProjects(ctx)
	if err != nil {
		return
	}
	for _, project := range projects {
		if d := s.hostMachine(ctx, project); d != nil {
			s.giveWake(ctx, project, d)
		}
	}
}

// takes is a computer that is there and can have a coordinator, or nil. One with an older version of the app cannot
// before it has updated itself.
func (s *Coordinator) takes(m *store.Machine) *computers.Machine {
	if !computers.FactsOf(*m).AllAgents {
		return nil
	}
	return s.online.Get(m.ID)
}

// hostMachine is the computer that runs a project's coordinator, or nil while it is away. A project keeps its
// computer. One with none yet, or whose computer was removed, takes the first connected computer that has the
// host's harness: one paired as a coordinator before the others, the longest paired first.
func (s *Coordinator) hostMachine(ctx context.Context, project string) *computers.Machine {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return nil
	}
	if pr.CoordinatorMachine != "" {
		if m, err := s.q.GetMachine(ctx, pr.CoordinatorMachine); err == nil && m.Status == "approved" {
			return s.takes(&m)
		}
	}
	harness := "claude-code"
	cs, _ := s.q.GetCoordinatorState(ctx, project)
	if hosts := s.host.Settings(ctx).CoordinatorHosts; len(hosts) > 0 {
		harness = hosts[min(int(cs.HostIndex), len(hosts)-1)].Harness
	}
	ms, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil
	}
	var best *computers.Machine
	for _, m := range ms {
		if ok, _ := computers.CanHost(m, []string{harness}); !ok {
			continue
		}
		d := s.takes(&m)
		if d == nil {
			continue
		}
		if best == nil || m.Role == computers.RoleCoordinator {
			best = d
		}
		if m.Role == computers.RoleCoordinator {
			break
		}
	}
	if best == nil {
		return nil
	}
	if err := s.q.SetProjectCoordinatorMachine(ctx, store.SetProjectCoordinatorMachineParams{ID: project, CoordinatorMachine: best.ID}); err != nil {
		return nil
	}
	// The host's session lives on the computer that ran it: a new computer starts a new one, with the context pack.
	if cs.HostSession != "" {
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: project, HostIndex: cs.HostIndex, HostSession: "", SwitchedUntil: cs.SwitchedUntil})
	}
	s.logger.Info("coordinator machine", "project", project, "machine", best.ID)
	s.host.HostChanged(ctx, project, pr.CoordinatorMachine, best.ID)
	return best
}

// LoginReport takes how a coordinator's host signs in, from the computer that has the coordinator. The sign-in outlives
// the wake that started it, which it names as its run: the wake names the project, and the project its computer.
func (s *Coordinator) LoginReport(ctx context.Context, d *computers.Machine, p *pb.LoginReport) error {
	w, err := s.q.GetWake(ctx, p.Run)
	if err != nil {
		return wire.Errf("forbidden", "no such wake")
	}
	if pr, err := s.q.GetProject(ctx, w.ProjectID); err != nil || pr.CoordinatorMachine != d.ID {
		return wire.Errf("forbidden", "this machine does not run that project's coordinator")
	}
	s.Logins.CoordinatorReport(ctx, p)
	if p.Done && p.Ok {
		s.backOnPrimary(ctx)
	}
	return nil
}

// IsWake says whether an id a daemon sent as a run names a coordinator wake.
func IsWake(id string) bool { return strings.HasPrefix(id, "wk_") }

// MachineOnline starts what waited for a computer, and its projects show their coordinator is back. A project that
// has no computer yet takes one now and does not wait for its first message, so the place that held it for want of
// a computer can let it go.
func (s *Coordinator) MachineOnline(ctx context.Context, machine string) {
	s.TakeHosts(ctx)
	s.show(ctx, machine, true)
	s.KickWakes()
	s.hostedChanged(ctx, machine)
}

// TakeHosts gives each project that has no computer the one its coordinator would take, when there is one now: a
// computer connected, was approved, or was given what a coordinator needs.
func (s *Coordinator) TakeHosts(ctx context.Context) {
	waiting, err := s.q.ProjectsHostedOn(ctx, "")
	if err != nil {
		return
	}
	for _, p := range waiting {
		s.hostMachine(ctx, p)
	}
}

// hostedChanged sends the rows of the projects a computer hosts: their coordinator came back or went away.
func (s *Coordinator) hostedChanged(ctx context.Context, machine string) {
	ps, _ := s.q.ProjectsHostedOn(ctx, machine)
	for _, p := range ps {
		s.host.HostChanged(ctx, p)
	}
}

// HostMoved: you moved a project to another computer. Its host session stayed behind, so the next turn starts a new
// one there with the context pack.
func (s *Coordinator) HostMoved(ctx context.Context, project string) {
	if cs, err := s.q.GetCoordinatorState(ctx, project); err == nil && cs.HostSession != "" {
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: project, HostIndex: cs.HostIndex, HostSession: "", SwitchedUntil: cs.SwitchedUntil})
	}
	s.KickWakes()
}

// MachineGone: the coordinators on a computer wait for it.
func (s *Coordinator) MachineGone(ctx context.Context, machine string) {
	s.show(ctx, machine, false)
	s.hostedChanged(ctx, machine)
}

// backOnPrimary: once the coordinator signed in for its first host, the projects in these records that passed over
// it go back to it. The records keep each project's host, so the side that holds them does it, wherever that is.
func (s *Coordinator) backOnPrimary(ctx context.Context) {
	hosts := s.host.Settings(ctx).CoordinatorHosts
	if len(hosts) == 0 || hosts[0].Harness != "opencode" || threads.ProviderOf(hosts[0].Harness, hosts[0].Model) != "openai" {
		return
	}
	prs, err := s.q.ListProjects(ctx)
	if err != nil {
		return
	}
	for _, p := range prs {
		cs, err := s.q.GetCoordinatorState(ctx, p.ID)
		if err != nil || cs.HostIndex == 0 {
			continue
		}
		if s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: p.ID}) != nil {
			continue
		}
		s.host.Emit(ctx, eventlog.ChatStream(p.ID), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: &pb.HostChanged{
			Harness: hosts[0].Harness, Model: hosts[0].Model, Reason: "signed_in",
		}}})
	}
}
