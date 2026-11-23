package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/eventlog"
)

// loginNames are what the Inbox calls each harness's sign-in.
var loginNames = map[string]string{"codex": "ChatGPT", "grok-build": "Grok", "opencode": "OpenCode"}

// loginReport: a machine's device-code sign-in shows in the Inbox under Sign In until it ends. A run waiting on it
// leaves its thread needing you.
func (s *Server) loginReport(ctx context.Context, d *daemonSess, l *pb.LoginReport) error {
	name := s.machineName(ctx, d.id)
	id := "login:" + l.Harness + ":" + d.id
	what := loginNames[l.Harness]
	if what == "" {
		what = l.Harness
	}
	if l.Done {
		s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: l.Harness, Machine: d.id, MachineName: name, ExpiresMs: 1}}})
		s.audit(ctx, d.id, "login.done", map[string]any{"harness": l.Harness, "ok": l.Ok})
		return nil
	}
	if l.Run == "" {
		s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: l.Harness, Machine: d.id, MachineName: name, Code: l.Code, Url: l.Url, ExpiresMs: l.ExpiresMs}}})
		s.audit(ctx, d.id, "login.required", map[string]any{"harness": l.Harness})
		return nil
	}
	r, err := s.ownRun(ctx, d, l.Run)
	if err != nil {
		return err
	}
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil && (t.State == "working" || t.State == "review_ready") {
		s.setThreadState(ctx, t.ID, "needs_you", "Waiting for you to sign in to "+what+" on "+name, "Open the code in your Inbox under Sign In")
	}
	return nil
}
