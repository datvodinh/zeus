package broker

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/pairing"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/common/wire"
)

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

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
		if _, err := s.messages.Forward(ctx, who.Name, &pb.MessageForward{Stream: stream, Message: ev.Id, Thread: th}); err == nil {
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
	unix, win := s.installs.PairCommands(full)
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
	online := s.online.Is(m.ID)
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
		s.pairing.Approved(id)
	} else {
		if d := s.online.Get(id); d != nil {
			d.Conn.Close("revoked")
		}
		s.pairing.Denied(id)
		// A removed machine does not come back: its runs move now.
		s.hub.MoveRunsOff(ctx, id, "the computer was removed")
	}
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.machineView(ctx, m)}}})
	// An approved approval item for this pairing clears from the Inbox.
	s.inbox.ClearPairing(ctx, id, status)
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

// gatewayHost is what the app socket needs from the rest of the broker: the requests no feature owns yet.
type gatewayHost struct{ chatHost }

func (h gatewayHost) UserChat(ctx context.Context, who auth.Identity, project, text, replyTo string, atts ...*pb.ChatAttachment) (string, error) {
	return h.s.userChat(ctx, who, project, text, replyTo, atts...)
}

func (h gatewayHost) ThreadSpawn(ctx context.Context, who string, ts *pb.ThreadSpawn) (*pb.ThreadDetail, error) {
	return h.s.threadSpawn(ctx, who, ts)
}

func (h gatewayHost) ThreadDetail(ctx context.Context, id string) (*pb.ThreadDetail, error) {
	return h.s.threadDetail(ctx, id)
}

func (h gatewayHost) AnswerDecision(ctx context.Context, who auth.Identity, ans *pb.DecisionAnswer) error {
	return h.s.answerDecision(ctx, who, ans)
}

func (h gatewayHost) CreateSetupCode(ctx context.Context, req *pb.SetupCodeCreate) (*pb.SetupCode, error) {
	return h.s.createSetupCode(ctx, req)
}

func (h gatewayHost) SetHostScreen(ctx context.Context, who auth.Identity, id string, screen, agents *bool) error {
	return h.s.setHostScreen(ctx, who, id, screen, agents)
}

func (h gatewayHost) ScopeMachine(ctx context.Context, who auth.Identity, id, env string, harnesses []string, hostScripts *bool) error {
	return h.s.scopeMachine(ctx, who, id, env, harnesses, hostScripts)
}

func (h gatewayHost) DecideMachine(ctx context.Context, who auth.Identity, id, decision string) error {
	return h.s.decideMachine(ctx, who, id, decision)
}

func (h gatewayHost) RepoList(ctx context.Context) ([]string, error) { return h.s.repoList(ctx) }

func (h gatewayHost) OutputList(ctx context.Context, project string) (*pb.Outputs, error) {
	return h.s.outputList(ctx, project)
}

func (h gatewayHost) RegisterDevice(ctx context.Context, who auth.Identity, d *pb.DeviceRegister) error {
	return h.s.registerDevice(ctx, who, d)
}

func (h gatewayHost) HostHasLogin(ctx context.Context, c *pb.CoordinatorHost) bool {
	return h.s.hostHasLogin(ctx, c)
}

func (h gatewayHost) CheckHosts(ctx context.Context, hosts []*pb.CoordinatorHost) error {
	return h.s.checkHosts(ctx, hosts)
}

func (h gatewayHost) SaveSettings(ctx context.Context, st *pb.Settings) error {
	return h.s.saveSettings(ctx, st)
}
