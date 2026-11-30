package logins

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/common/wire"
)

func (s *Service) pushLoginUpdated(ctx context.Context, h string, ended bool) {
	ds := s.online.All()
	for _, d := range ds {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginUpdated{LoginUpdated: &pb.LoginUpdated{Id: loginID(h), Harness: h, Ended: ended}}})
	}
}

// signinReport is a LoginReport for a sign-in the app started, or for a renewal.
func (s *Service) SigninReport(ctx context.Context, d *fleet.Machine, l *pb.LoginReport) error {
	h, err := signinHarness(l.LoginId)
	if err != nil {
		return err
	}
	if l.Renewed {
		return s.renewReport(ctx, d, h, l)
	}
	if l.Run != "" {
		return s.waitOnShared(ctx, d, h, l.Run)
	}
	s.mu.Lock()
	r := s.signins[l.LoginId]
	if r != nil && r.machine != d.ID {
		r = nil
	}
	s.mu.Unlock()
	if r == nil {
		return nil
	}
	st := &pb.LoginStep{Id: l.LoginId, Harness: h, Url: l.Url, Code: l.Code, ExpiresMs: l.ExpiresMs, MachineName: d.Name}
	if m := methodOf(h, r.method); m != nil {
		st.Command = m.Command
	}
	if !l.Done {
		st.Kind = "confirm_code"
		if l.Paste {
			st.Kind = "paste_code"
		} else if l.Code == "" {
			st.Kind = "open_url"
		}
		s.loginStep(ctx, st)
		return nil
	}
	s.mu.Lock()
	delete(s.signins, l.LoginId)
	s.mu.Unlock()
	st.Url, st.Code = "", ""
	ok := l.Ok
	if ok {
		if err := s.storeSignin(ctx, d, h, l); err != nil {
			s.logger.Warn("store sign-in", "harness", h, "err", err)
			ok, l.Error = false, "the sign-in could not be stored"
		}
	}
	if ok {
		st.Kind = "done"
		s.clearLoginRequired(ctx, h)
		go s.host.ReplacePaused(context.WithoutCancel(ctx))
		go s.modelsAfterLogin(context.WithoutCancel(ctx), h)
	} else {
		st.Kind, st.Error = "failed", cmpStr(l.Error, "the sign-in did not finish")
	}
	s.host.Audit(ctx, d.ID, "login.done", map[string]any{"harness": h, "ok": ok, "shared": true})
	s.loginStep(ctx, st)
	s.loginChanged(ctx, h)
	return nil
}

func (s *Service) storeSignin(ctx context.Context, d *fleet.Machine, h string, l *pb.LoginReport) error {
	if h == "claude-code" {
		if strings.TrimSpace(l.Token) == "" {
			return errors.New("no token")
		}
		return s.host.SetCredential(ctx, auth.Identity{UserID: d.ID}, &pb.CredentialSet{Kind: "claude_token", Value: l.Token})
	}
	if l.File == "" {
		return errors.New("no login file")
	}
	li := readLoginFile(h, l.File)
	b := &Blob{File: l.File, Account: li.Account, Plan: li.Plan, RenewedMs: time.Now().UnixMilli(), State: "ok"}
	if !li.Expires.IsZero() {
		b.ExpiresMs = li.Expires.UnixMilli()
	}
	if err := s.putSharedLogin(ctx, h, b); err != nil {
		return err
	}
	s.pushLoginUpdated(ctx, h, false)
	return nil
}

// clearLoginRequired ends the harness's one sign-in item, and the per-computer items the shared sign-in replaces.
func (s *Service) clearLoginRequired(ctx context.Context, h string) {
	s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: loginID(h), Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{Harness: h, ExpiresMs: 1}}})
	if !sharedFile(h) {
		return
	}
	ms, err := s.q.ListMachines(ctx)
	if err != nil {
		return
	}
	for _, m := range ms {
		s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "login:" + h + ":" + m.ID, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: h, Machine: m.ID, MachineName: m.Name, ExpiresMs: 1,
		}}})
	}
}

// modelsAfterLogin reads the harness's model list again: a new sign-in can change it.
func (s *Service) modelsAfterLogin(ctx context.Context, h string) {
	s.host.ModelsChanged(ctx, h)
}

// loginFileChanged: in file mode the CLI renewed the file itself, so it is now the only valid copy; it replaces the
// stored one and the other computers drop theirs.
func (s *Service) FileChanged(ctx context.Context, d *fleet.Machine, c *pb.LoginFileChanged) error {
	if !sharedFile(c.Harness) || c.File == "" {
		return bad("not a shared login file")
	}
	b, err := s.Shared(ctx, c.Harness)
	if err != nil {
		return wire.Errf("not_found", "no shared sign-in for %s", c.Harness)
	}
	li := readLoginFile(c.Harness, c.File)
	b.File, b.RenewedMs, b.State, b.Hint = c.File, time.Now().UnixMilli(), "ok", ""
	if !li.Expires.IsZero() {
		b.ExpiresMs = li.Expires.UnixMilli()
	}
	if err := s.putSharedLogin(ctx, c.Harness, b); err != nil {
		return err
	}
	s.host.Audit(ctx, d.ID, "login.file_changed", map[string]string{"harness": c.Harness})
	s.pushLoginUpdated(ctx, c.Harness, false)
	s.loginChanged(ctx, c.Harness)
	return nil
}

// sharedLease adds a shared sign-in to a run's lease: Codex gets only the access token, Grok Build and OpenCode
// (on ChatGPT) the login file. It reports whether the run got one.
func (s *Service) Lease(ctx context.Context, h, model string, l *pb.Lease) bool {
	if !sharedFile(h) || l.Login == "api_key" {
		return false
	}
	if h == "opencode" && s.host.Provider(h, model) != "openai" {
		return false
	}
	b, err := s.Shared(ctx, h)
	if err != nil {
		return false
	}
	l.LoginId = loginID(h)
	if b.State == "expired" {
		// No token: the computer runs on its own sign-in if it has one, else the run waits on this sign-in's item.
		return false
	}
	if h == "codex" {
		li := readLoginFile(h, b.File)
		if li.Access == "" {
			return false
		}
		l.Token = &pb.LoginToken{AccessToken: li.Access, AccountId: li.AccountID, Plan: cmpStr(b.Plan, li.Plan), ExpiresMs: b.ExpiresMs}
		return true
	}
	l.File = b.File
	return true
}

// PausedSignedOut is why a thread stopped when you signed out of the shared sign-in it ran on; it goes on when you
// sign in again (or send it a message).
const PausedSignedOut = "Signed out"

// signOutShared ends a shared sign-in: runs holding it stop and their threads pause, and the stored file is deleted.
func (s *Service) signOutShared(ctx context.Context, who auth.Identity, h string) error {
	runs, err := s.q.RevokeLeases(ctx, store.RevokeLeasesParams{Kind: Kind, Name: h, Env: ""})
	if err != nil {
		return err
	}
	for _, id := range runs {
		r, err := s.q.GetRun(ctx, id)
		if err != nil || !slices.Contains([]string{"starting", "running"}, r.State) {
			continue
		}
		if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil && !slices.Contains([]string{"done", "failed", "paused"}, t.State) {
			s.host.SetThreadState(ctx, t.ID, "paused", PausedSignedOut, "Sign in again in Agents")
		}
		if d := s.online.Get(pgval.Text(r.MachineID)); d != nil {
			_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: id, Reason: "signed out"}}})
		}
	}
	if err := s.q.DeleteCredential(ctx, store.DeleteCredentialParams{Kind: Kind, Name: h, Env: ""}); err != nil {
		return err
	}
	s.host.Audit(ctx, who.UserID, "credential.revoke", map[string]string{"kind": Kind, "name": h, "delete": "yes"})
	return nil
}

// waitOnShared: a run on a computer with no sign-in of its own waits for the shared one, so its thread needs you
// under the harness's one sign-in item rather than a per-computer one.
func (s *Service) waitOnShared(ctx context.Context, d *fleet.Machine, h, run string) error {
	r, err := s.host.OwnRun(ctx, d, run)
	if err != nil {
		return err
	}
	what := loginNames[h]
	if what == "" {
		what = h
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil || (t.State != "working" && t.State != "review_ready" && t.State != "needs_you") {
		return nil //nolint:nilerr // the thread is gone or settled: nobody to tell
	}
	if t.State != "needs_you" {
		t = s.host.SetThreadState(ctx, t.ID, "needs_you", "Waiting for you to sign in to "+what, "")
	}
	if t.SignIn != loginID(h) {
		if nt, err := s.q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: t.ID, SignIn: loginID(h)}); err == nil {
			s.host.EmitThreadState(ctx, nt)
		}
		go s.host.ReplacePaused(context.WithoutCancel(ctx))
	}
	return nil
}
