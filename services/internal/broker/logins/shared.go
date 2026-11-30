package logins

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
)

// loginNames are what a thread waiting on each harness's sign-in says; harness names stay in the Inbox row.
var loginNames = map[string]string{"codex": "ChatGPT", "opencode": "ChatGPT", "grok-build": "Grok", "claude-code": "Claude"}

// loginReport: a machine's device-code sign-in shows in the Inbox under Sign In until it ends. A run waiting on it
// leaves its thread needing you.
func (s *Service) Report(ctx context.Context, d *fleet.Machine, l *pb.LoginReport) error {
	name := s.host.MachineName(ctx, d.ID)
	id := "login:" + l.Harness + ":" + d.ID
	what := loginNames[l.Harness]
	if what == "" {
		what = l.Harness
	}
	if l.Paste {
		return s.claudeSetupReport(ctx, d, name, id, l)
	}
	if l.Done {
		s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: l.Harness, Machine: d.ID, MachineName: name, ExpiresMs: 1,
		}}})
		s.host.Audit(ctx, d.ID, "login.done", map[string]any{"harness": l.Harness, "ok": l.Ok})
		return nil
	}
	if l.Run == "" {
		if sharedFile(l.Harness) {
			if _, err := s.Shared(ctx, l.Harness); err == nil {
				// The shared sign-in covers this computer; it is not asked for one of its own.
				return nil
			}
		}
		s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: l.Harness, Machine: d.ID, MachineName: name, Code: l.Code, Url: l.Url, ExpiresMs: l.ExpiresMs,
		}}})
		s.host.Audit(ctx, d.ID, "login.required", map[string]any{"harness": l.Harness})
		return nil
	}
	r, err := s.host.OwnRun(ctx, d, l.Run)
	if err != nil {
		return err
	}
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil && (t.State == "working" || t.State == "review_ready") {
		s.host.SetThreadState(ctx, t.ID, "needs_you", "Waiting for you to sign in to "+what, "")
		if nt, err := s.q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: t.ID, SignIn: id}); err == nil {
			s.host.EmitThreadState(ctx, nt)
		}
		go s.host.ReplacePaused(context.WithoutCancel(ctx))
	} else if err == nil && t.State == "needs_you" && t.SignIn != id {
		if nt, err := s.q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: t.ID, SignIn: id}); err == nil {
			s.host.EmitThreadState(ctx, nt)
		}
	}
	return nil
}

// coordLoginReport shows the coordinator host's own sign-in in the Inbox, apart from every computer's.
func (s *Service) CoordinatorReport(ctx context.Context, l *pb.LoginReport) {
	id := "login:" + l.Harness + ":coordinator"
	lr := &pb.LoginRequired{Harness: l.Harness, Machine: "coordinator", MachineName: "Coordinator", Code: l.Code, Url: l.Url, ExpiresMs: l.ExpiresMs}
	if l.Done {
		lr.Code, lr.Url, lr.ExpiresMs = "", "", 1
		s.host.Audit(ctx, "coordinator", "login.done", map[string]any{"harness": l.Harness, "ok": l.Ok})
		if l.Ok {
			defer s.host.BackOnPrimary(ctx)
		}
	} else {
		s.host.Audit(ctx, "coordinator", "login.required", map[string]any{"harness": l.Harness})
	}
	s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: lr}})
}
