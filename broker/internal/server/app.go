package server

import (
	"cmp"
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"example.com/app/broker/internal/gateway/editor"

	"example.com/app/broker/internal/worker/backup"
	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	"example.com/app/project/policy"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

// hostSignedIn says whether any computer that can host the coordinator may be signed in to a host's agent: one
// whose daemon says yes, cannot tell (unknown), or said nothing of it. The broker holds no sign-in and no key, so this
// is all it knows; the host's computer finds out for good at its turn. OpenCode's free models need no sign-in.
func (s *Server) hostSignedIn(ctx context.Context, h *pb.CoordinatorHost) bool {
	if h.Harness == "opencode" && providerOf(h.Harness, h.Model) == "opencode" {
		return true
	}
	ms, err := s.q.ListMachines(ctx)
	if err != nil {
		return true
	}
	for _, m := range ms {
		if ok, _ := computers.CanHost(m, []string{h.Harness}); !ok {
			continue
		}
		if computers.SignInState(factsOf(m).SignIns, h.Harness) != "no" {
			return true
		}
	}
	return false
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
	for i, entry := range st.GetNetwork().GetBlocked() {
		host, ok := policy.BlockedHost(entry)
		if !ok {
			return &wire.Error{Code: "bad_request", Message: strings.TrimSpace(entry) + " is not a host", Reason: "host"}
		}
		st.Network.Blocked[i] = host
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
	}
	return err
}

func (h gatewayHost) SetHostScreen(ctx context.Context, who auth.Identity, id string, screen, agents *bool) error {
	return h.mirrored(ctx, h.s.setHostScreen(ctx, who, id, screen, agents))
}

func (h gatewayHost) SetRemoteDesktop(ctx context.Context, who auth.Identity, id string, on bool) error {
	return h.s.remote.Switch(ctx, who, id, on)
}

func (h gatewayHost) SetScreenSnapshots(ctx context.Context, who auth.Identity, id string, on bool) error {
	return h.s.snapshots.Switch(ctx, who, id, on)
}

func (h gatewayHost) RemoteWatch(ctx context.Context, v desktops.Viewer, w *pb.RemoteWatch) (*pb.ScreenLive, error) {
	if !w.On {
		h.s.remote.Leave(ctx, v, w.Machine)
		return nil, nil
	}
	return h.s.remote.Open(ctx, v, w.Machine, w.Codecs)
}

func (h gatewayHost) RemoteAnswer(ctx context.Context, v desktops.Viewer, a *pb.RemoteAnswer) error {
	return h.s.remote.Answer(ctx, v, a.Session, a.Sdp)
}

func (h gatewayHost) SetMachineSettings(ctx context.Context, who auth.Identity, id string, want *pb.MachineSettings) error {
	return h.s.machineSettings.Set(ctx, who, id, want)
}

// ScopeMachine lets scripts run outside the sandbox only behind a passkey: what they reach is the computer itself.
// One that already allows them may be sent so again.
func (h gatewayHost) ScopeMachine(ctx context.Context, who auth.Identity, id string, harnesses []string, hostScripts *bool) error {
	if hostScripts != nil && *hostScripts && !h.s.auth.SteppedUp(ctx, who) {
		if m, err := h.s.q.GetMachine(ctx, id); err != nil || !factsOf(m).HostScripts {
			return &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to run scripts outside the sandbox on " + cmp.Or(m.Name, "this machine"), Reason: "passkey"}
		}
	}
	return h.mirrored(ctx, h.s.machines.Scope(ctx, who.UserID, id, harnesses, hostScripts))
}

func (h gatewayHost) DecideMachine(ctx context.Context, who auth.Identity, id, decision string) error {
	return h.mirrored(ctx, h.s.machines.Decide(ctx, who.UserID, id, decision))
}

func (h gatewayHost) SteppedUp(ctx context.Context, who auth.Identity) bool {
	return h.s.auth.SteppedUp(ctx, who)
}

func (h gatewayHost) SetMachineRole(ctx context.Context, who auth.Identity, id, role string) error {
	return h.mirrored(ctx, h.s.machines.SetRole(ctx, who.UserID, id, role))
}

func (h gatewayHost) DescribeMachine(ctx context.Context, who auth.Identity, id string, description *string, labels *pb.MachineLabels) error {
	return h.mirrored(ctx, h.s.machines.Describe(ctx, who.UserID, id, description, labels))
}

func (h gatewayHost) RenameMachine(ctx context.Context, who auth.Identity, id, name string) error {
	return h.mirrored(ctx, h.s.machines.Rename(ctx, who.UserID, id, name))
}

func (h gatewayHost) RepoList(ctx context.Context) (*pb.Repos, error) { return h.s.machines.Repos(ctx) }

func (h gatewayHost) RegisterDevice(ctx context.Context, who auth.Identity, d *pb.DeviceRegister) error {
	return h.s.registerDevice(ctx, who, d)
}

func (h gatewayHost) HostSignedIn(ctx context.Context, c *pb.CoordinatorHost) bool {
	return h.s.hostSignedIn(ctx, c)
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
		return nil, wire.Errf("failed_precondition", "that machine is not connected")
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
// audit log: an editor is a terminal on that computer, so it needs a session that confirmed with its passkey.
func (h gatewayHost) EditorOpen(ctx context.Context, who auth.Identity, req *pb.EditorOpen, trees []*pb.EditorTree) (*pb.EditorSession, error) {
	s := h.s
	m, err := s.q.GetMachine(ctx, req.Machine)
	if err != nil || m.Status != "approved" {
		return nil, wire.Errf("not_found", "no such machine")
	}
	detail := map[string]string{"machine": m.ID, "name": m.Name, "project": req.Project, "thread": req.Thread}
	if !s.auth.SteppedUp(ctx, who) {
		detail["reason"] = "passkey"
		s.audit(ctx, who.UserID, "editor.refused", detail)
		return nil, &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to open an editor on " + m.Name, Reason: "passkey"}
	}
	picked, err := editor.Pick(trees, m.ID, req)
	if err != nil {
		detail["reason"], detail["refused"] = "tree", err.Error()
		s.audit(ctx, who.UserID, "editor.refused", detail)
		return nil, err
	}
	if len(req.Threads) > 0 {
		detail["threads"] = strings.Join(req.Threads, ",")
	}
	t := editor.Target{ID: m.ID, Offers: factsOf(m).Editor, Trees: picked}
	if d := s.online.Get(m.ID); d != nil {
		t.Link = d.Conn
	}
	out, err := s.editors.Open(ctx, who.UserID, t, req)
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
