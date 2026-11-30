package logins

import (
	"context"
	"slices"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/seam"
)

func (s *Service) pushLoginUpdated(ctx context.Context, h string, ended bool) {
	ds := s.online.All()
	for _, d := range ds {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginUpdated{LoginUpdated: &pb.LoginUpdated{Id: loginID(h), Harness: h, Ended: ended}}})
	}
}

// signinReport is a LoginReport for a sign-in the app started, or for a renewal.
func (s *Service) SigninReport(ctx context.Context, d *computers.Machine, l *pb.LoginReport) error {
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
	if r.done != nil && l.Done {
		defer close(r.done)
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

// storeSignin records that the computer the sign-in ran on keeps it. The sign-in itself never comes here.
func (s *Service) storeSignin(ctx context.Context, d *computers.Machine, h string, l *pb.LoginReport) error {
	return s.keptBy(ctx, d, h, l)
}

// clearLoginRequired ends the harness's one sign-in item, and the per-computer items the shared sign-in replaces.
func (s *Service) clearLoginRequired(ctx context.Context, h string) {
	s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: loginID(h), Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{Harness: h, ExpiresMs: 1}}})
	if !slices.Contains(kept, h) {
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

// loginFileChanged: in file mode the CLI renewed the file itself on the computer that ran it, so that file is now the
// only valid copy. It arrives sealed for the keeper and is passed on; while the keeper is off it waits here, still
// sealed, and goes on when the keeper is back.
func (s *Service) FileChanged(ctx context.Context, d *computers.Machine, c *pb.LoginFileChanged) error {
	if !sharedFile(c.Harness) || len(c.Sealed) == 0 {
		return bad("not a shared login file")
	}
	row, err := s.Shared(ctx, c.Harness)
	if err != nil {
		return wire.Errf("not_found", "no shared sign-in for %s", c.Harness)
	}
	if err := s.q.SetSharedLoginPending(ctx, store.SetSharedLoginPendingParams{Harness: c.Harness, Pending: c.Sealed}); err != nil {
		return err
	}
	s.host.Audit(ctx, d.ID, "login.file_changed", map[string]string{"harness": c.Harness})
	if keeper := s.online.Get(row.MachineID); keeper != nil {
		s.pushKeep(ctx, keeper, c.Harness, c.Sealed)
	}
	return nil
}

// PausedSignedOut is why a thread stopped when you signed out of the shared sign-in it ran on; it goes on when you
// sign in again (or send it a message).
const PausedSignedOut = seam.PausedSignedOut

// signOutShared ends a shared sign-in: runs holding it stop and their threads pause, and its record is deleted (the
// keeper deletes the sign-in itself when it hears).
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
	if err := s.q.DeleteSharedLogin(ctx, h); err != nil {
		return err
	}
	s.host.Audit(ctx, who.UserID, "credential.revoke", map[string]string{"kind": Kind, "name": h, "delete": "yes"})
	return nil
}

// waitOnShared: a run on a computer with no sign-in of its own waits for the shared one, so its thread needs you
// under the harness's one sign-in item rather than a per-computer one. When the sign-in is fine and only the
// computer that keeps it is off, the thread says which computer it waits for.
func (s *Service) waitOnShared(ctx context.Context, d *computers.Machine, h, run string) error {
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
	why := "Waiting for you to sign in to " + what
	if row, err := s.Shared(ctx, h); err == nil && row.State != "expired" && s.online.Get(row.MachineID) == nil {
		why = "Waiting for " + cmpStr(s.host.MachineName(ctx, row.MachineID), "the computer that keeps the sign-in") + " to come back"
	}
	if t.State != "needs_you" || t.Reason != why {
		t = s.host.SetThreadState(ctx, t.ID, "needs_you", why, "")
	}
	if t.SignIn != loginID(h) {
		if nt, err := s.q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: t.ID, SignIn: loginID(h)}); err == nil {
			s.host.EmitThreadState(ctx, nt)
		}
		go s.host.ReplacePaused(context.WithoutCancel(ctx))
	}
	return nil
}
