package threads

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/agents"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/broker/logins"
	"example.com/app/services/internal/common/wire"
)

// RunLease hands a run its model login (subscription first, API key as fallback) and its task token.
func (s *Hub) RunLease(ctx context.Context, d *fleet.Machine, req *pb.LeaseGet) (*pb.Lease, error) {
	r, err := s.host.OwnRun(ctx, d, req.Run)
	if err != nil {
		return nil, err
	}
	if slices.Equal(req.Kinds, []string{"api_key"}) {
		return s.helperKey(ctx, d, r)
	}
	if slices.Equal(req.Kinds, []string{"fallback_key"}) {
		return s.fallbackKey(ctx, d, r)
	}
	useKey := false
	if u, err := s.q.GetUsage(ctx, r.Harness+":subscription"); err == nil && u.Status == "limited" && u.ResetsAt.Valid && u.ResetsAt.Time.After(time.Now()) {
		useKey = true
	}
	if useKey {
		st := s.host.Settings(ctx)
		if u, err := s.q.GetUsage(ctx, r.Harness+":api_key"); err == nil && u.SpendTodayUsd >= st.DailySpendCapUsd {
			return nil, wire.Errf("unavailable", "the daily API spend cap is reached; waiting for the limit reset")
		}
	}
	g, err := s.lease.ModelLogin(ctx, r.Harness, r.Model, useKey)
	if err != nil && !errors.Is(err, lease.ErrNoLogin) {
		return nil, err
	}
	s.runLogin.Store(r.ID, g.Login)
	s.Credentials.RecordLease(ctx, g.Kind, g.Name, g.CredEnv, r, g.Expires)
	if g.Env == nil {
		g.Env = map[string]string{}
	}
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil {
		s.Credentials.LeaseSecrets(ctx, d, r, NeedsFromJSON(t.Needs).Secrets, g.Env)
	}
	s.host.Audit(ctx, d.ID, "lease.get", map[string]string{"run": r.ID, "login": g.Login})
	l := &pb.Lease{Env: g.Env, ExpiresMs: g.Expires.UnixMilli(), Login: g.Login}
	if s.Logins.Lease(ctx, d, r.Harness, r.Model, r.ID, l) {
		s.Credentials.RecordLease(ctx, logins.Kind, r.Harness, "", r, g.Expires)
	}
	// Claude Code on the key reads it through apiKeyHelper, never from its environment.
	if g.Login == "api_key" && r.Harness == "claude-code" {
		delete(l.Env, "ANTHROPIC_API_KEY")
		l.KeyHelper = true
	}
	return l, nil
}

// fallbackKey moves a live run onto its provider's API key when its machine cannot use the subscription sign-in.
func (s *Hub) fallbackKey(ctx context.Context, d *fleet.Machine, r store.Run) (*pb.Lease, error) {
	if r.State == "finished" || r.State == "failed" {
		return nil, wire.Errf("forbidden", "this run is over")
	}
	g, err := s.lease.ModelLogin(ctx, r.Harness, r.Model, true)
	if err != nil || g.Login != "api_key" {
		return nil, wire.Errf("not_found", "no API key for this agent")
	}
	s.runLogin.Store(r.ID, g.Login)
	s.Credentials.RecordLease(ctx, g.Kind, g.Name, g.CredEnv, r, g.Expires)
	s.host.Audit(ctx, d.ID, "lease.fallback_key", map[string]string{"run": r.ID, "key": g.Name})
	return &pb.Lease{Env: g.Env, ExpiresMs: g.Expires.UnixMilli(), Login: g.Login}, nil
}

// helperKey answers the key helper of a run that is on the API key, while the run is live and under the spend cap.
func (s *Hub) helperKey(ctx context.Context, d *fleet.Machine, r store.Run) (*pb.Lease, error) {
	if v, _ := s.runLogin.Load(r.ID); v != "api_key" || r.State == "finished" || r.State == "failed" {
		return nil, wire.Errf("forbidden", "this run is not on an API key")
	}
	if s.spendCapped(ctx, r.Harness) {
		return nil, wire.Errf("unavailable", "the daily API spend cap is reached; waiting for the limit reset")
	}
	g, err := s.lease.ModelLogin(ctx, r.Harness, r.Model, true)
	if err != nil || g.Login != "api_key" {
		return nil, wire.Errf("not_found", "no API key for this agent")
	}
	s.host.Audit(ctx, d.ID, "lease.api_key", map[string]string{"run": r.ID, "key": g.Name})
	return &pb.Lease{Env: map[string]string{"ANTHROPIC_API_KEY": g.Env["ANTHROPIC_API_KEY"]}, ExpiresMs: g.Expires.UnixMilli(), Login: g.Login}, nil
}

// UsageReport updates one meter and, on a limit, notes it in the thread.
func (s *Hub) UsageReport(ctx context.Context, u *pb.UsageReport) {
	if u.Usage == nil {
		return
	}
	login := u.Usage.Login
	if login == "" {
		return
	}
	resets := pgval.Tsz(time.UnixMilli(u.Usage.ResetsMs))
	if u.Usage.ResetsMs == 0 {
		resets.Valid = false
	}
	prev, _ := s.q.GetUsage(ctx, login)
	m, err := s.q.UpsertUsage(ctx, store.UpsertUsageParams{Login: login, Provider: u.Usage.Provider, Utilization: u.Usage.Utilization, WindowName: u.Usage.Window, ResetsAt: resets, Status: u.Usage.Status})
	if err != nil {
		return
	}
	st := s.host.Settings(ctx)
	n, _ := s.q.CountActiveRunsByHarness(ctx, harnessOfLogin(login))
	kind := "usage.updated"
	if m.Status == "limited" {
		kind = "usage.limit"
	}
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "usage:" + login, Kind: kind, Body: &pb.StreamEvent_Usage{Usage: &pb.UsageUpdated{Usage: UsagePB(m, int32(n), st.MaxParallelPerSubscription, st.DailySpendCapUsd)}}})
	if m.Status == "limited" && prev.Status != "limited" && u.Run != "" {
		if r, err := s.q.GetRun(ctx, u.Run); err == nil {
			until := ""
			if m.ResetsAt.Valid {
				until = m.ResetsAt.Time.Format("15:04")
			}
			line := "Waiting for the limit reset at " + until
			if s.lease.HasAPIKey(ctx, ProviderOf(r.Harness, "")) {
				line = "Using the API key until " + until
			}
			s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: line}}})
		}
	}
}

// AgentTool runs a session's agent MCP tool call (P1: message_coordinator, post_progress, report_output).
func (s *Hub) AgentTool(ctx context.Context, d *fleet.Machine, c *pb.AgentToolCall) (string, error) {
	r, err := s.host.OwnRun(ctx, d, c.Run)
	if err != nil {
		return "", err
	}
	if c.Tool == "open_pull_request" {
		return s.Forge.OpenPullRequest(ctx, d, c)
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return "", err
	}
	if c.Tool == "capability_call" {
		var args map[string]any
		_ = json.Unmarshal([]byte(c.ArgsJson), &args)
		return s.Nodes.Call(ctx, d, r, t, args)
	}
	return s.host.RunAgentTool(ctx, r, t, c.Tool, c.ArgsJson)
}

func (s *Hub) MachineName(ctx context.Context, id string) string {
	if m, err := s.q.GetMachine(ctx, id); err == nil {
		return m.Name
	}
	return ""
}

// SetRunState moves a run and tells the fleet when its machine starts or stops working.
func (s *Hub) SetRunState(ctx context.Context, id, state string) (store.Run, error) {
	r, err := s.q.SetRunState(ctx, store.SetRunStateParams{ID: id, State: state})
	if err == nil && r.MachineID.Valid {
		s.MachineChanged(ctx, r.MachineID.String)
	}
	return r, err
}

func (s *Hub) MachineChanged(ctx context.Context, id string) {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return
	}
	v := s.host.MachineView(ctx, m)
	s.mu.Lock()
	same := s.lastActivity[id] == v.Activity
	s.lastActivity[id] = v.Activity
	s.mu.Unlock()
	if same {
		return
	}
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: v}}})
}

// ModelFor is the model a new thread on this harness uses: its agent's, else the default for new threads when this
// harness's CLI lists it, else none (the CLI's own default).
func (s *Hub) ModelFor(ctx context.Context, harness string) string {
	if a := agents.For(s.Agents.List(ctx), harness); a != nil && a.Model != "" {
		return a.Model
	}
	if m := s.host.Settings(ctx).DefaultWorkerModel; m != "" && s.Models.Lists(ctx, harness, m) {
		return m
	}
	return ""
}
