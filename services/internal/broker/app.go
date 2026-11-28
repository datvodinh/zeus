package broker

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/pairing"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// appSess is one signed-in app socket.
type appSess struct {
	id   string
	s    *Server
	conn *wire.Conn
	who  auth.Identity
	mu   sync.Mutex
	subs map[string]chan *pb.StreamEvent
	stop map[string]context.CancelFunc
}

func (s *Server) serveApp(w http.ResponseWriter, r *http.Request) {
	who, _ := auth.FromContext(r.Context())
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: originPatterns(s.cfg.PublicURL)})
	if err != nil {
		return
	}
	a := &appSess{id: ids.New("v"), s: s, conn: wire.New(ws), who: who, subs: map[string]chan *pb.StreamEvent{}, stop: map[string]context.CancelFunc{}}
	a.conn.OnRequest = a.handle
	ctx := context.WithoutCancel(r.Context())
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	_ = a.conn.Serve(ctx)
	a.closeAll()
}

func originPatterns(public string) []string {
	p := strings.TrimPrefix(strings.TrimPrefix(public, "https://"), "http://")
	return []string{strings.TrimRight(p, "/")}
}

func (a *appSess) closeAll() {
	a.mu.Lock()
	for st, ch := range a.subs {
		a.s.log.Unsubscribe(st, ch)
		a.stop[st]()
	}
	a.subs = map[string]chan *pb.StreamEvent{}
	a.mu.Unlock()
	a.s.mu.Lock()
	var keys, drove []string
	for key, ws := range a.s.watchers {
		if _, ok := ws[a]; ok {
			delete(ws, a)
			keys = append(keys, key)
		}
	}
	for key, by := range a.s.driving {
		if by == a {
			drove = append(drove, key)
		}
	}
	a.s.mu.Unlock()
	for _, key := range keys {
		a.s.updateScreenWatch(context.Background(), key)
	}
	// The app went quiet: what you drove goes back after the grace time unless you come back.
	for _, key := range drove {
		a.s.startHandBack(key)
	}
}

func loginRes(l *pb.Login, err error) (*pb.Response, error) {
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_Login{Login: l}}, nil
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

func (a *appSess) handle(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	s := a.s
	switch p := req.Params.(type) {
	case *pb.Request_Subscribe:
		return nil, a.subscribe(ctx, p.Subscribe)
	case *pb.Request_Unsubscribe:
		a.unsubscribe(p.Unsubscribe.Streams)
		return nil, nil
	case *pb.Request_ProjectCreate:
		pr, err := s.createProject(ctx, a.who, p.ProjectCreate)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}, nil
	case *pb.Request_ProjectUpdate:
		pr, err := s.updateProject(ctx, a.who, p.ProjectUpdate)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}, nil
	case *pb.Request_ProjectList:
		out, err := s.projectList(ctx, p.ProjectList.GetArchived())
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Projects{Projects: out}}, nil
	case *pb.Request_ProjectFlags:
		pr, err := s.setProjectFlags(ctx, a.who, p.ProjectFlags)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}, nil
	case *pb.Request_ProjectRead:
		if err := s.readProject(ctx, p.ProjectRead); err != nil {
			return nil, err
		}
		return &pb.Response{}, nil
	case *pb.Request_FilesList:
		fs, err := s.files.AppList(ctx, p.FilesList)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Files{Files: fs}}, nil
	case *pb.Request_FilesSearch:
		r, err := s.files.Search(ctx, p.FilesSearch)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_FileSearch{FileSearch: r}}, nil
	case *pb.Request_FileVersions:
		r, err := s.files.Versions(ctx, p.FileVersions)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_FileVersions{FileVersions: r}}, nil
	case *pb.Request_FileMove:
		e, err := s.files.Move(ctx, p.FileMove)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_File{File: e}}, nil
	case *pb.Request_FileDelete:
		return nil, s.files.Delete(ctx, p.FileDelete)
	case *pb.Request_FileRestore:
		e, err := s.files.Restore(ctx, p.FileRestore)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_File{File: e}}, nil
	case *pb.Request_ConflictResolve:
		e, err := s.files.ConflictResolve(ctx, p.ConflictResolve)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_File{File: e}}, nil
	case *pb.Request_ChatSend:
		id, err := s.userChat(ctx, a.who, p.ChatSend.Project, p.ChatSend.Text, p.ChatSend.ReplyTo, p.ChatSend.Attachments...)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Accepted{Accepted: &pb.Accepted{Id: id}}}, nil
	case *pb.Request_ThreadSend:
		id, err := s.messageThread(ctx, p.ThreadSend.Thread, p.ThreadSend.Text, "human", a.who.Name, p.ThreadSend.Steer, p.ThreadSend.ReplyTo)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Accepted{Accepted: &pb.Accepted{Id: id}}}, nil
	case *pb.Request_MessageReact:
		r := p.MessageReact
		return nil, s.react(ctx, r.Stream, r.Message, r.Emoji, r.On, "human", "", "")
	case *pb.Request_MessageEdit:
		return nil, s.editMessage(ctx, a.who, p.MessageEdit)
	case *pb.Request_MessageDelete:
		return nil, s.deleteMessage(ctx, a.who, p.MessageDelete)
	case *pb.Request_MessageForward:
		id, err := s.forwardMessage(ctx, a.who.Name, p.MessageForward)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Accepted{Accepted: &pb.Accepted{Id: id}}}, nil
	case *pb.Request_ThreadSpawn:
		d, err := s.threadSpawn(ctx, a.who.UserID, p.ThreadSpawn)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ThreadDetail{ThreadDetail: d}}, nil
	case *pb.Request_ThreadAct:
		return nil, s.threadAct(ctx, p.ThreadAct.Thread, p.ThreadAct.Action)
	case *pb.Request_ThreadSetModel:
		return nil, s.setThreadModel(ctx, p.ThreadSetModel.Thread, p.ThreadSetModel.Model, a.who.Name)
	case *pb.Request_ThreadList:
		ts, err := s.q.ListThreads(ctx, store.ListThreadsParams{ProjectID: p.ThreadList.Project, Column2: p.ThreadList.State})
		if err != nil {
			return nil, err
		}
		out := &pb.Threads{}
		for _, t := range ts {
			out.Threads = append(out.Threads, threadPB(t))
		}
		return &pb.Response{Result: &pb.Response_Threads{Threads: out}}, nil
	case *pb.Request_ThreadGet:
		d, err := s.threadDetail(ctx, p.ThreadGet.Thread)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ThreadDetail{ThreadDetail: d}}, nil
	case *pb.Request_ThreadSteps:
		st, err := s.threadSteps(ctx, p.ThreadSteps)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Steps{Steps: st}}, nil
	case *pb.Request_DecisionAnswer:
		return nil, s.answerDecision(ctx, a.who, p.DecisionAnswer)
	case *pb.Request_QuestionAnswer:
		return nil, s.answerQuestion(ctx, a.who, p.QuestionAnswer)
	case *pb.Request_LoginList:
		return &pb.Response{Result: &pb.Response_Logins{Logins: s.loginList(ctx)}}, nil
	case *pb.Request_LoginStart:
		l, err := s.loginStart(ctx, a.who, p.LoginStart)
		return loginRes(l, err)
	case *pb.Request_LoginAnswer:
		l, err := s.loginAnswer(ctx, a.who, p.LoginAnswer)
		return loginRes(l, err)
	case *pb.Request_LoginCancel:
		l, err := s.loginCancel(ctx, p.LoginCancel)
		return loginRes(l, err)
	case *pb.Request_LoginEnd:
		l, err := s.loginEnd(ctx, a.who, p.LoginEnd)
		return loginRes(l, err)
	case *pb.Request_ModelsList:
		m, err := s.modelsList(ctx, p.ModelsList.Harness, p.ModelsList.Refresh)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Models{Models: m}}, nil
	case *pb.Request_QuestionList:
		qs, err := s.openQuestions(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Questions{Questions: &pb.Questions{Questions: qs}}}, nil
	case *pb.Request_SetupCodeCreate:
		sc, err := s.createSetupCode(ctx, p.SetupCodeCreate)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_SetupCode{SetupCode: sc}}, nil
	case *pb.Request_MachineList:
		ms, err := s.machines(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Machines{Machines: &pb.Machines{Machines: ms}}}, nil
	case *pb.Request_MachineDecide:
		md := p.MachineDecide
		if md.Decision == "update" && (md.HostScreen != nil || md.AgentsOnHost != nil) {
			if err := s.setHostScreen(ctx, a.who, md.Machine, md.HostScreen, md.AgentsOnHost); err != nil {
				return nil, err
			}
		}
		if md.Decision == "update" || (md.Decision == "approve" && (md.Env != "" || md.Harnesses != nil)) {
			if err := s.scopeMachine(ctx, a.who, md.Machine, md.Env, md.Harnesses, md.HostScripts); err != nil {
				return nil, err
			}
			if md.Decision == "update" {
				return nil, nil
			}
		}
		return nil, s.decideMachine(ctx, a.who, md.Machine, md.Decision)
	case *pb.Request_ApprovalList:
		ap, err := s.pendingApprovals(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Approvals{Approvals: &pb.Approvals{Approvals: ap}}}, nil
	case *pb.Request_ApprovalResolve:
		return nil, s.resolveApproval(ctx, a.who, p.ApprovalResolve)
	case *pb.Request_CredentialSet:
		return nil, s.setCredential(ctx, a.who, p.CredentialSet)
	case *pb.Request_LoginCode:
		return nil, s.loginCode(ctx, a.who, p.LoginCode)
	case *pb.Request_CredentialList:
		out, err := s.credentialList(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Credentials{Credentials: out}}, nil
	case *pb.Request_CredentialRevoke:
		return nil, s.revokeCredential(ctx, a.who, p.CredentialRevoke)
	case *pb.Request_RepoList:
		rs, err := s.repoList(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Repos{Repos: &pb.Repos{Repos: rs}}}, nil
	case *pb.Request_RuleList:
		return &pb.Response{Result: &pb.Response_Rules{Rules: &pb.Rules{Rules: s.ruleList(ctx)}}}, nil
	case *pb.Request_RuleDelete:
		return nil, s.deleteRule(ctx, a.who, p.RuleDelete.Id)
	case *pb.Request_AgentList:
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.agents(ctx)}}}, nil
	case *pb.Request_AgentSet:
		if _, err := s.setAgent(ctx, a.who, p.AgentSet.Agent); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.agents(ctx)}}}, nil
	case *pb.Request_AgentDelete:
		if err := s.deleteAgent(ctx, a.who, p.AgentDelete.Id); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Agents{Agents: &pb.Agents{Agents: s.agents(ctx)}}}, nil
	case *pb.Request_OutputList:
		out, err := s.outputList(ctx, p.OutputList.Project)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Outputs{Outputs: out}}, nil
	case *pb.Request_ScheduleList, *pb.Request_ScheduleSet, *pb.Request_ScheduleAct, *pb.Request_ScheduleRuns:
		return s.schedules.Request(ctx, a.who.Name, req)
	case *pb.Request_UsageList:
		us, err := s.usages(ctx)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Usages{Usages: &pb.Usages{Usages: us}}}, nil
	case *pb.Request_DeviceRegister:
		return nil, s.registerDevice(ctx, a.who, p.DeviceRegister)
	case *pb.Request_DeviceUnregister:
		return nil, s.q.DeleteDevice(ctx, store.DeleteDeviceParams{Token: p.DeviceUnregister.Token, UserID: a.who.UserID})
	case *pb.Request_NodeCalls:
		l, err := s.nodeCalls(ctx, p.NodeCalls.Machine)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_NodeCalls{NodeCalls: l}}, nil
	case *pb.Request_ThreadSetInbound:
		return nil, s.setThreadInbound(ctx, p.ThreadSetInbound.Thread, p.ThreadSetInbound.Inbound, a.who.UserID)
	case *pb.Request_ScreenWatch:
		return a.watch(ctx, p.ScreenWatch)
	case *pb.Request_ScreenControl:
		return nil, s.screenControl(ctx, a, p.ScreenControl)
	case *pb.Request_ScreenInput:
		return nil, s.screenInput(ctx, a, p.ScreenInput)
	case *pb.Request_DesktopList:
		ds, err := s.desktopList(ctx, p.DesktopList.Machine)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Desktops{Desktops: &pb.Desktops{Desktops: ds}}}, nil
	case *pb.Request_DesktopOpen:
		dk, err := s.desktopOpen(ctx, a.who, p.DesktopOpen.Machine, p.DesktopOpen.Kind)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Desktop{Desktop: dk}}, nil
	case *pb.Request_DesktopClose:
		return nil, s.desktopClose(ctx, a.who, p.DesktopClose.Desktop)
	case *pb.Request_SettingsGet:
		st := s.settings(ctx)
		for _, h := range st.CoordinatorHosts {
			h.NoLogin = !s.hostHasLogin(ctx, h)
		}
		return &pb.Response{Result: &pb.Response_Settings{Settings: st}}, nil
	case *pb.Request_SettingsSet:
		if err := s.checkHosts(ctx, p.SettingsSet.CoordinatorHosts); err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Settings{Settings: p.SettingsSet}}, s.saveSettings(ctx, p.SettingsSet)
	}
	return nil, wire.Errf("forbidden", "%s is not an app method", req.Method)
}

// subscribe replays each stream from since_seq to its head, then forwards live events in order.
func (a *appSess) subscribe(ctx context.Context, sub *pb.Subscribe) error {
	for _, c := range sub.Streams {
		if !validStream(c.Stream) {
			return bad("unknown stream %q", c.Stream)
		}
	}
	// The response follows each stream's replay, so a client knows when it has caught up.
	var ready []chan struct{}
	for _, c := range sub.Streams {
		a.unsubscribe([]string{c.Stream})
		ch := make(chan *pb.StreamEvent, 1024)
		a.s.log.Subscribe(c.Stream, ch)
		sctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		a.mu.Lock()
		a.subs[c.Stream] = ch
		a.stop[c.Stream] = cancel
		a.mu.Unlock()
		r := make(chan struct{})
		ready = append(ready, r)
		go a.pump(sctx, c.Stream, c.SinceSeq, ch, r)
	}
	for _, r := range ready {
		select {
		case <-r:
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
	return nil
}

func validStream(st string) bool {
	return st == eventlog.InboxStream || st == eventlog.FleetStream || st == projectsStream || strings.HasPrefix(st, "chat:") || strings.HasPrefix(st, "thread:") || strings.HasPrefix(st, "schedules:") || strings.HasPrefix(st, "files:")
}

func (a *appSess) pump(ctx context.Context, stream string, since uint64, live chan *pb.StreamEvent, ready chan struct{}) {
	last := since
	replay := func() bool {
		for {
			evs, err := a.s.log.Since(ctx, stream, last, 500)
			if err != nil {
				return false
			}
			for _, ev := range evs {
				if err := a.conn.Push(ctx, &pb.Event{Kind: &pb.Event_StreamEvent{StreamEvent: ev}}); err != nil {
					return false
				}
				last = ev.Seq
			}
			if len(evs) < 500 {
				return true
			}
		}
	}
	ok := replay()
	close(ready)
	if !ok {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.conn.Closed():
			return
		case ev := <-live:
			if ev.Seq <= last {
				continue
			}
			if ev.Seq != last+1 {
				// A gap (dropped while busy): read it from the log.
				if !replay() {
					return
				}
				continue
			}
			if err := a.conn.Push(ctx, &pb.Event{Kind: &pb.Event_StreamEvent{StreamEvent: ev}}); err != nil {
				return
			}
			last = ev.Seq
		}
	}
}

func (a *appSess) unsubscribe(streams []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, st := range streams {
		if ch, ok := a.subs[st]; ok {
			a.s.log.Unsubscribe(st, ch)
			a.stop[st]()
			delete(a.subs, st)
			delete(a.stop, st)
		}
	}
}

// userChat posts your message in project chat and wakes the coordinator.
func (s *Server) userChat(ctx context.Context, who auth.Identity, project, text, replyTo string, atts ...*pb.ChatAttachment) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" && len(atts) == 0 {
		return "", bad("empty message")
	}
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return "", wire.Errf("not_found", "no such project")
	}
	refs, err := s.files.Refs(ctx, pr.ID, atts)
	if err != nil {
		return "", err
	}
	stream := eventlog.ChatStream(pr.ID)
	var reply *pb.ReplyRef
	var post *pb.StreamEvent
	if replyTo != "" {
		if reply, post, err = s.replyRef(ctx, stream, replyTo); err != nil {
			return "", err
		}
	}
	msg := &pb.ChatMessage{Author: "human", AuthorName: who.Name, Text: text, Files: refs}
	if reply != nil {
		msg.Marks = &pb.MessageMarks{Reply: reply}
	}
	ev := s.emit(ctx, stream, &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: msg}})
	wakeText := text
	if reply != nil {
		wakeText = "(Replying to " + reply.AuthorName + ": \"" + reply.Excerpt + "\") " + text
	}
	if len(refs) > 0 {
		// Agents read them in the project's files ($PROJECT_FILES) from their next turn.
		wakeText = strings.TrimSpace(wakeText + "\n\nAttached, in the project's files: " + refPaths(refs))
	}
	// A reply to a thread's post goes to that thread, word for word, and is marked as forwarded.
	if th := post.GetChatMessage().GetThread(); th != "" && post.GetChatMessage().GetAuthor() == "thread" {
		if _, err := s.forwardMessage(ctx, who.Name, &pb.MessageForward{Stream: stream, Message: ev.Id, Thread: th}); err == nil {
			wakeText += "\n\n(Delivered to that thread as a reply to its post: nothing to do unless it needs you.)"
		}
	}
	s.wake(ctx, pr.ID, "chat.message", envelope("chat.message", ev.Id, "human", "principal", who.Name, wakeText))
	return ev.Id, nil
}

func (s *Server) createSetupCode(ctx context.Context, req *pb.SetupCodeCreate) (*pb.SetupCode, error) {
	role := req.Role
	if role == "" {
		role = "computer"
	}
	if role != "computer" && role != "code" && role != "capability" {
		return nil, bad("role is computer, code or capability")
	}
	env := req.Env
	if env == "" {
		env = "dev"
	}
	name := strings.TrimSpace(req.Name)
	code := pairing.NewCode()
	exp := time.Now().Add(10 * time.Minute)
	if err := s.q.CreateSetupCode(ctx, store.CreateSetupCodeParams{
		CodeHash: pairing.HashCode(code), Name: name, Role: role, Env: env, ExpiresAt: tsz(exp),
	}); err != nil {
		return nil, err
	}
	full := code + "#" + s.ca.Fingerprint()
	unix, win := s.pairCommands(full)
	return &pb.SetupCode{Code: full, Command: unix, WindowsCommand: win, ExpiresMs: exp.UnixMilli()}, nil
}

func (s *Server) machines(ctx context.Context) ([]*pb.Machine, error) {
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.Machine, 0, len(rows))
	for _, m := range rows {
		out = append(out, s.machineView(ctx, m))
	}
	return out, nil
}

func (s *Server) machineView(ctx context.Context, m store.Machine) *pb.Machine {
	s.mu.Lock()
	_, online := s.daemons[m.ID]
	s.mu.Unlock()
	runs, _ := s.q.ActiveRunsOnMachine(ctx, ptext(m.ID))
	last, _ := s.q.LastRunAtOnMachine(ctx, ptext(m.ID))
	return machinePB(m, online, len(runs), last)
}

func (s *Server) decideMachine(ctx context.Context, who auth.Identity, id, decision string) error {
	var status string
	switch decision {
	case "approve":
		status = "approved"
	case "revoke":
		status = "revoked"
	default:
		return bad("decision is approve or revoke")
	}
	m, err := s.q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: id, Status: status})
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	s.audit(ctx, who.UserID, "machine."+decision, map[string]string{"machine": id, "name": m.Name})
	if status == "approved" {
		s.notifyPairApproved(id)
	} else {
		s.mu.Lock()
		d := s.daemons[id]
		s.mu.Unlock()
		if d != nil {
			d.conn.Close("revoked")
		}
		s.notifyPairDenied(id)
		// A removed machine does not come back: its runs move now.
		s.moveRunsOff(ctx, id, "the computer was removed")
	}
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.machineView(ctx, m)}}})
	// An approved approval item for this pairing clears from the Inbox.
	s.clearPairingApproval(ctx, id, status)
	return nil
}

func (s *Server) settings(ctx context.Context) *pb.Settings {
	st := &pb.Settings{
		CoordinatorHosts:           []*pb.CoordinatorHost{{Harness: "claude-code", Login: "subscription"}},
		MaxParallelPerSubscription: 3, DailySpendCapUsd: 20, TimeZone: "UTC",
		SwitchOnLimit: true, SwitchBackAfterReset: true, BriefTime: "08:00", BriefTopics: []string{"threads", "approvals"},
		ApproveProdWith: "hold_passkey", ApprovalsOnPhone: true, QuietHours: "22:00-07:00",
		EnvDefaults: map[string]string{"dev": "auto", "staging": "auto", "prod": "auto"},
	}
	if b, err := s.q.GetSetting(ctx, "workspace"); err == nil {
		_ = jsonIn.Unmarshal(b, st)
	}
	modes := map[string]string{}
	for _, env := range []string{"dev", "staging", "prod"} {
		modes[env] = policy.Mode(st.EnvDefaults, env)
	}
	st.EnvDefaults = modes
	return st
}

// hostHasLogin says whether a stored login or key can run a coordinator host's model. Subscriptions are the host
// computer's own sign-in, as is OpenCode's ChatGPT sign-in for OpenAI models; the coordinator checks those per wake.
func (s *Server) hostHasLogin(ctx context.Context, h *pb.CoordinatorHost) bool {
	provider := providerOf(h.Harness, h.Model)
	switch {
	case h.Harness == "opencode" && provider == "opencode":
		return true
	case h.Harness == "opencode" && provider == "openai" && h.Login != "api_key":
		return true
	case h.Harness == "opencode", h.Login == "api_key":
		return s.lease.HasAPIKey(ctx, provider)
	}
	return true
}

// checkHosts refuses a new or changed host entry that no login can run; entries kept as they were stay.
func (s *Server) checkHosts(ctx context.Context, hosts []*pb.CoordinatorHost) error {
	old := s.settings(ctx).CoordinatorHosts
	for _, h := range hosts {
		h.NoLogin = false
		if slices.ContainsFunc(old, func(o *pb.CoordinatorHost) bool {
			return o.Harness == h.Harness && o.Model == h.Model && o.Login == h.Login
		}) {
			continue
		}
		if !s.hostHasLogin(ctx, h) {
			return bad("No login for %s", h.Model)
		}
	}
	return nil
}

func (s *Server) saveSettings(ctx context.Context, st *pb.Settings) error {
	if len(st.CoordinatorHosts) == 0 {
		return bad("the coordinator needs at least one host")
	}
	for _, h := range st.CoordinatorHosts {
		h.NoLogin = false
	}
	if st.MaxParallelPerSubscription <= 0 {
		st.MaxParallelPerSubscription = 3
	}
	b, err := jsonOut.Marshal(st)
	if err != nil {
		return err
	}
	return s.q.PutSetting(ctx, store.PutSettingParams{Key: "workspace", Value: b})
}

func (s *Server) answerDecision(ctx context.Context, who auth.Identity, ans *pb.DecisionAnswer) error {
	evs, err := s.log.Since(ctx, ans.Stream, 0, 100000)
	if err != nil {
		return err
	}
	var d *pb.Decision
	for _, ev := range evs {
		if ev.Id == ans.Id && ev.GetDecision() != nil {
			d = ev.GetDecision()
		}
	}
	if d == nil {
		return wire.Errf("not_found", "no such decision")
	}
	if d.Chosen >= 0 {
		return wire.Errf("conflict", "already answered")
	}
	if ans.Chosen < 0 || int(ans.Chosen) >= len(d.Options) {
		return bad("no such option")
	}
	d.Chosen = ans.Chosen
	s.emit(ctx, ans.Stream, &pb.StreamEvent{Id: ans.Id, Body: &pb.StreamEvent_Decision{Decision: d}})
	if strings.HasPrefix(ans.Stream, "chat:") {
		project := strings.TrimPrefix(ans.Stream, "chat:")
		s.wake(ctx, project, "decision.answered", envelope("decision.answered", ans.Id, "human", "principal", who.Name,
			"Answered \""+d.Question+"\": "+d.Options[ans.Chosen]))
	}
	return nil
}

func (s *Server) threadDetail(ctx context.Context, id string) (*pb.ThreadDetail, error) {
	t, err := s.q.GetThread(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, wire.Errf("not_found", "no such thread")
	} else if err != nil {
		return nil, err
	}
	rs, err := s.q.ListRuns(ctx, id)
	if err != nil {
		return nil, err
	}
	d := &pb.ThreadDetail{Thread: threadPB(t)}
	for _, r := range rs {
		d.Runs = append(d.Runs, runPB(store.Run{ID: r.ID, ThreadID: r.ThreadID, MachineID: r.MachineID, State: r.State, Harness: r.Harness, Model: r.Model, StartedAt: r.StartedAt, EndedAt: r.EndedAt}, r.MachineName))
	}
	return d, nil
}

func (s *Server) usages(ctx context.Context) ([]*pb.Usage, error) {
	rows, err := s.q.ListUsage(ctx)
	if err != nil {
		return nil, err
	}
	st := s.settings(ctx)
	var out []*pb.Usage
	for _, u := range rows {
		n, _ := s.q.CountActiveRunsByHarness(ctx, harnessOfLogin(u.Login))
		out = append(out, usagePB(u, int32(n), st.MaxParallelPerSubscription, st.DailySpendCapUsd))
	}
	return out, nil
}

func harnessOfLogin(login string) string {
	if i := strings.Index(login, ":"); i > 0 {
		return login[:i]
	}
	return login
}

// envelope is the text a coordinator host reads for one wake.
func envelope(kind, id, from, trust, name, text string) string {
	b, _ := json.Marshal(map[string]string{"kind": kind, "id": id, "from": from, "trust": trust, "name": name, "text": text})
	return string(b)
}
