package side

import (
	"context"

	"example.com/app/project/chat"
	"example.com/app/project/desktops"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// FromMachine answers one request from a connected computer that belongs to the project side: its runs, the
// coordinator's turns it hosts, approvals, screens and tools. ok is false when the request is not one of them
// (sign-ins, model lists and relay answers stay with the control side).
func (s *Side) FromMachine(ctx context.Context, d *computers.Machine, req *pb.Request) (res *pb.Response, ok bool, err error) {
	if res, ok, err := s.Coordinator.FromStay(ctx, d, req); ok {
		return res, true, err
	}
	switch p := req.Params.(type) {
	case *pb.Request_Heartbeat:
		runs, stays := chat.Stays(p.Heartbeat.Runs)
		s.Hub.ReconcileRuns(ctx, d, runs)
		s.Coordinator.Tend(ctx, d, stays)
		s.Coordinator.Reconcile(ctx, d.ID, p.Heartbeat.Wakes)
		return nil, true, nil
	case *pb.Request_RunAccept:
		return nil, true, s.Hub.RunAccepted(ctx, d, p.RunAccept)
	case *pb.Request_RunEvents:
		upto, err := s.Hub.RunEvents(ctx, d, p.RunEvents)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_RunEventsAck{RunEventsAck: &pb.RunEventsAck{UptoDseq: upto}}}, true, nil
	case *pb.Request_RunFinish:
		return nil, true, s.Hub.RunFinished(ctx, d, p.RunFinish)
	case *pb.Request_ScreenFrame:
		s.Desktops.RelayFrame(ctx, p.ScreenFrame)
		return nil, true, nil
	case *pb.Request_DesktopReport:
		return nil, true, s.Desktops.Report(ctx, d, p.DesktopReport.GetDesktop())
	case *pb.Request_WakeDone, *pb.Request_CoordTool, *pb.Request_CoordEvents:
		res, err = s.Coordinator.FromMachine(ctx, d, req)
		return res, true, err
	case *pb.Request_LeaseGet:
		if p.LeaseGet.Run == "" {
			// No run: the coordinator host's model login, for the computer that runs a wake.
			res, err = s.Coordinator.FromMachine(ctx, d, req)
			return res, true, err
		}
		l, err := s.Hub.RunLease(ctx, d, p.LeaseGet)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_Lease{Lease: l}}, true, nil
	case *pb.Request_ApprovalAsk:
		dec, err := s.Inbox.Ask(ctx, d, p.ApprovalAsk)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_ApprovalDecision{ApprovalDecision: dec}}, true, nil
	case *pb.Request_UsageReport:
		s.Hub.UsageReport(ctx, p.UsageReport)
		return nil, true, nil
	case *pb.Request_LoginReport:
		if !chat.IsWake(p.LoginReport.Run) {
			return nil, false, nil
		}
		res, err = s.Coordinator.FromMachine(ctx, d, req)
		return res, true, err
	case *pb.Request_CapabilityResult:
		s.Nodes.Result(d, p.CapabilityResult)
		return nil, true, nil
	case *pb.Request_DiffReport:
		s.Forge.DiffReport(d, p.DiffReport)
		return nil, true, nil
	case *pb.Request_GitCredentialGet:
		c, err := s.Forge.GitCredential(ctx, d, p.GitCredentialGet)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_GitCredential{GitCredential: c}}, true, nil
	case *pb.Request_AgentTool:
		out, err := s.Hub.AgentTool(ctx, d, p.AgentTool)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: out}}, true, nil
	case *pb.Request_RunLines:
		ack, err := s.Hub.RunLines(ctx, d, p.RunLines)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_RunLinesAck{RunLinesAck: ack}}, true, nil
	case *pb.Request_JournalGet:
		lines, err := s.Hub.JournalGet(ctx, d, p.JournalGet)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_AgentLines{AgentLines: lines}}, true, nil
	}
	return nil, false, nil
}

// MachineOnline is a computer connecting: its runs resume, paused threads are placed again, and the coordinator's
// turns it hosts go on.
func (s *Side) MachineOnline(ctx context.Context, d *computers.Machine) {
	s.Hub.ResumeRunsOn(ctx, d)
	s.Hub.ReplacePaused(ctx)
	s.Coordinator.MachineOnline(ctx, d.ID)
}

// MachineGone is a computer's connection ending.
func (s *Side) MachineGone(ctx context.Context, machine string) {
	s.Desktops.MachineGone(ctx, machine)
	s.Coordinator.MachineGone(ctx, machine)
}

// MachineLost is a computer that stayed away: its runs move to another, and the coordinators hear which.
func (s *Side) MachineLost(ctx context.Context, machine, why string) {
	s.Coordinator.MachineLost(ctx, machine, why, s.Hub.MoveRunsOff(ctx, machine, why))
}

// StayAway names the computers that are waited for no more. What runs on one moves now, or once it comes here with its
// project (Tick).
func (s *Side) StayAway(ctx context.Context, machines []string) {
	s.away.Store(&machines)
	go s.leaveAway(ctx)
}

func (s *Side) leaveAway(ctx context.Context) {
	away := s.away.Load()
	if away == nil {
		return
	}
	for _, m := range *away {
		if !s.online.Is(m) {
			s.MachineLost(ctx, m, "the computer went offline")
		}
	}
}

// ViewerGone is an app connection ending: its screens stop, and what it drove goes back after the grace time unless
// it comes back.
func (s *Side) ViewerGone(v desktops.Viewer) {
	keys, drove := s.Desktops.ViewerGone(v)
	for _, key := range keys {
		s.Desktops.UpdateWatch(context.Background(), key)
	}
	for _, key := range drove {
		s.Desktops.StartHandBack(key)
	}
}
