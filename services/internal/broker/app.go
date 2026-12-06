package broker

import (
	"context"
	"encoding/base64"
	"net/http"
	"slices"

	"example.com/app/services/internal/broker/editor"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/backup"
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
	if err := s.q.PutSetting(ctx, store.PutSettingParams{Key: "workspace", Value: b}); err != nil {
		return err
	}
	// The computers that hold projects take the new settings at once.
	s.homes.Sync(ctx)
	return nil
}

// gatewayHost is what the app socket needs from the rest of the broker: the requests no feature owns yet.
type gatewayHost struct{ controlHost }

func (h gatewayHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h gatewayHost) Settings(ctx context.Context) *pb.Settings { return h.s.settings(ctx) }

func (h gatewayHost) CreateSetupCode(ctx context.Context, req *pb.SetupCodeCreate) (*pb.SetupCode, error) {
	return h.s.machines.SetupCode(ctx, req)
}

// mirrored has the computers that hold projects take a change to one of your computers at once, so the next thing
// they place is placed with it; without it they would learn of it at the next second's pass.
func (h gatewayHost) mirrored(ctx context.Context, err error) error {
	if err == nil {
		h.s.homes.Sync(ctx)
		// A computer that can now run a coordinator takes the projects that waited for one.
		h.s.Coordinator.TakeHosts(ctx)
	}
	return err
}

func (h gatewayHost) SetHostScreen(ctx context.Context, who auth.Identity, id string, screen, agents *bool) error {
	return h.mirrored(ctx, h.s.setHostScreen(ctx, who, id, screen, agents))
}

func (h gatewayHost) ScopeMachine(ctx context.Context, who auth.Identity, id, env string, harnesses []string, hostScripts *bool) error {
	return h.mirrored(ctx, h.s.machines.Scope(ctx, who.UserID, id, env, harnesses, hostScripts))
}

func (h gatewayHost) DecideMachine(ctx context.Context, who auth.Identity, id, decision string) error {
	return h.mirrored(ctx, h.s.machines.Decide(ctx, who.UserID, id, decision))
}

func (h gatewayHost) SetMachineRole(ctx context.Context, who auth.Identity, id, role string) error {
	return h.mirrored(ctx, h.s.machines.SetRole(ctx, who.UserID, id, role))
}

func (h gatewayHost) DescribeMachine(ctx context.Context, who auth.Identity, id string, description *string, labels *pb.MachineLabels) error {
	return h.mirrored(ctx, h.s.machines.Describe(ctx, who.UserID, id, description, labels))
}

func (h gatewayHost) RepoList(ctx context.Context) (*pb.Repos, error) { return h.s.machines.Repos(ctx) }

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

func (h gatewayHost) SetBackupKey(ctx context.Context, who auth.Identity, key string) error {
	if err := h.s.backups.SetKey(ctx, key); err != nil {
		return err
	}
	raw, _ := base64.StdEncoding.DecodeString(key)
	h.s.Audit(ctx, who.UserID, "backup.key", map[string]string{"key_id": backup.KeyID(raw)})
	return nil
}

func (h gatewayHost) Backups(ctx context.Context) (*pb.Backups, error) { return h.s.backups.List(ctx) }

func (h gatewayHost) BoxKey(machine string) (*pb.BoxKey, error) {
	m := h.s.online.Get(machine)
	if m == nil || m.Box == nil {
		return nil, wire.Errf("failed_precondition", "that computer is not connected")
	}
	return m.Box, nil
}

func (h gatewayHost) RestoreBackup(ctx context.Context, who auth.Identity, r *pb.BackupRestore) error {
	if err := h.s.backups.Restore(ctx, r.Project, r.Machine, r.Key); err != nil {
		return err
	}
	h.s.Audit(ctx, who.UserID, "backup.restore", map[string]string{"project": r.Project, "machine": r.Machine})
	return nil
}

// EditorOpen opens an editor on one of this workspace's computers for the person who asks, and writes it in the
// audit log: an editor is a terminal on that computer.
func (h gatewayHost) EditorOpen(ctx context.Context, who auth.Identity, req *pb.EditorOpen) (*pb.EditorSession, error) {
	s := h.s
	m, err := s.q.GetMachine(ctx, req.Machine)
	if err != nil || m.Status != "approved" {
		return nil, wire.Errf("not_found", "no such machine")
	}
	t := editor.Target{ID: m.ID, Env: m.Env, Offers: factsOf(m).Editor}
	if d := s.online.Get(m.ID); d != nil {
		t.Link = d.Conn
	}
	out, err := s.editors.Open(ctx, who.UserID, t, req)
	detail := map[string]string{"machine": m.ID, "name": m.Name, "project": req.Project, "thread": req.Thread}
	if err != nil {
		detail["refused"] = err.Error()
		s.audit(ctx, who.UserID, "editor.refused", detail)
		return nil, err
	}
	detail["session"], detail["folder"] = out.Id, out.Folder
	s.audit(ctx, who.UserID, "editor.open", detail)
	return out, nil
}

// editorConn takes a connection one of this workspace's computers opened for an editor it runs.
func (s *Server) editorConn(w http.ResponseWriter, r *http.Request) {
	m, _, code, why := s.pairing.CertMachine(r)
	if code != 0 {
		http.Error(w, why, code)
		return
	}
	s.editors.ServeConn(w, r, m.ID)
}
