package threads

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/project/agents"
	"example.com/app/project/journals"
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
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return nil, err
	}
	// Only the connections a person allowed this thread, or its schedule names (D16, D17).
	var approved []string
	for _, name := range NeedsFromJSON(t.Needs).Secrets {
		if s.Inbox.ConnectorApproved(ctx, t.ID, name) {
			approved = append(approved, name)
		}
	}
	s.noteAllowed(ctx, t, approved)
	l := &pb.Lease{Env: map[string]string{}}
	if err := s.Credentials.LeaseSecrets(ctx, d, r, t.Title, approved, l); err != nil {
		return nil, err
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

// UsageReport updates one meter, as an agent of a thread or a coordinator heard of its limits, and notes one in the thread.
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
	s.showUsage(ctx, login)
	if m.Status == "limited" && m.ResetsAt.Valid && !m.ResetsAt.Time.Equal(prev.ResetsAt.Time) {
		s.replaceAt(m.ResetsAt.Time) // threads wait for that too when none of them met it
	}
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

// showUsage shows the apps a meter as it is by now, so that the last they are shown is the last there is.
func (s *Hub) showUsage(ctx context.Context, login string) {
	s.usageMu.Lock()
	defer s.usageMu.Unlock()
	m, err := s.q.GetUsage(ctx, login)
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
}

// Cost adds what a turn has cost to its key's day, when its run is on a key.
func (s *Hub) Cost(ctx context.Context, r store.Run, usd float64) {
	if usd <= 0 || s.runOn(ctx, r) != "api_key" {
		return
	}
	login := r.Harness + ":api_key"
	if s.q.AddSpend(ctx, store.AddSpendParams{Login: login, Provider: ProviderOf(r.Harness, r.Model), Today: s.today(ctx), Usd: usd}) == nil {
		s.showUsage(ctx, login)
	}
}

// KeySpent says whether an agent is on a key on a computer, and that has cost its day's limit.
func (s *Hub) KeySpent(ctx context.Context, m store.Machine, harness string) (bool, error) {
	if computers.SignIn(computers.FactsOf(m).SignIns, harness).GetKind() != "api_key" {
		return false, nil
	}
	return s.keyOver(ctx, harness+":api_key")
}

// keyHolds keeps a run's agent from its next turn when its key has reached the daily limit: it has to leave, and its thread
// is placed as a new one is (finished). It also holds when nobody can tell: what waits is sent with the next heartbeat.
func (s *Hub) keyHolds(ctx context.Context, r store.Run) bool {
	m, err := s.q.GetMachine(ctx, pgval.Text(r.MachineID))
	if err != nil {
		return true
	}
	spent, err := s.KeySpent(ctx, m, r.Harness)
	if spent {
		s.StopRun(ctx, m.ID, r.ID, "limit")
	}
	return spent || err != nil
}

// SpentElsewhere takes what each key has cost today on your other computers, for a daily limit is for all of them. It says
// whether one has cost less than before, as after midnight: what waited may go on.
func (s *Hub) SpentElsewhere(usd map[string]float64) (less bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for login, cost := range s.elsewhere {
		less = less || usd[login] < cost
	}
	s.elsewhere = usd
	return less
}

func (s *Hub) spentElsewhere(login string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.elsewhere[login]
}

// EndSpendDay has every key begin a new day at nothing. The threads that waited for that go on.
func (s *Hub) EndSpendDay(ctx context.Context) {
	logins, _ := s.q.EndSpendDay(ctx, s.today(ctx))
	for _, login := range logins {
		s.showUsage(ctx, login)
	}
	if len(logins) > 0 {
		s.ReplacePaused(ctx)
	}
}

// SettingsChanged shows each meter with the limits that you have set by now. The threads that waited for one go on.
func (s *Hub) SettingsChanged(ctx context.Context) {
	us, _ := s.q.ListUsage(ctx)
	for _, u := range us {
		s.showUsage(ctx, u.Login)
	}
	s.ReplacePaused(ctx)
}

func (s *Hub) today(ctx context.Context) pgtype.Date {
	return pgtype.Date{Time: time.Now().In(s.host.TimeZone(ctx)), Valid: true}
}

// limited: the sign-in or key the run was on ran out mid-turn. The thread pauses until the reset and then resumes
// in the same session; nothing else is tried in its place.
func (s *Hub) limited(ctx context.Context, r store.Run, t store.Thread) {
	reset := s.ResetOf(ctx, r)
	paused := store.MoveThreadParams{
		ID: t.ID, State: "paused", InTurn: pgtype.Bool{Valid: true},
		Reason: "Waiting for the limit reset at " + reset.Format("15:04"), Fix: "It goes on by itself when the limit resets",
	}
	r, err := s.endRun(ctx, r, runEnd{state: "finished", summary: s.LastAgentText(ctx, t.ID, r.ID)}, func(q *store.Queries) error {
		_, err := q.MoveThread(ctx, paused)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // it was put to rest meanwhile
		}
		return err
	})
	if err != nil {
		return
	}
	s.StopRun(ctx, pgval.Text(r.MachineID), r.ID, "limit")
	s.EmitState(ctx, t)
	s.replaceAt(reset)
}

// ResetOf is when the limit that a run met is over, as its meter says, or in an hour when that does not say.
func (s *Hub) ResetOf(ctx context.Context, r store.Run) time.Time {
	now := time.Now()
	if u, err := s.q.GetUsage(ctx, r.Harness+":"+s.runOn(ctx, r)); err == nil && u.ResetsAt.Valid && u.ResetsAt.Time.After(now) {
		return u.ResetsAt.Time
	}
	return now.Add(time.Hour)
}

func (s *Hub) replaceAt(reset time.Time) {
	time.AfterFunc(time.Until(reset)+time.Second, func() { s.ReplacePaused(context.Background()) })
}

// AwaitResets has the threads that wait for a limit go on when that resets, also when the project's side was started
// again since they paused.
func (s *Hub) AwaitResets(ctx context.Context) {
	us, _ := s.q.ListUsage(ctx)
	for _, u := range us {
		if u.Status == "limited" && u.ResetsAt.Valid && u.ResetsAt.Time.After(time.Now()) {
			s.replaceAt(u.ResetsAt.Time)
		}
	}
}

// runOn is what a run is on, subscription or api_key: what its computer said with its usage, else what that
// computer's daemon found for the harness (a key in its environment is api_key).
func (s *Hub) runOn(ctx context.Context, r store.Run) string {
	if v, ok := s.runLogin.Load(r.ID); ok && v == "api_key" {
		return "api_key"
	} else if ok {
		return "subscription"
	}
	if m, err := s.q.GetMachine(ctx, pgval.Text(r.MachineID)); err == nil {
		if computers.SignIn(computers.FactsOf(m).SignIns, r.Harness).GetKind() == "api_key" {
			return "api_key"
		}
	}
	return "subscription"
}

// AgentTool runs a session's agent MCP tool call (P1: message_coordinator, post_progress, report_output). One that is in
// its agent's journal is carried out once, however often it is sent.
func (s *Hub) AgentTool(ctx context.Context, d *computers.Machine, c *pb.AgentToolCall) (*pb.AgentToolResult, error) {
	r, err := s.host.OwnRun(ctx, d, c.Run)
	if err != nil {
		return nil, err
	}
	if c.Call != "" {
		return s.Journals.Call(ctx, r.ThreadID, r.ID, c.Call, c.Line, func(ctx context.Context, again bool) (string, error) {
			if again && c.Tool != "ask_user" { // which finds its question
				return "", journals.ErrUnknown
			}
			return s.agentTool(ctx, d, r, c)
		})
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
	return s.host.RunAgentTool(ctx, r, t, c)
}

func (s *Hub) MachineName(ctx context.Context, id string) string {
	if m, err := s.q.GetMachine(ctx, id); err == nil {
		return m.Name
	}
	return ""
}

func isOver(r store.Run) bool { return r.State == "finished" || r.State == "failed" }

// runEnd is how a run ended.
type runEnd struct{ state, summary string }

// endRun ends a run with what becomes of its thread: both are so, or neither. A thread that is in a turn after it has to
// be placed again, by whoever ended the run or, when that one is stopped before, by PlaceStrays.
func (s *Hub) endRun(ctx context.Context, r store.Run, end runEnd, becomes func(q *store.Queries) error) (store.Run, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) (err error) {
		q := s.q.WithTx(tx)
		if err := cameTo(ctx, q, r, end.summary); err != nil {
			return err
		}
		if r, err = q.SetRunState(ctx, store.SetRunStateParams{ID: r.ID, State: end.state}); err != nil {
			return err
		}
		return becomes(q)
	})
	if err == nil {
		s.MachineChanged(ctx, pgval.Text(r.MachineID))
		s.emitRun(ctx, r, s.MachineName(ctx, pgval.Text(r.MachineID)))
	}
	return r, err
}

// closeRun ends the thread's live process, if any, with what becomes of the thread (endRun). why is for the run's computer.
func (s *Hub) closeRun(ctx context.Context, t store.Thread, why string, becomes func(q *store.Queries) (store.Thread, error)) (store.Thread, error) {
	r, err := s.q.ActiveRunForThread(ctx, t.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) (err error) { t, err = becomes(s.q.WithTx(tx)); return err })
		return t, err
	} else if err != nil {
		return t, err
	}
	r, err = s.endRun(ctx, r, runEnd{state: "finished", summary: s.LastAgentText(ctx, t.ID, r.ID)}, func(q *store.Queries) (err error) { t, err = becomes(q); return err })
	if err != nil {
		return t, err
	}
	s.sendMail(ctx, r) // its agent hears of it before it leaves
	s.StopRun(ctx, pgval.Text(r.MachineID), r.ID, why)
	return t, nil
}

// StopRun tells a run's computer to end it.
func (s *Hub) StopRun(ctx context.Context, machine, run, why string) {
	if d := s.online.Get(machine); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: run, Reason: why}}})
	}
}

// emitRun shows a run on its thread as it stands.
func (s *Hub) emitRun(ctx context.Context, r store.Run, machine string) {
	s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: "run:" + r.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: RunPB(r, machine)}}})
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
