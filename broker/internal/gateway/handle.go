package gateway

import (
	"context"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func endsWithTheSocket(req *pb.Request) bool {
	switch req.Params.(type) {
	case *pb.Request_Subscribe, *pb.Request_ScreenWatch, *pb.Request_ScreenControl, *pb.Request_ScreenInput,
		*pb.Request_RemoteWatch, *pb.Request_RemoteAnswer:
		return true
	}
	return false
}

func (a *session) handle(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	if !endsWithTheSocket(req) {
		ctx = context.WithoutCancel(ctx)
	}
	s := a.s
	switch p := req.Params.(type) {
	case *pb.Request_Subscribe:
		return nil, a.subscribe(ctx, p.Subscribe)
	case *pb.Request_Unsubscribe:
		a.unsubscribe(p.Unsubscribe.Streams)
		return nil, nil
	case *pb.Request_RelayCall:
		res, err := s.Relay.Call(ctx, a.who.UserID, p.RelayCall)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_RelayResult{RelayResult: res}}, nil
	case *pb.Request_ModelsList:
		m, err := s.Models.List(ctx, p.ModelsList.Harness, p.ModelsList.Refresh)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Models{Models: m}}, nil
	case *pb.Request_SignInStart:
		return nil, s.Logins.Start(ctx, a.who.UserID, p.SignInStart)
	case *pb.Request_SignInClose:
		return nil, s.Logins.Close(ctx, a.who.UserID, p.SignInClose)
	case *pb.Request_SetupCodeCreate:
		sc, err := s.host.CreateSetupCode(ctx, p.SetupCodeCreate)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_SetupCode{SetupCode: sc}}, nil
	case *pb.Request_MachineList:
		ms, err := s.host.Machines(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Machines{Machines: &pb.Machines{Machines: ms}}}, nil
	case *pb.Request_RemoteWatch:
		live, err := s.host.RemoteWatch(ctx, a, p.RemoteWatch)
		if err != nil || live == nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ScreenLive{ScreenLive: live}}, nil
	case *pb.Request_RemoteAnswer:
		return nil, s.host.RemoteAnswer(ctx, a, p.RemoteAnswer)
	case *pb.Request_MachineDecide:
		md := p.MachineDecide
		if md.Decision == "update" && md.RemoteDesktop != nil {
			if err := s.host.SetRemoteDesktop(ctx, a.who, md.Machine, *md.RemoteDesktop); err != nil {
				return nil, err
			}
		}
		if md.Decision == "update" && md.ScreenSnapshots != nil {
			if err := s.host.SetScreenSnapshots(ctx, a.who, md.Machine, *md.ScreenSnapshots); err != nil {
				return nil, err
			}
		}
		if md.Decision == "update" && md.Settings != nil {
			if err := s.host.SetMachineSettings(ctx, a.who, md.Machine, md.Settings); err != nil {
				return nil, err
			}
		}
		// An approved computer is trusted with runs and secrets, so a stolen session cookie must not approve its own.
		if md.Decision == "approve" && !s.host.SteppedUp(ctx, a.who) {
			return nil, &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to approve a new machine", Reason: "passkey"}
		}
		if md.Role != "" && (md.Decision == "update" || md.Decision == "approve") {
			if err := s.host.SetMachineRole(ctx, a.who, md.Machine, md.Role); err != nil {
				return nil, err
			}
		}
		if md.Decision == "update" && (md.HostScreen != nil || md.AgentsOnHost != nil) {
			if err := s.host.SetHostScreen(ctx, a.who, md.Machine, md.HostScreen, md.AgentsOnHost); err != nil {
				return nil, err
			}
		}
		if md.Decision == "update" && md.Name != nil {
			if err := s.host.RenameMachine(ctx, a.who, md.Machine, *md.Name); err != nil {
				return nil, err
			}
		}
		if md.Decision == "update" && (md.Description != nil || md.Labels != nil) {
			if err := s.host.DescribeMachine(ctx, a.who, md.Machine, md.Description, md.Labels); err != nil {
				return nil, err
			}
		}
		if md.Decision == "update" || (md.Decision == "approve" && md.Harnesses != nil) {
			if err := s.host.ScopeMachine(ctx, a.who, md.Machine, md.Harnesses, md.HostScripts); err != nil {
				return nil, err
			}
			if md.Decision == "update" {
				return nil, nil
			}
		}
		if err := s.host.DecideMachine(ctx, a.who, md.Machine, md.Decision); err != nil {
			return nil, err
		}
		return nil, nil
	case *pb.Request_ProjectDelete:
		// Deleting a project cannot be undone, so a stolen session cookie must not do it.
		if !s.host.SteppedUp(ctx, a.who) {
			return nil, &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to delete this project", Reason: "passkey"}
		}
	case *pb.Request_EditorOpen:
		trees, err := a.projectTrees(ctx, p.EditorOpen)
		if err != nil {
			return nil, err
		}
		out, err := s.host.EditorOpen(ctx, a.who, p.EditorOpen, trees)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_EditorSession{EditorSession: out}}, nil
	case *pb.Request_EditorClose:
		if !s.Editor.Close(a.who.UserID, p.EditorClose.Id) {
			return nil, wire.Errf("not_found", "no such editor")
		}
		return nil, nil
	case *pb.Request_CredentialSet:
		return nil, s.Credentials.Set(ctx, a.who, p.CredentialSet)
	case *pb.Request_CredentialList:
		out, err := s.Credentials.List(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Credentials{Credentials: out}}, nil
	case *pb.Request_CredentialRevoke:
		return nil, s.Credentials.Revoke(ctx, a.who, p.CredentialRevoke)
	case *pb.Request_CredentialDisallow:
		return nil, s.Credentials.Disallow(ctx, a.who, p.CredentialDisallow)
	case *pb.Request_RepoList:
		rs, err := s.host.RepoList(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Repos{Repos: rs}}, nil
	case *pb.Request_DeviceRegister:
		return nil, s.host.RegisterDevice(ctx, a.who, p.DeviceRegister)
	case *pb.Request_DeviceUnregister:
		return nil, s.q.DeleteDevice(ctx, store.DeleteDeviceParams{Token: p.DeviceUnregister.Token, UserID: a.who.UserID})
	case *pb.Request_SettingsGet:
		st := s.host.Settings(ctx)
		for _, h := range st.CoordinatorHosts {
			h.NoLogin = !s.host.HostSignedIn(ctx, h)
		}
		return &pb.Response{Result: &pb.Response_Settings{Settings: st}}, nil
	case *pb.Request_BackupKeySet:
		if err := s.host.SetBackupKey(ctx, a.who, p.BackupKeySet.PublicKey); err != nil {
			return nil, err
		}
		list, err := s.host.Backups(ctx)
		return &pb.Response{Result: &pb.Response_Backups{Backups: list}}, err
	case *pb.Request_BackupBox:
		box, err := s.host.BoxKey(p.BackupBox.Machine)
		return &pb.Response{Result: &pb.Response_BoxKey{BoxKey: box}}, err
	case *pb.Request_BackupRestore:
		if err := s.host.RestoreBackup(ctx, a.who, p.BackupRestore); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}, nil
	case *pb.Request_BackupList:
		list, err := s.host.Backups(ctx)
		return &pb.Response{Result: &pb.Response_Backups{Backups: list}}, err
	case *pb.Request_SettingsSet:
		return &pb.Response{Result: &pb.Response_Settings{Settings: p.SettingsSet}}, s.host.SaveSettings(ctx, p.SettingsSet)
	}
	if res, ok, err := s.Project.Request(ctx, a.who, a, req); ok {
		return res, err
	}
	return nil, wire.Errf("forbidden", "%s is not an app method", req.Method)
}

// subscribe replays each stream from since_seq to its head, then forwards live events in order.
