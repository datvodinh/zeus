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

const (
	// sweepEvery is how often Loop looks for a wake that is running for nobody.
	sweepEvery = 30 * time.Second
	// lostAfter is how many heartbeats in a row must leave a turn out before it counts as lost: one written just
	// before the turn arrived is answered after it.
	lostAfter = 2
)

// Loop hands each project's queued wakes to the computer that runs its coordinator, one running wake per project.
// A project whose computer is away keeps its wakes queued until it is back.
func (s *Coordinator) Loop(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	swept, looked := time.Now(), time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wakeKick:
		case <-t.C:
		}
		if time.Since(swept) >= sweepEvery {
			swept = time.Now()
			s.sweep(ctx)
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
		for s.handWake(ctx, project) {
		}
	}
}

// handWake starts the project's next wake on its coordinator computer; false when there is nothing to start.
func (s *Coordinator) handWake(ctx context.Context, project string) bool {
	d := s.hostMachine(ctx, project)
	if d == nil {
		return false
	}
	if yes, err := s.journaled(ctx, project, d.ID); yes || err != nil {
		if err == nil {
			s.giveWake(ctx, project, d)
		}
		return false
	}
	if err := s.forget(ctx, project); err != nil {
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
	t := s.handOut(w, d.ID)
	s.coordWorking(ctx, w.ProjectID, w.ID, true)
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_Wake{Wake: wk}}); err != nil {
		s.giveBack(ctx, func(_ string, o *wakeTurn) bool { return o == t })
	}
	return false
}

// handOut makes the turn a computer speaks for from now on.
func (s *Coordinator) handOut(w store.Wake, machine string) *wakeTurn {
	t := &wakeTurn{machine: machine, attempt: w.Attempts, kind: w.Kind, start: time.Now()}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turns[w.ID] = t
	return t
}

// giveBack forgets the turns that are lost and queues their wakes again, each to be handed out as a new turn.
func (s *Coordinator) giveBack(ctx context.Context, lost func(wake string, t *wakeTurn) bool) {
	s.mu.Lock()
	var wakes []string
	for wake, t := range s.turns {
		if lost(wake, t) {
			wakes = append(wakes, wake)
			delete(s.turns, wake)
		}
	}
	s.mu.Unlock()
	for _, wake := range wakes {
		_ = s.q.RequeueWake(ctx, wake)
		if w, err := s.q.GetWake(ctx, wake); err == nil {
			s.coordWorking(ctx, w.ProjectID, w.ID, false)
		}
	}
}

// Reconcile hears from a computer which turns it runs. One it was given and leaves out is gone there (the wake never
// arrived, or its daemon started again), and nothing else would end it: the computer is connected.
func (s *Coordinator) Reconcile(ctx context.Context, machine string, runs *pb.MachineWakes) {
	if runs == nil {
		return // an older daemon does not say
	}
	has := map[string]int32{}
	for _, w := range runs.Wakes {
		has[w.Wake] = w.Attempt
	}
	s.giveBack(ctx, func(wake string, t *wakeTurn) bool {
		if t.machine != machine {
			return false
		}
		if has[wake] == t.attempt {
			t.unheard = 0
			return false
		}
		t.unheard++
		return t.unheard >= lostAfter
	})
}

// sweep queues a wake again that the records show running while no computer runs it: writing its end failed, and its
// project runs one wake at a time. It takes two looks in a row, since a turn ends in memory before it does there.
func (s *Coordinator) sweep(ctx context.Context) {
	held, err := s.held(ctx)
	if err != nil {
		return
	}
	running, err := s.q.RunningWakes(ctx, held)
	if err != nil {
		return
	}
	adrift := map[string]bool{}
	for _, wake := range running {
		switch {
		case s.turn(wake) != nil:
		case s.adrift[wake]:
			_ = s.q.RequeueWake(ctx, wake)
		default:
			adrift[wake] = true
		}
	}
	s.adrift = adrift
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
// for it, and only for the hand-out it runs: its tools, its live output, its end and the host's own sign-in. What was
// begun is carried through when the connection it came on ends: the computer asks again on the next one.
func (s *Coordinator) FromMachine(ctx context.Context, d *computers.Machine, req *pb.Request) (*pb.Response, error) {
	whole := context.WithoutCancel(ctx)
	switch p := req.Params.(type) {
	case *pb.Request_WakeDone:
		t := s.turnOf(d.ID, p.WakeDone.Wake, p.WakeDone.Attempt)
		if t == nil {
			return nil, errNoWake
		}
		return nil, s.wakeDone(whole, t, p.WakeDone)
	case *pb.Request_CoordTool:
		t := s.turnOf(d.ID, p.CoordTool.Wake, p.CoordTool.Attempt)
		if t == nil {
			return nil, errNoWake
		}
		res, err := t.once(ctx, p.CoordTool.Call, func() (string, error) { return s.coordTool(whole, t, p.CoordTool) })
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_CoordToolResult{CoordToolResult: &pb.CoordToolResult{ResultJson: res}}}, nil
	case *pb.Request_CoordEvents:
		t := s.turnOf(d.ID, p.CoordEvents.Wake, p.CoordEvents.Attempt)
		if t == nil {
			return nil, errNoWake
		}
		return nil, s.coordEvents(whole, t, p.CoordEvents)
	case *pb.Request_LoginReport:
		// The sign-in outlives the wake that started it: the wake names the project, and the project its computer.
		w, err := s.q.GetWake(ctx, p.LoginReport.Run)
		if err != nil {
			return nil, wire.Errf("forbidden", "no such wake")
		}
		if pr, err := s.q.GetProject(ctx, w.ProjectID); err != nil || pr.CoordinatorMachine != d.ID {
			return nil, wire.Errf("forbidden", "this computer does not run that project's coordinator")
		}
		s.Logins.CoordinatorReport(ctx, p.LoginReport)
		if p.LoginReport.Done && p.LoginReport.Ok {
			s.backOnPrimary(ctx)
		}
		return nil, nil
	}
	return nil, wire.Errf("forbidden", "%s is not a coordinator method", req.Method)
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

// MachineGone puts the wakes a computer was running back in the queue: they wait for it.
func (s *Coordinator) MachineGone(ctx context.Context, machine string) {
	s.giveBack(ctx, func(_ string, t *wakeTurn) bool { return t.machine == machine })
	s.show(ctx, machine, false)
	s.hostedChanged(ctx, machine)
}

// TakeHost gives a project with no computer, or whose computer was removed, the one its coordinator would take.
// False when no computer can take it now.
func (s *Coordinator) TakeHost(ctx context.Context, project string) bool {
	return s.hostMachine(ctx, project) != nil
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
