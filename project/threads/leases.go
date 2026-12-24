package threads

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"example.com/app/project/agents"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// RunLease hands a run the secrets its thread named (its connections), within each one's scope. Never a model
// sign-in or key: the control side stores none, and the agent runs on what its own computer is signed in with.
func (s *Hub) RunLease(ctx context.Context, d *computers.Machine, req *pb.LeaseGet) (*pb.Lease, error) {
	r, err := s.host.OwnRun(ctx, d, req.Run)
	if err != nil {
		return nil, err
	}
	l := &pb.Lease{Env: map[string]string{}}
	if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil {
		// Only the connections a person allowed this thread, or its schedule names (D16, D17).
		var approved []string
		for _, name := range NeedsFromJSON(t.Needs).Secrets {
			if s.Inbox.ConnectorApproved(ctx, t.ID, name) {
				approved = append(approved, name)
			}
		}
		s.noteAllowed(ctx, t, approved)
		if err := s.Credentials.LeaseSecrets(ctx, d, r, t.Title, approved, l); err != nil {
			return nil, err
		}
	}
	s.host.Audit(ctx, d.ID, "lease.get", map[string]string{"run": r.ID})
	l.ExpiresMs = time.Now().Add(time.Hour).UnixMilli()
	return l, nil
}

// noteAllowed tells the control side which connections the thread was allowed, for the Connections page. A thread
// allowed one before the page listed them, or reopened, is noted at its next lease; a schedule's runs are its
// schedule's, noted when you save it.
func (s *Hub) noteAllowed(ctx context.Context, t store.Thread, names []string) {
	if s.Credentials == nil || len(names) == 0 {
		return
	}
	if _, err := s.q.ScheduleRunByThread(ctx, pgval.PText(t.ID)); err == nil {
		return
	}
	at := seam.ConnectionAt{Project: t.ProjectID, Thread: t.ID, Title: t.Title}
	if p, err := s.q.GetProject(ctx, t.ProjectID); err == nil {
		at.ProjectName = p.Name
	}
	for _, name := range names {
		s.Credentials.Allow(ctx, at, name)
	}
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
	if u.Run != "" {
		// The run's computer knows what it ran on: its own sign-in, or a key in its daemon's environment.
		_, kind, _ := strings.Cut(login, ":")
		s.runLogin.Store(u.Run, kind)
	}
	prev, _ := s.q.GetUsage(ctx, login)
	m, err := s.q.UpsertUsage(ctx, store.UpsertUsageParams{Login: login, Provider: u.Usage.Provider, Utilization: u.Usage.Utilization, WindowName: u.Usage.Window, ResetsAt: resets, Status: u.Usage.Status, Windows: WindowsJSON(u.Usage)})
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
			s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: line}}})
		}
	}
}

// AgentTool runs a session's agent MCP tool call (P1: message_coordinator, post_progress, report_output). One that is in
// its agent's journal is carried out once, however often it is sent.
func (s *Hub) AgentTool(ctx context.Context, d *computers.Machine, c *pb.AgentToolCall) (*pb.AgentToolResult, error) {
	r, err := s.host.OwnRun(ctx, d, c.Run)
	if err != nil {
		return nil, err
	}
	if c.Call != "" {
		return s.Journals.Call(ctx, r.ThreadID, r.ID, c.Call, c.Line, func(ctx context.Context) (string, error) { return s.agentTool(ctx, d, r, c) })
	}
	out, err := s.agentTool(ctx, d, r, c)
	if err != nil {
		return nil, err
	}
	return &pb.AgentToolResult{ResultJson: out}, nil
}

func (s *Hub) agentTool(ctx context.Context, d *computers.Machine, r store.Run, c *pb.AgentToolCall) (string, error) {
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
