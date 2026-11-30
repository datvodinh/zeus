package gateway

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/project/threads"
)

func (a *session) handle(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	s := a.s
	switch p := req.Params.(type) {
	case *pb.Request_Subscribe:
		return nil, a.subscribe(ctx, p.Subscribe)
	case *pb.Request_Unsubscribe:
		a.unsubscribe(p.Unsubscribe.Streams)
		return nil, nil
	case *pb.Request_ProjectCreate:
		pr, err := s.Projects.Create(ctx, a.who, p.ProjectCreate)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}, nil
	case *pb.Request_ProjectUpdate:
		pr, err := s.Projects.Update(ctx, a.who, p.ProjectUpdate)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}, nil
	case *pb.Request_RelayCall:
		res, err := s.Relay.Call(ctx, a.who.UserID, p.RelayCall)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_RelayResult{RelayResult: res}}, nil
	case *pb.Request_ProjectList:
		out, err := s.Projects.List(ctx, p.ProjectList.GetArchived())
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Projects{Projects: out}}, nil
	case *pb.Request_ProjectFlags:
		pr, err := s.Projects.SetFlags(ctx, a.who, p.ProjectFlags)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}, nil
	case *pb.Request_ProjectRead:
		if err := s.Projects.Read(ctx, p.ProjectRead); err != nil {
			return nil, err
		}
		return &pb.Response{}, nil
	case *pb.Request_FilesList:
		fs, err := s.Files.AppList(ctx, p.FilesList)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Files{Files: fs}}, nil
	case *pb.Request_FilesSearch:
		r, err := s.Files.Search(ctx, p.FilesSearch)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_FileSearch{FileSearch: r}}, nil
	case *pb.Request_FileVersions:
		r, err := s.Files.Versions(ctx, p.FileVersions)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_FileVersions{FileVersions: r}}, nil
	case *pb.Request_FileMove:
		e, err := s.Files.Move(ctx, p.FileMove)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_File{File: e}}, nil
	case *pb.Request_FileDelete:
		return nil, s.Files.Delete(ctx, p.FileDelete)
	case *pb.Request_FileRestore:
		e, err := s.Files.Restore(ctx, p.FileRestore)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_File{File: e}}, nil
	case *pb.Request_ConflictResolve:
		e, err := s.Files.ConflictResolve(ctx, p.ConflictResolve)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_File{File: e}}, nil
	case *pb.Request_ChatSend:
		id, err := s.host.UserChat(ctx, a.who, p.ChatSend.Project, p.ChatSend.Text, p.ChatSend.ReplyTo, p.ChatSend.Attachments...)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Accepted{Accepted: &pb.Accepted{Id: id}}}, nil
	case *pb.Request_ThreadSend:
		id, err := s.Hub.Message(ctx, threads.Message{
			Thread: p.ThreadSend.Thread, Text: p.ThreadSend.Text, Trust: "human", Name: a.who.Name,
			Steer: p.ThreadSend.Steer, ReplyTo: p.ThreadSend.ReplyTo, Quote: p.ThreadSend.Quote,
		})
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Accepted{Accepted: &pb.Accepted{Id: id}}}, nil
	case *pb.Request_MessageReact:
		r := p.MessageReact
		return nil, s.Messages.React(ctx, r.Stream, r.Message, r.Emoji, r.On, "human", "", "")
	case *pb.Request_MessageEdit:
		return nil, s.Messages.Edit(ctx, a.who.Name, p.MessageEdit)
	case *pb.Request_MessageDelete:
		return nil, s.Messages.Delete(ctx, a.who.Name, p.MessageDelete)
	case *pb.Request_MessageForward:
		id, err := s.Messages.Forward(ctx, a.who.Name, p.MessageForward)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Accepted{Accepted: &pb.Accepted{Id: id}}}, nil
	case *pb.Request_ThreadSpawn:
		d, err := s.host.ThreadSpawn(ctx, a.who.UserID, p.ThreadSpawn)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ThreadDetail{ThreadDetail: d}}, nil
	case *pb.Request_ThreadAct:
		return nil, s.Hub.Act(ctx, p.ThreadAct.Thread, p.ThreadAct.Action)
	case *pb.Request_ThreadSetModel:
		return nil, s.Hub.SetModel(ctx, p.ThreadSetModel.Thread, p.ThreadSetModel.Model, a.who.Name)
	case *pb.Request_ThreadList:
		ts, err := s.q.ListThreads(ctx, store.ListThreadsParams{ProjectID: p.ThreadList.Project, Column2: p.ThreadList.State})
		if err != nil {
			return nil, err
		}
		out := &pb.Threads{}
		for _, t := range ts {
			out.Threads = append(out.Threads, threads.PB(t))
		}
		return &pb.Response{Result: &pb.Response_Threads{Threads: out}}, nil
	case *pb.Request_ThreadGet:
		d, err := s.host.ThreadDetail(ctx, p.ThreadGet.Thread)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ThreadDetail{ThreadDetail: d}}, nil
	case *pb.Request_ThreadSteps:
		st, err := s.Steps.Page(ctx, p.ThreadSteps)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Steps{Steps: st}}, nil
	case *pb.Request_PrGet, *pb.Request_PrFiles, *pb.Request_PrChecks, *pb.Request_PrMerge, *pb.Request_ThreadDiff:
		return a.git(ctx, req)
	case *pb.Request_DecisionAnswer:
		return nil, s.host.AnswerDecision(ctx, a.who, p.DecisionAnswer)
	case *pb.Request_QuestionAnswer:
		return nil, s.Inbox.AnswerQuestion(ctx, a.who, p.QuestionAnswer)
	case *pb.Request_LoginList:
		return &pb.Response{Result: &pb.Response_Logins{Logins: s.Logins.List(ctx)}}, nil
	case *pb.Request_LoginStart:
		l, err := s.Logins.Start(ctx, a.who, p.LoginStart)
		return loginRes(l, err)
	case *pb.Request_LoginAnswer:
		l, err := s.Logins.Answer(ctx, a.who, p.LoginAnswer)
		return loginRes(l, err)
	case *pb.Request_LoginCancel:
		l, err := s.Logins.Cancel(ctx, p.LoginCancel)
		return loginRes(l, err)
	case *pb.Request_LoginEnd:
		l, err := s.Logins.End(ctx, a.who, p.LoginEnd)
		return loginRes(l, err)
	case *pb.Request_ModelsList:
		m, err := s.Models.List(ctx, p.ModelsList.Harness, p.ModelsList.Refresh)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Models{Models: m}}, nil
	case *pb.Request_QuestionList:
		qs, err := s.Inbox.OpenQuestions(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Questions{Questions: &pb.Questions{Questions: qs}}}, nil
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
	case *pb.Request_MachineDecide:
		md := p.MachineDecide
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
		if md.Decision == "update" || (md.Decision == "approve" && (md.Env != "" || md.Harnesses != nil)) {
			if err := s.host.ScopeMachine(ctx, a.who, md.Machine, md.Env, md.Harnesses, md.HostScripts); err != nil {
				return nil, err
			}
			if md.Decision == "update" {
				return nil, nil
			}
		}
		if err := s.host.DecideMachine(ctx, a.who, md.Machine, md.Decision); err != nil {
			return nil, err
		}
		if md.Decision == "revoke" {
			s.Logins.MachineRemoved(ctx, md.Machine)
		}
		return nil, nil
	case *pb.Request_ApprovalList:
		ap, err := s.Inbox.Pending(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Approvals{Approvals: &pb.Approvals{Approvals: ap}}}, nil
	case *pb.Request_ApprovalResolve:
		return nil, s.Inbox.Resolve(ctx, a.who, p.ApprovalResolve)
	case *pb.Request_CredentialSet:
		return nil, s.Credentials.Set(ctx, a.who, p.CredentialSet)
	case *pb.Request_LoginCode:
		return nil, s.Logins.Code(ctx, a.who, p.LoginCode)
	case *pb.Request_CredentialList:
		out, err := s.Credentials.List(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Credentials{Credentials: out}}, nil
	case *pb.Request_CredentialRevoke:
		return nil, s.Credentials.Revoke(ctx, a.who, p.CredentialRevoke)
	case *pb.Request_RepoList:
		rs, err := s.host.RepoList(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Repos{Repos: &pb.Repos{Repos: rs}}}, nil
	case *pb.Request_RuleList:
		return &pb.Response{Result: &pb.Response_Rules{Rules: &pb.Rules{Rules: s.Inbox.RuleList(ctx)}}}, nil
	case *pb.Request_RuleDelete:
		return nil, s.Inbox.DeleteRule(ctx, a.who, p.RuleDelete.Id)
	case *pb.Request_AgentList:
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.Agents.List(ctx)}}}, nil
	case *pb.Request_AgentSet:
		if _, err := s.Agents.Set(ctx, a.who, p.AgentSet.Agent); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.Agents.List(ctx)}}}, nil
	case *pb.Request_AgentDelete:
		if err := s.Agents.Delete(ctx, a.who, p.AgentDelete.Id); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.Agents.List(ctx)}}}, nil
	case *pb.Request_OutputList:
		out, err := s.host.OutputList(ctx, p.OutputList.Project)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Outputs{Outputs: out}}, nil
	case *pb.Request_ScheduleList, *pb.Request_ScheduleSet, *pb.Request_ScheduleAct, *pb.Request_ScheduleRuns:
		return s.Schedules.Request(ctx, a.who.Name, req)
	case *pb.Request_UsageList:
		us, err := s.host.Usages(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Usages{Usages: &pb.Usages{Usages: us}}}, nil
	case *pb.Request_DeviceRegister:
		return nil, s.host.RegisterDevice(ctx, a.who, p.DeviceRegister)
	case *pb.Request_DeviceUnregister:
		return nil, s.q.DeleteDevice(ctx, store.DeleteDeviceParams{Token: p.DeviceUnregister.Token, UserID: a.who.UserID})
	case *pb.Request_NodeCalls:
		l, err := s.Nodes.Calls(ctx, p.NodeCalls.Machine)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_NodeCalls{NodeCalls: l}}, nil
	case *pb.Request_ThreadSetInbound:
		return nil, s.Sessions.SetInbound(ctx, p.ThreadSetInbound.Thread, p.ThreadSetInbound.Inbound, a.who.UserID)
	case *pb.Request_ScreenWatch:
		return s.Desktops.Watch(ctx, a, p.ScreenWatch)
	case *pb.Request_ScreenControl:
		return nil, s.Desktops.Control(ctx, a, p.ScreenControl)
	case *pb.Request_ScreenInput:
		return nil, s.Desktops.Input(ctx, a, p.ScreenInput)
	case *pb.Request_DesktopList:
		ds, err := s.Desktops.List(ctx, p.DesktopList.Machine)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Desktops{Desktops: &pb.Desktops{Desktops: ds}}}, nil
	case *pb.Request_DesktopOpen:
		dk, err := s.Desktops.Open(ctx, a.who, p.DesktopOpen.Machine, p.DesktopOpen.Kind)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Desktop{Desktop: dk}}, nil
	case *pb.Request_DesktopClose:
		return nil, s.Desktops.Close(ctx, a.who, p.DesktopClose.Desktop)
	case *pb.Request_SettingsGet:
		st := s.host.Settings(ctx)
		for _, h := range st.CoordinatorHosts {
			h.NoLogin = !s.host.HostHasLogin(ctx, h)
		}
		return &pb.Response{Result: &pb.Response_Settings{Settings: st}}, nil
	case *pb.Request_SettingsSet:
		if err := s.host.CheckHosts(ctx, p.SettingsSet.CoordinatorHosts); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Settings{Settings: p.SettingsSet}}, s.host.SaveSettings(ctx, p.SettingsSet)
	}
	return nil, wire.Errf("forbidden", "%s is not an app method", req.Method)
}

// subscribe replays each stream from since_seq to its head, then forwards live events in order.
