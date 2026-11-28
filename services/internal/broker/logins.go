package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
)

// loginNames are what a thread waiting on each harness's sign-in says; harness names stay in the Inbox row.
var loginNames = map[string]string{"codex": "ChatGPT", "opencode": "ChatGPT", "grok-build": "Grok"}

// loginReport: a machine's device-code sign-in shows in the Inbox under Sign In until it ends. A run waiting on it
// leaves its thread needing you.
func (s *Server) loginReport(ctx context.Context, d *daemonSess, l *pb.LoginReport) error {
	name := s.machineName(ctx, d.ID)
	id := "login:" + l.Harness + ":" + d.ID
	what := loginNames[l.Harness]
	if what == "" {
		what = l.Harness
	}
	if l.Paste {
		return s.claudeSetupReport(ctx, d, name, id, l)
	}
	if l.Done {
		s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: l.Harness, Machine: d.ID, MachineName: name, ExpiresMs: 1}}})
		s.audit(ctx, d.ID, "login.done", map[string]any{"harness": l.Harness, "ok": l.Ok})
		return nil
	}
	if l.Run == "" {
		if sharedFile(l.Harness) {
			if _, err := s.sharedLogin(ctx, l.Harness); err == nil {
				// The shared sign-in covers this computer; it is not asked for one of its own.
				return nil
			}
		}
		s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: l.Harness, Machine: d.ID, MachineName: name, Code: l.Code, Url: l.Url, ExpiresMs: l.ExpiresMs}}})
		s.audit(ctx, d.ID, "login.required", map[string]any{"harness": l.Harness})
		return nil
	}
	r, err := s.ownRun(ctx, d, l.Run)
	if err != nil {
		return err
	}
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil && (t.State == "working" || t.State == "review_ready") {
		s.setThreadState(ctx, t.ID, "needs_you", "Waiting for you to sign in to "+what, "")
		if nt, err := s.q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: t.ID, SignIn: id}); err == nil {
			s.emitThreadState(ctx, nt)
		}
		go s.replacePaused(context.WithoutCancel(ctx))
	} else if err == nil && t.State == "needs_you" && t.SignIn != id {
		if nt, err := s.q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: t.ID, SignIn: id}); err == nil {
			s.emitThreadState(ctx, nt)
		}
	}
	return nil
}

// coordLoginReport shows the coordinator host's own sign-in in the Inbox, apart from every computer's.
func (s *Server) coordLoginReport(ctx context.Context, l *pb.LoginReport) {
	id := "login:" + l.Harness + ":coordinator"
	lr := &pb.LoginRequired{Harness: l.Harness, Machine: "coordinator", MachineName: "Coordinator", Code: l.Code, Url: l.Url, ExpiresMs: l.ExpiresMs}
	if l.Done {
		lr.Code, lr.Url, lr.ExpiresMs = "", "", 1
		s.audit(ctx, "coordinator", "login.done", map[string]any{"harness": l.Harness, "ok": l.Ok})
		if l.Ok {
			defer s.backOnPrimary(ctx)
		}
	} else {
		s.audit(ctx, "coordinator", "login.required", map[string]any{"harness": l.Harness})
	}
	s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: lr}})
}

// backOnPrimary: once the coordinator signed in for the first host, projects that passed over it go back to it.
func (s *Server) backOnPrimary(ctx context.Context) {
	hosts := s.settings(ctx).CoordinatorHosts
	if len(hosts) == 0 || hosts[0].Harness != "opencode" || providerOf(hosts[0].Harness, hosts[0].Model) != "openai" || hosts[0].Login == "api_key" {
		return
	}
	rows, err := s.pool.Query(ctx, `UPDATE coordinator_state SET host_index = 0, host_session = '', switched_until = NULL WHERE host_index > 0 RETURNING project_id`)
	if err != nil {
		return
	}
	var projects []string
	for rows.Next() {
		var p string
		if rows.Scan(&p) == nil {
			projects = append(projects, p)
		}
	}
	rows.Close()
	for _, p := range projects {
		s.emit(ctx, eventlog.ChatStream(p), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: &pb.HostChanged{Harness: hosts[0].Harness, Model: hosts[0].Model, Reason: "signed_in"}}})
	}
}
