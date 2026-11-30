package broker

import (
	"context"
	"slices"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
)

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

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

// gatewayHost is what the app socket needs from the rest of the broker: the requests no feature owns yet.
type gatewayHost struct{ controlHost }

func (h gatewayHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h gatewayHost) Settings(ctx context.Context) *pb.Settings { return h.s.settings(ctx) }

func (h gatewayHost) Usages(ctx context.Context) ([]*pb.Usage, error) { return h.s.Hub.Usages(ctx) }

func (h gatewayHost) UserChat(ctx context.Context, who auth.Identity, project, text, replyTo string, atts ...*pb.ChatAttachment) (string, error) {
	return h.s.Coordinator.UserChat(ctx, who, project, text, replyTo, atts...)
}

func (h gatewayHost) ThreadSpawn(ctx context.Context, who string, ts *pb.ThreadSpawn) (*pb.ThreadDetail, error) {
	id, err := h.s.Sessions.Spawn(ctx, who, ts)
	if err != nil {
		return nil, err
	}
	return h.s.Hub.Detail(ctx, id)
}

func (h gatewayHost) ThreadDetail(ctx context.Context, id string) (*pb.ThreadDetail, error) {
	return h.s.Hub.Detail(ctx, id)
}

func (h gatewayHost) AnswerDecision(ctx context.Context, who auth.Identity, ans *pb.DecisionAnswer) error {
	return h.s.Coordinator.AnswerDecision(ctx, who, ans)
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
	return h.s.OutputList(ctx, project)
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
