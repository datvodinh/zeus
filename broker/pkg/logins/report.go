package logins

import (
	"context"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// loginNames are what a thread waiting on each harness's sign-in says; harness names stay in the Inbox row.
var loginNames = map[string]string{"codex": "ChatGPT", "opencode": "ChatGPT", "grok-build": "Grok", "claude-code": "Claude"}

// Report: a machine's device-code sign-in shows in the Inbox under Sign In until it ends or you close it. A run waiting
// on it leaves its thread needing you.
func (s *Service) Report(ctx context.Context, d *computers.Machine, l *pb.LoginReport) error {
	defer s.said(d.ID, l)
	name := s.host.MachineName(ctx, d.ID)
	id := cardID(d.ID, l.Harness)
	what := loginNames[l.Harness]
	if what == "" {
		what = l.Harness
	}
	if l.Done {
		s.ends(ctx, &pb.LoginRequired{Harness: l.Harness, Machine: d.ID, MachineName: name, ExpiresMs: over}, l.Ok)
		s.host.Audit(ctx, d.ID, "login.done", map[string]any{"harness": l.Harness, "ok": l.Ok})
		return nil
	}
	card := &pb.LoginRequired{Harness: l.Harness, Machine: d.ID, MachineName: name, Code: l.Code, Url: l.Url, ExpiresMs: l.ExpiresMs}
	if l.Run == "" {
		if s.asked(d.ID, l.Harness) || s.closed(ctx, id) == nil {
			s.show(ctx, card)
			s.host.Audit(ctx, d.ID, "login.required", map[string]any{"harness": l.Harness})
		}
		return nil
	}
	r, err := s.host.OwnRun(ctx, d, l.Run)
	if err != nil {
		return err
	}
	t, err := s.host.Thread(ctx, r.ThreadID)
	switch {
	case err != nil:
		return nil
	case t.State == "working" || t.State == "review_ready":
		s.host.SetThreadState(ctx, t.ID, "needs_you", "Waiting for you to sign in to "+what, "")
		s.host.SetThreadSignIn(ctx, t.ID, id)
		go s.host.ReplacePaused(context.WithoutCancel(ctx))
	case t.State == "needs_you" && t.SignIn != id:
		s.host.SetThreadSignIn(ctx, t.ID, id)
	default:
		return nil
	}
	if ev := s.closed(ctx, id); ev != nil && pgval.Ms(r.CreatedAt) > ev.TsMs {
		s.show(ctx, card)
	}
	return nil
}

// CoordinatorReport shows the coordinator host's own sign-in in the Inbox, apart from every computer's.
func (s *Service) CoordinatorReport(ctx context.Context, l *pb.LoginReport) {
	if l.Done {
		s.ends(ctx, &pb.LoginRequired{Harness: l.Harness, Machine: coordinator, MachineName: "Coordinator", ExpiresMs: over}, l.Ok)
		s.host.Audit(ctx, coordinator, "login.done", map[string]any{"harness": l.Harness, "ok": l.Ok})
		return
	}
	if s.rests(ctx, l.Harness) {
		return
	}
	s.show(ctx, &pb.LoginRequired{Harness: l.Harness, Machine: coordinator, MachineName: "Coordinator", Code: l.Code, Url: l.Url, ExpiresMs: l.ExpiresMs})
	s.host.Audit(ctx, coordinator, "login.required", map[string]any{"harness": l.Harness})
}

func (s *Service) show(ctx context.Context, l *pb.LoginRequired) {
	s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{
		Id: cardID(l.Machine, l.Harness), Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: l},
	})
}
