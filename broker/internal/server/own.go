package server

import (
	"context"
	"time"

	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/remotedesktop"
	"example.com/app/broker/pkg/snapshots"
	"example.com/app/project/desktops"
	"example.com/app/project/side"
	"example.com/app/project/threads"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// own is the part of the project side the broker answers itself, now that it holds no project (gateway.Routed's
// Local): your agents and rules, the screens it shows, its GitHub App's repositories and the usage meters. Every
// other request of the project side names a project, a thread or a run, and its computer answers it.
type own struct{ s *Server }

func (o own) Request(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
	if w := req.GetScreenWatch(); w != nil {
		if machine, ok := remotedesktop.Machine(w.Desktop); ok {
			o.s.remote.Watch(ctx, viewer, machine, w.On)
			return nil, true, nil
		}
	}
	if w := req.GetScreenWatch(); w != nil {
		if machine, ok := snapshots.Machine(w.Desktop); ok {
			o.s.snapshots.Watch(ctx, viewer, machine, w.On)
			return nil, true, nil
		}
	}
	if c := req.GetScreenControl(); c != nil {
		if machine, ok := remotedesktop.Machine(c.Desktop); ok {
			return nil, true, o.s.remote.Drive(ctx, who, viewer, machine, c.TakeOver)
		}
	}
	switch req.Params.(type) {
	case *pb.Request_RepositoryList, *pb.Request_RuleList, *pb.Request_RuleDelete,
		*pb.Request_AgentList, *pb.Request_AgentSet, *pb.Request_AgentDelete,
		*pb.Request_ScreenWatch, *pb.Request_ScreenControl, *pb.Request_ScreenInput,
		*pb.Request_DesktopList, *pb.Request_DesktopOpen, *pb.Request_DesktopClose:
		return o.s.Side.Request(ctx, who, viewer, req)
	case *pb.Request_UsageList:
		us, err := o.usages(ctx)
		return &pb.Response{Result: &pb.Response_Usages{Usages: &pb.Usages{Usages: us}}}, true, err
	}
	if side.Answers(req) {
		return nil, true, wire.Errf("not_found", "no such project")
	}
	return nil, false, nil
}

func (o own) FromMachine(ctx context.Context, d *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
	if f := req.GetScreenFrame(); f != nil {
		if _, ok := remotedesktop.Machine(f.Desktop); ok {
			o.s.remote.Still(ctx, d.ID, f)
			return nil, true, nil
		}
	}
	if f := req.GetScreenFrame(); f != nil {
		if _, ok := snapshots.Machine(f.Desktop); ok {
			o.s.snapshots.Still(ctx, d.ID, f)
			return nil, true, nil
		}
	}
	switch p := req.Params.(type) {
	case *pb.Request_SettingsReport:
		o.s.machineSettings.Report(ctx, d, p.SettingsReport)
		return nil, true, nil
	case *pb.Request_SnapshotReport:
		o.s.snapshots.Report(ctx, d.ID, p.SnapshotReport)
		return nil, true, nil
	case *pb.Request_RemoteReport:
		o.s.remote.Report(ctx, d.ID, p.RemoteReport)
		return nil, true, nil
	case *pb.Request_ScreenFrame, *pb.Request_DesktopReport, *pb.Request_LeaseGet, *pb.Request_LoginReport:
		return o.s.Side.FromMachine(ctx, d, req)
	case *pb.Request_UsageReport:
		o.usageReport(ctx, p.UsageReport)
		return nil, true, nil
	case *pb.Request_BucketAccessGet:
		a, err := o.s.bucket.Access(ctx, d.ID)
		return &pb.Response{Result: &pb.Response_BucketAccess{BucketAccess: a}}, true, err
	}
	return nil, false, nil
}

// MachineOnline, MachineGone and MachineLost: of a computer's comings and goings only the screens it showed are the
// broker's; its runs are in the records of the computers that hold their projects.
func (o own) MachineOnline(ctx context.Context, d *computers.Machine) {
	o.s.remote.Online(ctx, d)
	o.s.snapshots.Online(ctx, d)
	o.s.machineSettings.Online(ctx, d)
}

func (o own) MachineGone(ctx context.Context, machine string) {
	o.s.Desktops.MachineGone(ctx, machine)
	o.s.remote.Gone(ctx, machine)
	o.s.snapshots.Gone(ctx, machine)
}

func (o own) MachineLost(context.Context, string, string) {}

func (o own) ViewerGone(viewer desktops.Viewer) {
	o.s.Side.ViewerGone(viewer)
	o.s.remote.ViewerGone(viewer)
	o.s.snapshots.ViewerGone(viewer)
}

// usages are the usage meters, with none of the runs against each: each computer that holds projects adds its own.
func (o own) usages(ctx context.Context) ([]*pb.Usage, error) {
	rows, err := o.s.q.ListUsage(ctx)
	if err != nil {
		return nil, err
	}
	st := o.s.settings(ctx)
	out := make([]*pb.Usage, 0, len(rows))
	for _, u := range rows {
		out = append(out, threads.UsagePB(u, 0, st.MaxParallelPerSubscription, st.DailySpendCapUsd))
	}
	return out, nil
}

// usageReport keeps a sign-in's meter a computer reported with no run, and tells the apps.
func (o own) usageReport(ctx context.Context, u *pb.UsageReport) {
	if u.GetUsage().GetLogin() == "" {
		return
	}
	resets := pgval.Tsz(time.UnixMilli(u.Usage.ResetsMs))
	if u.Usage.ResetsMs == 0 {
		resets.Valid = false
	}
	m, err := o.s.q.UpsertUsage(ctx, store.UpsertUsageParams{
		Login: u.Usage.Login, Provider: u.Usage.Provider, Utilization: u.Usage.Utilization, WindowName: u.Usage.Window, ResetsAt: resets, Status: u.Usage.Status,
		Windows: threads.WindowsJSON(u.Usage),
	})
	if err != nil {
		return
	}
	kind := "usage.updated"
	if m.Status == "limited" {
		kind = "usage.limit"
	}
	st := o.s.settings(ctx)
	o.s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "usage:" + m.Login, Kind: kind, Body: &pb.StreamEvent_Usage{Usage: &pb.UsageUpdated{Usage: threads.UsagePB(m, 0, st.MaxParallelPerSubscription, st.DailySpendCapUsd)}}})
}
