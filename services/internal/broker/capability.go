package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/broker/store"
	"example.com/app/services/internal/common/capability"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

const (
	capCallsPerMinute = 20
	capCallTimeout    = 5 * time.Minute
)

// checkedCommands keeps the commands a capability node may declare; any other role declares none.
func checkedCommands(role string, cmds []*pb.CapabilityCommand) []*pb.CapabilityCommand {
	if role != "capability" {
		return nil
	}
	var out []*pb.CapabilityCommand
	for _, c := range cmds {
		if capability.Check(c) == nil && capability.Find(out, c.Name) == nil {
			out = append(out, c)
		}
	}
	return out
}

// nodesFor lists the capability nodes a thread may call: approved, and allowed for its project.
func (s *Server) nodesFor(ctx context.Context, t store.Thread) []store.Machine {
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil
	}
	var allowed []string
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil {
		allowed = pr.Machines
	}
	var out []store.Machine
	for _, m := range rows {
		if m.Role != "capability" || m.Status != "approved" {
			continue
		}
		if len(allowed) > 0 && !slices.Contains(allowed, m.Name) {
			continue
		}
		out = append(out, m)
	}
	return out
}

// nodeID is a node's session id (n_…), apart from thread ids.
func nodeID(m store.Machine) string { return "n_" + strings.TrimPrefix(m.ID, "m_") }

// nodeCard is how a capability node shows in sessions_list.
func (s *Server) nodeCard(m store.Machine) map[string]any {
	cmds := []map[string]any{}
	for _, c := range factsOf(m).Commands {
		args := []map[string]any{}
		for _, a := range c.Args {
			arg := map[string]any{"name": a.Name, "type": a.Type}
			if a.Min != 0 || a.Max != 0 {
				arg["min"], arg["max"] = a.Min, a.Max
			}
			if len(a.Enum) > 0 {
				arg["enum"] = a.Enum
			}
			if a.Pattern != "" {
				arg["pattern"] = a.Pattern
			}
			if a.Optional {
				arg["optional"] = true
			}
			args = append(args, arg)
		}
		cmds = append(cmds, map[string]any{"name": c.Name, "description": c.Description, "args": args, "returns": c.Returns, "write": c.Write})
	}
	return map[string]any{"id": nodeID(m), "name": m.Name, "kind": "capability", "env": m.Env, "status": map[bool]string{true: "idle", false: "offline"}[s.daemonFor(m.ID) != nil],
		"commands": cmds, "accepts": map[string]any{"inbound": "refuse", "modes": []string{}}, "call_with": "capability_call"}
}

// capabilityCall runs one typed command on a capability node for a thread. Every call is checked (node, project,
// environment, arguments, rate), approved by policy or in the Inbox with the resolved command shown, audited, and
// recorded for the node's Recent calls.
func (s *Server) capabilityCall(ctx context.Context, d *daemonSess, r store.Run, t store.Thread, args map[string]any) (string, error) {
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	refuse := func(msg string) (string, error) {
		b, _ := json.Marshal(map[string]any{"ok": false, "error": msg})
		return string(b), nil
	}
	nodeName, command := str("node"), str("command")
	var node *store.Machine
	for _, m := range s.nodesFor(ctx, t) {
		if m.Name == nodeName || nodeID(m) == nodeName {
			node = &m
			break
		}
	}
	if node == nil {
		return refuse(fmt.Sprintf("no capability node %q for this project; sessions_list kind=capability shows the ones you can call", nodeName))
	}
	cmd := capability.Find(factsOf(*node).Commands, command)
	if cmd == nil {
		return refuse(fmt.Sprintf("%s has no command %q; it answers %s", node.Name, command, strings.Join(capability.Names(factsOf(*node).Commands), ", ")))
	}
	if env := envOf(t); env != node.Env && cmd.Write {
		return refuse(fmt.Sprintf("a %s thread may only call read commands on a %s node", env, node.Env))
	}
	raw, _ := args["args"].(map[string]any)
	if raw == nil {
		raw = map[string]any{}
	}
	checked, err := capability.Args(cmd, raw)
	if err != nil {
		return refuse(err.Error())
	}
	if n, _ := s.q.CountThreadCallsSince(ctx, store.CountThreadCallsSinceParams{ThreadID: ptext(t.ID), CreatedAt: tsz(time.Now().Add(-time.Minute))}); n >= capCallsPerMinute {
		return "", wire.Errf("rate_limited", "too many capability calls this minute; wait and try again")
	}
	call := capability.Call(cmd, checked)
	argv := capability.Argv(cmd, checked)
	id := ids.New("cc")
	audit := map[string]any{"call": id, "node": node.ID, "node_name": node.Name, "env": node.Env, "command": cmd.Name, "args": checked,
		"argv": argv, "write": cmd.Write, "thread": t.ID, "run": r.ID}
	_ = s.q.AddCapabilityCall(ctx, store.AddCapabilityCallParams{ID: id, MachineID: node.ID, ThreadID: ptext(t.ID), Command: cmd.Name, Call: call, Write: cmd.Write})
	finish := func(status string, rows int, extra map[string]any) {
		_ = s.q.FinishCapabilityCall(ctx, store.FinishCapabilityCallParams{ID: id, Status: status, Rows: int32(rows)})
		detail := map[string]any{"call": id, "node": node.ID, "status": status, "rows": rows}
		for k, v := range extra {
			detail[k] = v
		}
		s.audit(ctx, "machine:"+d.id, "capability.result", detail)
	}

	allowed, reason := s.capabilityApproval(ctx, r, t, *node, cmd, call, checked, argv)
	audit["decision"] = map[bool]string{true: "allow", false: "deny"}[allowed]
	s.audit(ctx, "machine:"+d.id, "capability.call", audit)
	if !allowed {
		finish("denied", 0, map[string]any{"reason": reason})
		return refuse("not approved: " + reason)
	}
	nd := s.daemonFor(node.ID)
	if nd == nil {
		finish("failed", 0, map[string]any{"error": "offline"})
		return refuse(node.Name + " is offline")
	}
	ch := make(chan *pb.CapabilityResult, 1)
	s.mu.Lock()
	s.capCalls[id] = ch
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.capCalls, id)
		s.mu.Unlock()
	}()
	if err := nd.conn.Push(ctx, &pb.Event{Kind: &pb.Event_CapabilityRun{CapabilityRun: &pb.CapabilityRun{Call: id, Command: cmd.Name, Args: checked}}}); err != nil {
		finish("failed", 0, map[string]any{"error": err.Error()})
		return refuse(node.Name + " could not be reached")
	}
	var res *pb.CapabilityResult
	select {
	case res = <-ch:
	case <-time.After(capCallTimeout):
		finish("failed", 0, map[string]any{"error": "timeout"})
		return refuse(node.Name + " did not answer in time")
	case <-ctx.Done():
		finish("failed", 0, map[string]any{"error": "cancelled"})
		return refuse("the call was stopped")
	}
	extra := map[string]any{"exit": res.Exit, "truncated": res.Truncated}
	if res.Error != "" || res.Exit != 0 {
		extra["error"] = res.Error
		finish("failed", len(res.Rows), extra)
		b, _ := json.Marshal(map[string]any{"ok": false, "error": res.Error, "exit": res.Exit, "rows": nonNil(res.Rows)})
		return string(b), nil
	}
	finish("ok", len(res.Rows), extra)
	b, _ := json.Marshal(map[string]any{"ok": true, "node": node.Name, "call": call, "rows": nonNil(res.Rows), "truncated": res.Truncated})
	return string(b), nil
}

// capabilityApproval decides one call with the node's environment: reads collapse per command (so a prod read is
// asked once per thread), writes always ask with their exact arguments and never become an always-allow rule.
func (s *Server) capabilityApproval(ctx context.Context, r store.Run, t store.Thread, node store.Machine, cmd *pb.CapabilityCommand, call string,
	args map[string]string, argv []string) (bool, string) {
	key := node.Name + " " + cmd.Name + "("
	if cmd.Write {
		key = node.Name + " " + call
	} else {
		key += "*"
	}
	req := policy.Request{Project: t.ProjectID, Env: node.Env, Action: "capability", Detail: node.Name + " " + call, Harness: r.Harness, Write: cmd.Write, NowMs: time.Now().UnixMilli()}
	pattern := node.Env + "|capability|" + key
	req.ApprovedInThread = s.approvedInThread(ctx, t.ID, pattern)
	res := policy.Decide(s.rules(ctx), req)
	switch {
	case res.Effect == policy.Deny:
		return false, "blocked by policy"
	case res.Effect == policy.Allow && !cmd.Write:
		return true, ""
	}
	ap := &pb.Approval{
		Action: "capability", Detail: call, Env: node.Env, Machine: node.ID, NodeName: node.Name, Write: cmd.Write, Harness: r.Harness,
		Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, Risk: res.Risk, Why: cmd.Description,
	}
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil {
		ap.ProjectName = pr.Name
	}
	for _, a := range cmd.Args {
		if v, ok := args[a.Name]; ok && v != "" {
			ap.Facts = append(ap.Facts, "arg "+a.Name+" = "+v)
		}
	}
	cred := "none"
	if len(cmd.Secrets) > 0 {
		cred = strings.Join(cmd.Secrets, ", ") + " on " + node.Name
	}
	ap.Facts = append(ap.Facts, "credential "+cred, "argv "+capability.Quote(argv))
	if _, err := s.q.ScheduleRunByThread(ctx, ptext(t.ID)); err == nil {
		s.raiseInInbox(ctx, r.ID, t, ap, pattern)
		return false, call + " is not in this schedule's grant; allow it in the Inbox for the next run"
	}
	dec, err := s.waitInInbox(ctx, r.ID, t, ap, pattern)
	if err != nil {
		return false, err.Error()
	}
	return dec.GetDecision() == "allow", dec.GetReason()
}

func (s *Server) capabilityResult(d *daemonSess, res *pb.CapabilityResult) {
	s.mu.Lock()
	ch := s.capCalls[res.Call]
	s.mu.Unlock()
	if ch == nil {
		return
	}
	if row, err := s.q.GetCapabilityCall(context.Background(), res.Call); err != nil || row.MachineID != d.id {
		return
	}
	select {
	case ch <- res:
	default:
	}
}

// nodeCalls lists a node's recent calls for its detail page.
func (s *Server) nodeCalls(ctx context.Context, machine string) (*pb.NodeCallList, error) {
	rows, err := s.q.RecentCapabilityCalls(ctx, machine)
	if err != nil {
		return nil, err
	}
	out := &pb.NodeCallList{}
	for _, c := range rows {
		out.Calls = append(out.Calls, &pb.CapabilityCallInfo{Id: c.ID, Thread: text(c.ThreadID), ThreadTitle: c.ThreadTitle, Call: c.Call, Status: c.Status,
			Rows: c.Rows, AtMs: ms(c.CreatedAt)})
	}
	return out, nil
}
