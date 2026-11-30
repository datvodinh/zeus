package broker

import (
	"context"
	"encoding/json"
	"slices"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/common/wire"
)

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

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

// envelope is the text a coordinator host reads for one wake.
func envelope(kind, id, from, trust, name, text string) string {
	b, _ := json.Marshal(map[string]string{"kind": kind, "id": id, "from": from, "trust": trust, "name": name, "text": text})
	return string(b)
}

// outputList is the project's library: what its threads reported as outputs.
func (s *Server) outputList(ctx context.Context, project string) (*pb.Outputs, error) {
	rows, err := s.q.ListProjectOutputs(ctx, project)
	if err != nil {
		return nil, err
	}
	out := &pb.Outputs{}
	seen := map[string]bool{}
	for _, r := range rows {
		ev := &pb.StreamEvent{}
		if jsonIn.Unmarshal(r.Body, ev) != nil || ev.GetOutputAdded().GetOutput() == nil {
			continue
		}
		o := ev.GetOutputAdded().GetOutput()
		if seen[o.Id] {
			continue
		}
		seen[o.Id] = true
		out.Outputs = append(out.Outputs, &pb.OutputItem{Output: o, Thread: r.ThreadID, ThreadTitle: r.ThreadTitle, CreatedMs: ms(r.Ts)})
	}
	return out, nil
}

// gatewayHost is what the app socket needs from the rest of the broker: the requests no feature owns yet.
type gatewayHost struct{ chatHost }

func (h gatewayHost) UserChat(ctx context.Context, who auth.Identity, project, text, replyTo string, atts ...*pb.ChatAttachment) (string, error) {
	return h.s.coordinator.UserChat(ctx, who, project, text, replyTo, atts...)
}

func (h gatewayHost) ThreadSpawn(ctx context.Context, who string, ts *pb.ThreadSpawn) (*pb.ThreadDetail, error) {
	return h.s.threadSpawn(ctx, who, ts)
}

func (h gatewayHost) ThreadDetail(ctx context.Context, id string) (*pb.ThreadDetail, error) {
	return h.s.hub.Detail(ctx, id)
}

func (h gatewayHost) AnswerDecision(ctx context.Context, who auth.Identity, ans *pb.DecisionAnswer) error {
	return h.s.coordinator.AnswerDecision(ctx, who, ans)
}

func (h gatewayHost) CreateSetupCode(ctx context.Context, req *pb.SetupCodeCreate) (*pb.SetupCode, error) {
	return h.s.machines.SetupCode(ctx, req)
}

func (h gatewayHost) SetHostScreen(ctx context.Context, who auth.Identity, id string, screen, agents *bool) error {
	return h.s.setHostScreen(ctx, who, id, screen, agents)
}

func (h gatewayHost) ScopeMachine(ctx context.Context, who auth.Identity, id, env string, harnesses []string, hostScripts *bool) error {
	return h.s.machines.Scope(ctx, who.UserID, id, env, harnesses, hostScripts)
}

func (h gatewayHost) DecideMachine(ctx context.Context, who auth.Identity, id, decision string) error {
	return h.s.machines.Decide(ctx, who.UserID, id, decision)
}

func (h gatewayHost) SetMachineRole(ctx context.Context, who auth.Identity, id, role string) error {
	return h.s.machines.SetRole(ctx, who.UserID, id, role)
}

func (h gatewayHost) RepoList(ctx context.Context) ([]string, error) { return h.s.machines.Repos(ctx) }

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
