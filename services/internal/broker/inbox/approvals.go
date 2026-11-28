package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/broker/schedules"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// rules returns the defaults plus saved "always allow" rules.
func (s *Service) Rules(ctx context.Context) []policy.Rule {
	st := s.host.Settings(ctx)
	rules := policy.ForModes(st.EnvDefaults, networkOf(st))
	if b, err := s.q.GetSetting(ctx, "policy.saved"); err == nil {
		var saved []policy.Rule
		if json.Unmarshal(b, &saved) == nil {
			// Saved allow rules sit with the allow rules; deny rules still win.
			rules = append(rules, saved...)
		}
	}
	// The agent toggles are Dev allowances; "Ask every step" on Dev turns them off too.
	if policy.Mode(st.EnvDefaults, "dev") == "ask_every" {
		return rules
	}
	return append(rules, s.host.AgentRules(ctx)...)
}

func (s *Service) saveRule(ctx context.Context, r policy.Rule) {
	var saved []policy.Rule
	if b, err := s.q.GetSetting(ctx, "policy.saved"); err == nil {
		_ = json.Unmarshal(b, &saved)
	}
	saved = append(saved, r)
	b, _ := json.Marshal(saved)
	_ = s.q.PutSetting(ctx, store.PutSettingParams{Key: "policy.saved", Value: b})
}

// askApproval: policy first (milliseconds); anything left waits in the Inbox until you decide or it expires (deny).
func (s *Service) Ask(ctx context.Context, d *fleet.Machine, ask *pb.ApprovalAsk) (*pb.ApprovalDecision, error) {
	r, err := s.host.OwnRun(ctx, d, ask.Run)
	if err != nil {
		return nil, err
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return nil, err
	}
	m, _ := s.q.GetMachine(ctx, d.ID)
	ap := ask.Approval
	if ap == nil {
		return nil, bad("no approval")
	}
	ap.Env = m.Env
	ap.Machine = d.ID
	ap.Harness = r.Harness
	ap.Project, ap.Thread, ap.ThreadTitle = t.ProjectID, t.ID, t.Title
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil {
		ap.ProjectName = pr.Name
	}
	var worktree string
	if strings.HasPrefix(ap.Cwd, "/") {
		worktree = worktreeOf(ap.Cwd, t.ID)
	}
	req := policy.Request{Project: t.ProjectID, Env: m.Env, Action: ap.Action, Detail: ap.Detail, Cwd: ap.Cwd, Worktree: worktree, Harness: r.Harness, NowMs: time.Now().UnixMilli()}
	if work, ok := strings.CutSuffix(worktree, "/"+t.ID); ok && (ap.Action == "file_write" || ap.Action == "file_read") {
		// The daemon keeps the run's copy of the project's files at <work>/projects/<project>/<thread>.
		req.Files = work + "/projects/" + t.ProjectID + "/" + t.ID
	}
	if ap.Action == "network" {
		ap.Detail = hostOnly(ap.Detail)
		req.Detail, req.Host = ap.Detail, ap.Detail
		req.EgressAllowlist = s.egressAllowlist(ctx, t)
	}
	_, serr := s.q.ScheduleRunByThread(ctx, pgval.PText(t.ID))
	unattended := serr == nil
	pattern := policy.Pattern(req)
	req.ApprovedInThread = s.ApprovedInThread(ctx, t.ID, pattern)
	res := policy.Decide(s.Rules(ctx), req)
	ap.Risk = res.Risk
	switch res.Effect {
	case policy.Allow:
		s.host.Audit(ctx, "policy", "approval.allow", map[string]string{"run": r.ID, "detail": ap.Detail})
		if ap.Action == "network" {
			s.reachedHost(ctx, t, ap.Detail)
		}
		return &pb.ApprovalDecision{Decision: "allow"}, nil
	case policy.Deny:
		s.host.Audit(ctx, "policy", "approval.deny", map[string]string{"run": r.ID, "detail": ap.Detail})
		if ap.Action == "network" {
			return &pb.ApprovalDecision{Decision: "deny", Reason: ap.Detail + " is blocked in Settings > Network"}, nil
		}
		return &pb.ApprovalDecision{Decision: "deny", Reason: "Blocked by policy: this action is never allowed"}, nil
	}
	if unattended {
		return s.RefuseUnattended(ctx, t, ap.Detail), nil
	}
	return s.Wait(ctx, r.ID, t, ap, pattern)
}

// refuseUnattended: nobody is watching a scheduled run, so a step that would confirm with you is refused, with a
// line in its run log and no card.
func (s *Service) RefuseUnattended(ctx context.Context, t store.Thread, detail string) *pb.ApprovalDecision {
	reason := detail + " needs your confirmation, and a scheduled run does not ask; run it from a thread instead"
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: "Refused: " + reason}}})
	s.host.Audit(ctx, "policy", "approval.unattended", map[string]string{"thread": t.ID, "detail": detail})
	return &pb.ApprovalDecision{Decision: "deny", Reason: reason}
}

// hostOnly lowercases a host and drops a port.
func hostOnly(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	if host, port, err := net.SplitHostPort(h); err == nil && port != "" {
		h = host
	}
	return strings.Trim(h, "[]")
}

// reachedHost: the first time a thread reaches a host is a quiet line in its Details and an audit row.
func (s *Service) reachedHost(ctx context.Context, t store.Thread, host string) {
	if host == "" || strings.HasPrefix(host, "search: ") || slices.Contains(defaultEgress, host) {
		return
	}
	key := t.ID + "|" + host
	s.mu.Lock()
	if s.hostsSeen == nil {
		s.hostsSeen = map[string]bool{}
	}
	seen := s.hostsSeen[key]
	s.hostsSeen[key] = true
	s.mu.Unlock()
	if seen {
		return
	}
	s.host.Audit(ctx, "thread:"+t.ID, "network.first_contact", map[string]string{"thread": t.ID, "host": host})
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "host:" + t.ID + ":" + host, Visibility: "details", Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: "Reached " + host}}})
}

// networkOf is Settings > Network for the policy.
func networkOf(st *pb.Settings) policy.Network {
	n := policy.Network{ListedOnly: st.GetNetwork().GetListedOnly()}
	for _, h := range st.GetNetwork().GetBlocked() {
		if h = hostOnly(h); h != "" {
			n.Blocked = append(n.Blocked, h)
		}
	}
	return n
}

// defaultEgress is every run's network allowlist before grants and rules: the model APIs the harnesses use, and
// the code hosts and package registries a coding task needs. Every other host is reachable too unless Settings >
// Network blocks it; an environment set to "only listed hosts" reaches just these and a schedule's grant.
var defaultEgress = []string{
	"localhost", "api.anthropic.com", "statsig.anthropic.com", "*.anthropic.com", "claude.ai", "platform.claude.com", "api.openai.com", "chatgpt.com", "auth.openai.com",
	"generativelanguage.googleapis.com", "api.x.ai", "openrouter.ai",
	"github.com", "api.github.com", "codeload.github.com", "objects.githubusercontent.com", "raw.githubusercontent.com",
	"registry.npmjs.org", "pypi.org", "files.pythonhosted.org", "proxy.golang.org", "sum.golang.org", "storage.googleapis.com",
	"crates.io", "index.crates.io", "static.crates.io",
}

// egressAllowlist is the default list plus what a scheduled run's grant names.
func (s *Service) egressAllowlist(ctx context.Context, t store.Thread) []string {
	out := slices.Clone(defaultEgress)
	if sr, err := s.q.ScheduleRunByThread(ctx, pgval.PText(t.ID)); err == nil {
		if row, err := s.q.GetSchedule(ctx, sr.ScheduleID); err == nil {
			out = append(out, schedules.Of(row).Egress...)
		}
	}
	return out
}

// worktreeOf finds the run's own folder inside a cwd (…/wt/<run>/…).
// worktreeOf finds the thread's own folder in a path (daemons work in <work>/<thread id>).
func worktreeOf(cwd, thread string) string {
	if i := strings.Index(cwd+"/", "/"+thread+"/"); i >= 0 {
		return cwd[:i+len(thread)+1]
	}
	return ""
}

func (s *Service) ApprovedInThread(ctx context.Context, thread, pattern string) bool {
	var n int
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM approvals WHERE thread_id = $1 AND pattern = $2 AND status = 'allowed'`, thread, pattern).Scan(&n)
	return n > 0
}

func (s *Service) Wait(ctx context.Context, runID string, t store.Thread, ap *pb.Approval, pattern string) (*pb.ApprovalDecision, error) {
	// Identical pending requests collapse into one card with a count.
	if same, err := s.q.PendingByPattern(ctx, pattern); err == nil && len(same) > 0 {
		head := same[0]
		ch := s.waiter(head.ID)
		var body pb.Approval
		_ = jsonIn.Unmarshal(head.Body, &body)
		body.Count = int32(len(same) + 1)
		b, _ := jsonOut.Marshal(&body)
		_, _ = s.pool.Exec(ctx, `UPDATE approvals SET body = $2 WHERE id = $1`, head.ID, b)
		s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "ap:" + head.ID, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: &body}}})
		// This thread waits on the same card: point to it from the thread and chat too.
		if t.ID != "" && t.ID != body.Thread {
			s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "ap:" + head.ID, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: &body}}})
			s.host.SetThreadState(ctx, t.ID, "needs_you", "", "")
		}
		d, err := s.await(ctx, runID, head.ID, ch)
		if t.ID != "" && t.ID != body.Thread {
			if row, gerr := s.q.GetApproval(ctx, head.ID); gerr == nil {
				var done pb.Approval
				_ = jsonIn.Unmarshal(row.Body, &done)
				done.Status = row.Status
				s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "ap:" + head.ID, Kind: "approval.resolved", Body: &pb.StreamEvent_ApprovalResolved{ApprovalResolved: &pb.ApprovalResolved{Approval: &done}}})
			}
			if cur, gerr := s.q.GetThread(ctx, t.ID); gerr == nil && cur.State == "needs_you" {
				s.host.SetThreadState(ctx, t.ID, "working", "", "")
			}
		}
		return d, err
	}
	ap.Id = ids.New("ap")
	ap.Status = "pending"
	ap.Count = 1
	ap.CreatedMs = time.Now().UnixMilli()
	ap.ExpiresMs = time.Now().Add(s.cfg.ApprovalTTL).UnixMilli()
	if t.ID != "" {
		ap.Question = ids.New("q")
	}
	b, _ := jsonOut.Marshal(ap)
	ch := s.waiter(ap.Id)
	if _, err := s.q.CreateApproval(ctx, store.CreateApprovalParams{
		ID: ap.Id, RunID: pgval.PText(runID), ThreadID: pgval.PText(t.ID), ProjectID: pgval.PText(t.ProjectID), Pattern: pattern, Body: b,
		ExpiresAt: pgval.Tsz(time.UnixMilli(ap.ExpiresMs)),
	}); err != nil {
		return nil, err
	}
	s.Publish(ctx, ap, t)
	if ap.Question != "" {
		s.confirmQuestion(ctx, ap, runID)
	}
	return s.await(ctx, runID, ap.Id, ch)
}

func (s *Service) Publish(ctx context.Context, ap *pb.Approval, t store.Thread) {
	s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "ap:" + ap.Id, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: ap}}})
	go s.host.PushApproval(ap)
	if t.ID == "" {
		return
	}
	// Read-only pointers in the thread and in chat; approving happens only in the Inbox.
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "ap:" + ap.Id, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: ap}}})
	s.host.Emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Id: "ap:" + ap.Id, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: ap}}})
	s.host.SetThreadState(ctx, t.ID, "needs_you", "", "")
	s.host.Wake(ctx, t.ProjectID, "approval.requested", envelope("approval.requested", ap.Id, "thread", "relay", t.Title, ap.Action+": "+ap.Detail))
}

func (s *Service) waiter(id string) chan *pb.ApprovalDecision {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := s.approvals[id]
	if ch == nil {
		ch = make(chan *pb.ApprovalDecision, 64)
		s.approvals[id] = ch
	}
	return ch
}

func (s *Service) await(ctx context.Context, runID, id string, ch chan *pb.ApprovalDecision) (*pb.ApprovalDecision, error) {
	select {
	case d := <-ch:
		// Re-broadcast for other waiters on the same collapsed card.
		select {
		case ch <- d:
		default:
		}
		return d, nil
	case <-ctx.Done():
		return &pb.ApprovalDecision{Decision: "deny", Reason: "The machine lost its connection to the broker"}, nil
	}
}

func (s *Service) Pending(ctx context.Context) ([]*pb.Approval, error) {
	rows, err := s.q.PendingApprovals(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.Approval, 0, len(rows))
	for _, r := range rows {
		a := &pb.Approval{}
		_ = jsonIn.Unmarshal(r.Body, a)
		out = append(out, a)
	}
	return out, nil
}

// resolveApproval: only a member, only from the Inbox. A session can never call this.
func (s *Service) Resolve(ctx context.Context, who auth.Identity, res *pb.ApprovalResolve) error {
	status := map[string]string{"allow": "allowed", "deny": "denied"}[res.Decision]
	if status == "" {
		return bad("decision is allow or deny")
	}
	row, err := s.q.GetApproval(ctx, res.Id)
	if errors.Is(err, pgx.ErrNoRows) {
		return wire.Errf("not_found", "no such approval")
	}
	ap := &pb.Approval{}
	_ = jsonIn.Unmarshal(row.Body, ap)
	// Production: Hold to Approve, then the passkey (Face ID / Touch ID) within the last two minutes.
	if res.Scope == "always" && ap.Action == "capability" && ap.Write {
		return wire.Errf("forbidden", "a write command is approved one call at a time")
	}
	// A production write always needs the passkey, whatever the hold setting.
	prodWrite := ap.Action == "capability" && ap.Write
	if status == "allowed" && ap.Env == "prod" && ap.Action != "peer_message" && (prodWrite || s.host.Settings(ctx).ApproveProdWith != "hold") && !s.auth.SteppedUp(ctx, who) {
		return wire.Errf("forbidden", "confirm with your passkey to approve production")
	}
	if status == "allowed" && (ap.Action == "shell" || ap.Action == "push") {
		if r := policy.Decide(policy.Defaults(), policy.Request{Env: ap.Env, Action: ap.Action, Detail: ap.Detail}); r.Rule != nil && r.Rule.AlwaysBlocked {
			return wire.Errf("forbidden", "this action is always blocked, even when approved")
		}
	}
	row, err = s.q.DecideApproval(ctx, store.DecideApprovalParams{ID: res.Id, Status: status, DecidedBy: pgval.PText(who.UserID)})
	if err != nil {
		return wire.Errf("conflict", "already decided")
	}
	ap.Status = status
	ap.DecidedBy = who.Name
	s.host.Audit(ctx, who.UserID, "approval."+res.Decision, map[string]string{"id": res.Id, "scope": res.Scope, "detail": ap.Detail})
	if ap.Action == "peer_message" {
		s.host.PeerDecided(ctx, ap, status == "allowed", res.Scope)
	}
	if ap.Action == "push_branch" {
		s.host.PushDecided(ctx, ap, status == "allowed")
	}
	if res.Scope == "always" && status == "allowed" && ap.Action != "secret" && ap.Action != "peer_message" && ap.Action != "push_branch" {
		parts := strings.SplitN(row.Pattern, "|", 3)
		if len(parts) == 3 {
			rule := policy.Rule{Effect: policy.Allow, Project: ap.Project, Env: []string{parts[0]}, Action: []string{parts[1]}, Cmd: parts[2], Note: "always allow by " + who.Name,
				ID: ids.New("rule"), CreatedBy: who.Name, CreatedMs: time.Now().UnixMilli()}
			if rs := res.Rule; rs != nil {
				// A capability rule always covers one node's command, whatever the arguments.
				if strings.TrimSpace(rs.Pattern) != "" && ap.Action != "capability" {
					rule.Cmd = strings.TrimSpace(rs.Pattern)
				}
				if rs.Env != "" {
					rule.Env = []string{rs.Env}
				}
				if rs.Harness != "" {
					rule.Harness = []string{rs.Harness}
				}
				rule.ExpiresMs = rs.ExpiresMs
			}
			// Production and the short list (publishing, pushing to a default branch) are never always-allowed.
			firm := policy.Decide(policy.Defaults(), policy.Request{Env: ap.Env, Action: ap.Action, Detail: ap.Detail, Write: ap.Write})
			if !slices.Contains(rule.Env, "prod") && (firm.Rule == nil || !firm.Rule.Firm) {
				s.saveRule(ctx, rule)
			}
		}
	}
	s.finishApproval(ctx, ap, status, "Denied in the Inbox")
	if strings.HasPrefix(row.Pattern, "schedule:") {
		s.host.ScheduleDecided(ctx, row.Pattern, status, who.Name)
	}
	// Pairing approvals approve the machine itself.
	if ap.Action == "pair" {
		_ = s.host.DecideMachine(ctx, who, ap.Machine, map[string]string{"allowed": "approve", "denied": "revoke"}[status])
	}
	return nil
}

func (s *Service) finishApproval(ctx context.Context, ap *pb.Approval, status, denyReason string) {
	s.logger.Info("approval decided", "id", ap.Id, "status", status, "action", ap.Action)
	if ap.Question != "" {
		s.foldPolicyQuestion(ctx, ap.Id, status, ap.DecidedBy)
	}
	s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "ap:" + ap.Id, Kind: "approval.resolved", Body: &pb.StreamEvent_ApprovalResolved{ApprovalResolved: &pb.ApprovalResolved{Approval: ap}}})
	if ap.Thread != "" {
		s.host.Emit(ctx, eventlog.ThreadStream(ap.Thread), &pb.StreamEvent{Id: "ap:" + ap.Id, Kind: "approval.resolved", Body: &pb.StreamEvent_ApprovalResolved{ApprovalResolved: &pb.ApprovalResolved{Approval: ap}}})
		s.host.Emit(ctx, eventlog.ChatStream(ap.Project), &pb.StreamEvent{Id: "ap:" + ap.Id, Kind: "approval.resolved", Body: &pb.StreamEvent_ApprovalResolved{ApprovalResolved: &pb.ApprovalResolved{Approval: ap}}})
		if t, err := s.q.GetThread(ctx, ap.Thread); err == nil && t.State == "needs_you" && ap.Action != "peer_message" && ap.Action != "push_branch" {
			s.host.SetThreadState(ctx, t.ID, "working", "", "")
		}
	}
	dec := &pb.ApprovalDecision{Decision: "allow"}
	if status != "allowed" {
		dec = &pb.ApprovalDecision{Decision: "deny", Reason: denyReason}
	}
	s.mu.Lock()
	ch := s.approvals[ap.Id]
	delete(s.approvals, ap.Id)
	s.mu.Unlock()
	if ch != nil {
		ch <- dec
	}
}

func (s *Service) Expire(ctx context.Context) {
	rows, err := s.q.ExpireApprovals(ctx)
	if err != nil {
		return
	}
	for _, r := range rows {
		ap := &pb.Approval{}
		_ = jsonIn.Unmarshal(r.Body, ap)
		ap.Status = "expired"
		s.finishApproval(ctx, ap, "expired", "No answer in time, so it was denied")
	}
}

// requestPairApproval puts "approve this new machine" in the Inbox.
func (s *Service) RequestPair(ctx context.Context, m store.Machine) {
	ap := &pb.Approval{
		Id: ids.New("ap"), Machine: m.ID, Env: m.Env, Action: "pair", Detail: m.Name + " (" + m.Os + ", " + m.Role + ")",
		Risk: "medium", Why: "A new computer asked to join with a setup code", Status: "pending", Count: 1,
		CreatedMs: time.Now().UnixMilli(), ExpiresMs: time.Now().Add(15 * time.Minute).UnixMilli(),
	}
	b, _ := jsonOut.Marshal(ap)
	if _, err := s.q.CreateApproval(ctx, store.CreateApprovalParams{ID: ap.Id, Pattern: "pair|" + m.ID, Body: b, ExpiresAt: pgval.Tsz(time.UnixMilli(ap.ExpiresMs))}); err != nil {
		s.logger.Error("pair approval", "err", err)
		return
	}
	s.Publish(ctx, ap, store.Thread{})
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + m.ID, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.host.MachineView(ctx, m)}}})
}

// clearPairingApproval resolves the pairing card when the machine was decided from Machines instead.
func (s *Service) ClearPairing(ctx context.Context, machine, status string) {
	rows, err := s.q.PendingByPattern(ctx, "pair|"+machine)
	if err != nil {
		return
	}
	st := map[string]string{"approved": "allowed", "revoked": "denied"}[status]
	for _, r := range rows {
		if _, err := s.q.DecideApproval(ctx, store.DecideApprovalParams{ID: r.ID, Status: st}); err != nil {
			continue
		}
		ap := &pb.Approval{}
		_ = jsonIn.Unmarshal(r.Body, ap)
		ap.Status = st
		s.finishApproval(ctx, ap, st, "")
	}
}
