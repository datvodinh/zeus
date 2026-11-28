package broker

import (
	"context"
	"slices"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
)

// The Claude subscription is signed in once for the whole workspace (contract section 9): while no claude_token is
// stored, the first machine with Claude Code runs `claude setup-token`. Its Inbox item opens the sign-in page, the
// code that page shows is pasted back (LoginCode), and the token the setup prints is stored here, so every machine
// paired later gets it as its login without signing in.

func (s *Server) hasClaudeToken(ctx context.Context) bool {
	_, err := s.q.GetCredentialScope(ctx, store.GetCredentialScopeParams{Kind: "claude_token", Name: "claude", Env: ""})
	return err == nil
}

// offerClaudeSetup starts the setup on a machine that just connected, when none is stored and none runs elsewhere.
func (s *Server) offerClaudeSetup(ctx context.Context, d *daemonSess, harnesses []string) {
	if !slices.Contains(harnesses, "claude-code") || s.hasClaudeToken(ctx) {
		return
	}
	s.mu.Lock()
	if s.claudeSetup != "" {
		s.mu.Unlock()
		return
	}
	s.claudeSetup = d.ID
	s.mu.Unlock()
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ClaudeSetup{ClaudeSetup: &pb.ClaudeSetup{}}}); err != nil {
		s.endClaudeSetup(ctx, d.ID)
	}
}

// claudeSetupReport shows the setup's sign-in page in the Inbox, or ends it: a token is stored as the workspace's
// Claude login.
func (s *Server) claudeSetupReport(ctx context.Context, d *daemonSess, name, id string, l *pb.LoginReport) error {
	if !l.Done {
		s.mu.Lock()
		s.claudeSetup, s.claudeShown = d.ID, true
		s.mu.Unlock()
		s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: id, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: l.Harness, Machine: d.ID, MachineName: name, Url: l.Url, ExpiresMs: l.ExpiresMs, Paste: true}}})
		s.audit(ctx, d.ID, "login.required", map[string]any{"harness": l.Harness})
		return nil
	}
	if l.Ok && strings.TrimSpace(l.Token) != "" {
		if err := s.setCredential(ctx, auth.Identity{UserID: d.ID}, &pb.CredentialSet{Kind: "claude_token", Value: l.Token}); err != nil {
			s.logger.Warn("claude setup token", "machine", d.ID, "err", err)
			l.Ok = false
		}
	}
	s.audit(ctx, d.ID, "login.done", map[string]any{"harness": l.Harness, "ok": l.Ok})
	s.endClaudeSetup(ctx, d.ID)
	return nil
}

// endClaudeSetup clears the setup on that machine and its Inbox item, if it showed one.
func (s *Server) endClaudeSetup(ctx context.Context, machine string) {
	s.mu.Lock()
	if s.claudeSetup != machine {
		s.mu.Unlock()
		return
	}
	shown := s.claudeShown
	s.claudeSetup, s.claudeShown = "", false
	s.mu.Unlock()
	if shown {
		s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "login:claude-code:" + machine, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: "claude-code", Machine: machine, MachineName: s.machineName(ctx, machine), ExpiresMs: 1}}})
	}
}

// stopClaudeSetup ends a setup that is no longer needed: a token was stored.
func (s *Server) stopClaudeSetup(ctx context.Context) {
	s.mu.Lock()
	machine := s.claudeSetup
	s.mu.Unlock()
	if machine == "" {
		return
	}
	if d := s.daemonFor(machine); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ClaudeSetup{ClaudeSetup: &pb.ClaudeSetup{Stop: true}}})
	}
	s.endClaudeSetup(ctx, machine)
}

// loginCode passes the code you pasted to the machine whose setup asked for it.
func (s *Server) loginCode(ctx context.Context, who auth.Identity, c *pb.LoginCode) error {
	machine, ok := strings.CutPrefix(c.Id, "login:claude-code:")
	code := strings.TrimSpace(c.Code)
	if !ok || code == "" {
		return bad("paste the code the sign-in page showed")
	}
	s.mu.Lock()
	running := s.claudeSetup == machine
	s.mu.Unlock()
	d := s.daemonFor(machine)
	if !running || d == nil {
		return bad("that sign-in has ended")
	}
	s.audit(ctx, who.UserID, "login.code", map[string]any{"harness": "claude-code", "machine": machine})
	return d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ClaudeSetup{ClaudeSetup: &pb.ClaudeSetup{Code: code}}})
}
