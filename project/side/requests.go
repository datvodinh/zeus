package side

import (
	"context"
	"errors"

	"example.com/app/project/desktops"
	"example.com/app/project/threads"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// errNotMine marks a request the project side does not answer.
var errNotMine = errors.New("not a project request")

// Request answers one app request that belongs to the project side: projects, chat, threads, the inbox, files,
// schedules, agents and screens. ok is false when the request is not one of them (sign-in, computers, secrets and
// the socket's own subscriptions stay with the control side). viewer is the app connection, for the screens it
// watches.
func (s *Side) Request(ctx context.Context, who who.Identity, viewer desktops.Viewer, req *pb.Request) (res *pb.Response, ok bool, err error) {
	res, err = s.request(ctx, who, viewer, req)
	if errors.Is(err, errNotMine) {
		return nil, false, nil
	}
	return res, true, err
}

// Answers says whether req is one of the project side's own requests, the ones Request answers.
func Answers(req *pb.Request) bool {
	switch req.Params.(type) {
	case *pb.Request_ProjectCreate, *pb.Request_RepositoryList, *pb.Request_ProjectUpdate,
		*pb.Request_ProjectList, *pb.Request_ProjectDelete, *pb.Request_ProjectFlags, *pb.Request_ProjectRead,
		*pb.Request_FilesList, *pb.Request_FilesSearch, *pb.Request_FileVersions, *pb.Request_FileMove,
		*pb.Request_FileDelete, *pb.Request_FileRestore, *pb.Request_ConflictResolve, *pb.Request_ChatSend,
		*pb.Request_ThreadSend, *pb.Request_MessageReact, *pb.Request_MessageEdit, *pb.Request_MessageDelete,
		*pb.Request_MessageForward, *pb.Request_ThreadSpawn, *pb.Request_ThreadAct, *pb.Request_ThreadSetModel,
		*pb.Request_ThreadList, *pb.Request_ThreadGet, *pb.Request_ThreadSteps, *pb.Request_DecisionAnswer,
		*pb.Request_QuestionAnswer, *pb.Request_QuestionList, *pb.Request_ApprovalList,
		*pb.Request_ApprovalResolve, *pb.Request_RuleList, *pb.Request_RuleDelete, *pb.Request_AgentList,
		*pb.Request_AgentSet, *pb.Request_AgentDelete, *pb.Request_OutputList, *pb.Request_ScheduleList,
		*pb.Request_ScheduleSet, *pb.Request_ScheduleAct, *pb.Request_ScheduleRuns, *pb.Request_UsageList,
		*pb.Request_NodeCalls, *pb.Request_ThreadSetInbound, *pb.Request_ScreenWatch, *pb.Request_ScreenControl,
		*pb.Request_ScreenInput, *pb.Request_DesktopList, *pb.Request_DesktopOpen, *pb.Request_DesktopClose,
		*pb.Request_PrGet, *pb.Request_PrFiles, *pb.Request_PrChecks, *pb.Request_PrMerge, *pb.Request_ThreadDiff,
		*pb.Request_IntegrationGet, *pb.Request_IntegrationPropose, *pb.Request_EditorTreesGet, *pb.Request_AssetList,
		*pb.Request_ArtifactVersions, *pb.Request_ArtifactCommentPost, *pb.Request_ArtifactRows,
		*pb.Request_ArtifactRowPut, *pb.Request_ArtifactRowDelete, *pb.Request_ArtifactEdit:
		return true
	}
	return false
}

func (s *Side) request(ctx context.Context, who who.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, error) {
	switch p := req.Params.(type) {
	case *pb.Request_ProjectCreate:
		pr, err := s.Projects.Create(ctx, who, p.ProjectCreate)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}, nil
	case *pb.Request_RepositoryList:
		rs, err := s.Forge.Repositories(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Repositories{Repositories: rs}}, nil
	case *pb.Request_ProjectUpdate:
		pr, err := s.Projects.Update(ctx, who, p.ProjectUpdate)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}, nil
	case *pb.Request_ProjectList:
		out, err := s.Projects.List(ctx, p.ProjectList.GetArchived())
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Projects{Projects: out}}, nil
	case *pb.Request_ProjectDelete:
		if err := s.DeleteProject(ctx, p.ProjectDelete.GetId()); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}, nil
	case *pb.Request_ProjectFlags:
		pr, err := s.Projects.SetFlags(ctx, who, p.ProjectFlags)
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
	case *pb.Request_ArtifactVersions:
		r, err := s.Artifacts.Versions(ctx, p.ArtifactVersions)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ArtifactVersions{ArtifactVersions: r}}, nil
	case *pb.Request_ArtifactCommentPost:
		c, err := s.Artifacts.Comment(ctx, who.Name, p.ArtifactCommentPost)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ArtifactComment{ArtifactComment: &pb.ArtifactCommentResult{Comment: c}}}, nil
	case *pb.Request_ArtifactRows:
		rows, err := s.Artifacts.Rows(ctx, p.ArtifactRows.GetProject(), p.ArtifactRows.GetName())
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ArtifactRows{ArtifactRows: &pb.ArtifactRowList{Rows: rows}}}, nil
	case *pb.Request_ArtifactRowPut:
		rp := p.ArtifactRowPut
		row, err := s.Artifacts.PutRow(ctx, who.Name, rp.GetProject(), rp.GetName(), rp.GetKey(), rp.GetValueJson())
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ArtifactRow{ArtifactRow: &pb.ArtifactRowResult{Row: row}}}, nil
	case *pb.Request_ArtifactRowDelete:
		rd := p.ArtifactRowDelete
		if err := s.Artifacts.DeleteRow(ctx, rd.GetProject(), rd.GetName(), rd.GetKey()); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ArtifactRow{ArtifactRow: &pb.ArtifactRowResult{}}}, nil
	case *pb.Request_ArtifactEdit:
		a, err := s.Artifacts.Edit(ctx, who.Name, p.ArtifactEdit)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ArtifactEdited{ArtifactEdited: &pb.ArtifactEdited{Artifact: a}}}, nil
	case *pb.Request_AssetList:
		r, err := s.Files.AssetList(ctx, p.AssetList)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Assets{Assets: r}}, nil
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
		id, err := s.Coordinator.Send(ctx, who, p.ChatSend)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Accepted{Accepted: &pb.Accepted{Id: id}}}, nil
	case *pb.Request_ThreadSend:
		id, err := s.Hub.Message(ctx, threads.Message{
			Thread: p.ThreadSend.Thread, Text: p.ThreadSend.Text, Trust: "human", Name: who.Name,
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
		return nil, s.Messages.Edit(ctx, who.Name, p.MessageEdit)
	case *pb.Request_MessageDelete:
		return nil, s.Messages.Delete(ctx, who.Name, p.MessageDelete)
	case *pb.Request_MessageForward:
		id, err := s.Messages.Forward(ctx, who.Name, p.MessageForward)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Accepted{Accepted: &pb.Accepted{Id: id}}}, nil
	case *pb.Request_ThreadSpawn:
		id, err := s.Sessions.Spawn(ctx, who.UserID, p.ThreadSpawn)
		if err != nil {
			return nil, err
		}
		d, err := s.Hub.Detail(ctx, id)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ThreadDetail{ThreadDetail: d}}, nil
	case *pb.Request_ThreadAct:
		return nil, s.Hub.Act(ctx, p.ThreadAct.Thread, p.ThreadAct.Action)
	case *pb.Request_ThreadSetModel:
		return nil, s.Hub.SetModel(ctx, p.ThreadSetModel.Thread, p.ThreadSetModel.Harness, p.ThreadSetModel.Model, who.Name)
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
		d, err := s.Hub.Detail(ctx, p.ThreadGet.Thread)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ThreadDetail{ThreadDetail: d}}, nil
	case *pb.Request_EditorTreesGet:
		if _, err := s.q.GetProject(ctx, p.EditorTreesGet.Project); err != nil {
			return nil, wire.Errf("not_found", "no such project")
		}
		tr, err := s.Hub.Trees(ctx, p.EditorTreesGet.Project)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_EditorTrees{EditorTrees: tr}}, nil
	case *pb.Request_ThreadSteps:
		st, err := s.Steps.Page(ctx, p.ThreadSteps)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Steps{Steps: st}}, nil
	case *pb.Request_PrGet, *pb.Request_PrFiles, *pb.Request_PrChecks, *pb.Request_PrMerge, *pb.Request_ThreadDiff,
		*pb.Request_IntegrationGet, *pb.Request_IntegrationPropose:
		return s.git(ctx, who, req)
	case *pb.Request_DecisionAnswer:
		return nil, s.Coordinator.AnswerDecision(ctx, who, p.DecisionAnswer)
	case *pb.Request_QuestionAnswer:
		return nil, s.Inbox.AnswerQuestion(ctx, who, p.QuestionAnswer)
	case *pb.Request_QuestionList:
		qs, err := s.Inbox.OpenQuestions(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Questions{Questions: &pb.Questions{Questions: qs}}}, nil
	case *pb.Request_ApprovalList:
		ap, err := s.Inbox.Pending(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Approvals{Approvals: &pb.Approvals{Approvals: ap}}}, nil
	case *pb.Request_ApprovalResolve:
		return nil, s.Inbox.Resolve(ctx, who, p.ApprovalResolve)
	case *pb.Request_RuleList:
		return &pb.Response{Result: &pb.Response_Rules{Rules: &pb.Rules{Rules: s.Inbox.RuleList(ctx)}}}, nil
	case *pb.Request_RuleDelete:
		return nil, s.Inbox.DeleteRule(ctx, who, p.RuleDelete.Id)
	case *pb.Request_AgentList:
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.Agents.List(ctx)}}}, nil
	case *pb.Request_AgentSet:
		if _, err := s.Agents.Set(ctx, who, p.AgentSet.Agent); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.Agents.List(ctx)}}}, nil
	case *pb.Request_AgentDelete:
		if err := s.Agents.Delete(ctx, who, p.AgentDelete.Id); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.Agents.List(ctx)}}}, nil
	case *pb.Request_OutputList:
		out, err := s.OutputList(ctx, p.OutputList.Project)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Outputs{Outputs: out}}, nil
	case *pb.Request_ScheduleList, *pb.Request_ScheduleSet, *pb.Request_ScheduleAct, *pb.Request_ScheduleRuns:
		return s.Schedules.Request(ctx, who.Name, req)
	case *pb.Request_UsageList:
		us, err := s.Hub.Usages(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Usages{Usages: &pb.Usages{Usages: us}}}, nil
	case *pb.Request_NodeCalls:
		l, err := s.Nodes.Calls(ctx, p.NodeCalls.Machine)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_NodeCalls{NodeCalls: l}}, nil
	case *pb.Request_ThreadSetInbound:
		return nil, s.Sessions.SetInbound(ctx, p.ThreadSetInbound.Thread, p.ThreadSetInbound.Inbound, who.UserID)
	case *pb.Request_ScreenWatch:
		return nil, s.Desktops.Watch(ctx, viewer, p.ScreenWatch)
	case *pb.Request_ScreenControl:
		return nil, s.Desktops.Control(ctx, viewer, p.ScreenControl)
	case *pb.Request_ScreenInput:
		return nil, s.Desktops.Input(ctx, viewer, p.ScreenInput)
	case *pb.Request_DesktopList:
		ds, err := s.Desktops.List(ctx, p.DesktopList.Machine)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Desktops{Desktops: &pb.Desktops{Desktops: ds}}}, nil
	case *pb.Request_DesktopOpen:
		dk, err := s.Desktops.Open(ctx, who, p.DesktopOpen.Machine, p.DesktopOpen.Kind)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Desktop{Desktop: dk}}, nil
	case *pb.Request_DesktopClose:
		return nil, s.Desktops.Close(ctx, who, p.DesktopClose.Desktop)
	}
	return nil, errNotMine
}
