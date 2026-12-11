package chat

import (
	"context"
	"strings"
	"time"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Loop hands each project's queued wakes to the computer that runs its coordinator, one running wake per project.
// A project whose computer is away keeps its wakes queued until it is back.
func (s *Coordinator) Loop(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wakeKick:
		case <-t.C:
		}
		projects, err := s.q.WaitingProjects(ctx)
		if err != nil {
			continue
		}
		for _, project := range projects {
			for s.handWake(ctx, project) {
			}
		}
	}
}

// handWake starts the project's next wake on its coordinator computer; false when there is nothing to start.
func (s *Coordinator) handWake(ctx context.Context, project string) bool {
	d := s.hostMachine(ctx, project)
	if d == nil {
		return false
	}
	w, err := s.q.ClaimWakeOf(ctx, project)
	if err != nil {
		return false
	}
	wk, err := s.buildWake(ctx, w)
	if err != nil {
		_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "failed"})
		return true
	}
	s.mu.Lock()
	s.inflight[w.ID] = d.ID
	s.mu.Unlock()
	s.wakes.Store(w.ID, &wakeTurn{kind: w.Kind, start: time.Now()})
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_Wake{Wake: wk}}); err != nil {
		s.mu.Lock()
		delete(s.inflight, w.ID)
		s.mu.Unlock()
		s.wakes.Delete(w.ID)
		_ = s.q.RequeueWake(ctx, w.ID)
		return false
	}
	s.coordWorking(ctx, w.ProjectID, w.ID, true)
	return false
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
			return s.online.Get(m.ID)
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
		d := s.online.Get(m.ID)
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

// FromMachine takes a coordinator method from a paired computer's socket. Only the computer that runs a wake speaks
// for it: its tools, its live output, its end, the host's model login and the host's own sign-in.
func (s *Coordinator) FromMachine(ctx context.Context, d *computers.Machine, req *pb.Request) (*pb.Response, error) {
	switch p := req.Params.(type) {
	case *pb.Request_WakeDone:
		if !s.runs(d.ID, p.WakeDone.Wake) {
			return nil, wire.Errf("forbidden", "this computer does not run that wake")
		}
	case *pb.Request_CoordTool:
		if !s.runs(d.ID, p.CoordTool.Wake) {
			return nil, wire.Errf("forbidden", "this computer does not run that wake")
		}
	case *pb.Request_CoordEvents:
		if !s.runs(d.ID, p.CoordEvents.Wake) {
			return nil, nil
		}
	case *pb.Request_LeaseGet:
		if !s.runs(d.ID, "") {
			return nil, wire.Errf("forbidden", "this computer runs no coordinator turn")
		}
	case *pb.Request_LoginReport:
		// The sign-in outlives the wake that started it: the wake names the project, and the project its computer.
		w, err := s.q.GetWake(ctx, p.LoginReport.Run)
		if err != nil {
			return nil, wire.Errf("forbidden", "no such wake")
		}
		if pr, err := s.q.GetProject(ctx, w.ProjectID); err != nil || pr.CoordinatorMachine != d.ID {
			return nil, wire.Errf("forbidden", "this computer does not run that project's coordinator")
		}
	}
	return s.handleCoord(ctx, d.ID, req)
}

// IsWake says whether an id a daemon sent as a run names a coordinator wake.
func IsWake(id string) bool { return strings.HasPrefix(id, "wk_") }

// runs says whether the computer runs the wake now; with no wake, whether it runs any.
func (s *Coordinator) runs(machine, wake string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if wake != "" {
		return s.inflight[wake] == machine
	}
	for _, m := range s.inflight {
		if m == machine {
			return true
		}
	}
	return false
}

// MachineOnline starts what waited for a computer, and its projects show their coordinator is back. A project that
// has no computer yet takes one now and does not wait for its first message, so the place that held it for want of
// a computer can let it go.
func (s *Coordinator) MachineOnline(ctx context.Context, machine string) {
	s.TakeHosts(ctx)
	s.kickWakes()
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
	s.kickWakes()
}

// MachineGone puts the wakes a computer was running back in the queue: they wait for it.
func (s *Coordinator) MachineGone(ctx context.Context, machine string) {
	s.mu.Lock()
	var lost []string
	for id, m := range s.inflight {
		if m == machine {
			lost = append(lost, id)
			delete(s.inflight, id)
			s.replied.Delete(id)
			s.wakes.Delete(id)
		}
	}
	s.mu.Unlock()
	for _, id := range lost {
		_ = s.q.RequeueWake(ctx, id)
		if w, err := s.q.GetWake(ctx, id); err == nil {
			s.coordWorking(ctx, w.ProjectID, w.ID, false)
		}
	}
	s.hostedChanged(ctx, machine)
}

// TakeHost gives a project with no computer, or whose computer was removed, the one its coordinator would take.
// False when no computer can take it now.
func (s *Coordinator) TakeHost(ctx context.Context, project string) bool {
	return s.hostMachine(ctx, project) != nil
}
