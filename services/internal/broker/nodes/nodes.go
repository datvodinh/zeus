// Package nodes is capability nodes: computers that answer a fixed set of checked commands for a project's threads.
package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/common/capability"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/text"
	"example.com/app/services/internal/common/wire"
)

// Host is what nodes needs from the rest of the broker.
type Host interface {
	Audit(ctx context.Context, actor, action string, detail any)
	// Commands are the commands a node said it answers.
	Commands(m store.Machine) []*pb.CapabilityCommand
	// EnvOf is the environment a thread works in.
	EnvOf(t store.Thread) string
	// Approve decides a call by policy, asking you when the policy says so; it returns why when the answer is no.
	Approve(ctx context.Context, r store.Run, t store.Thread, node store.Machine, cmd *pb.CapabilityCommand, call string, args map[string]string, argv []string) (bool, string)
}

// Service runs capability calls and keeps the ones waiting on their node's answer.
type Service struct {
	q      *store.Queries
	online *fleet.Online
	host   Host

	mu      sync.Mutex
	waiting map[string]chan *pb.CapabilityResult
}

func New(q *store.Queries, online *fleet.Online, host Host) *Service {
	return &Service{q: q, online: online, host: host, waiting: map[string]chan *pb.CapabilityResult{}}
}

const (
	capCallsPerMinute = 20
	capCallTimeout    = 5 * time.Minute
)

// For lists the capability nodes a thread may call: approved, and allowed for its project.
func (s *Service) For(ctx context.Context, t store.Thread) []store.Machine {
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

// ID is a node's session id (n_…), apart from thread ids.
func ID(m store.Machine) string { return "n_" + strings.TrimPrefix(m.ID, "m_") }

// Card is how a capability node shows in sessions_list.
func (s *Service) Card(m store.Machine) map[string]any {
	cmds := []map[string]any{}
	for _, c := range s.host.Commands(m) {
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
	return map[string]any{
		"id": ID(m), "name": m.Name, "kind": "capability", "env": m.Env, "status": map[bool]string{true: "idle", false: "offline"}[s.online.Get(m.ID) != nil],
		"commands": cmds, "accepts": map[string]any{"inbound": "refuse", "modes": []string{}}, "call_with": "capability_call",
	}
}

// Call runs one typed command on a capability node for a thread. Every call is checked (node, project,
// environment, arguments, rate), approved by policy or in the Inbox with the resolved command shown, audited, and
// recorded for the node's Recent calls.
func (s *Service) Call(ctx context.Context, d *fleet.Machine, r store.Run, t store.Thread, args map[string]any) (string, error) {
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	refuse := func(msg string) (string, error) {
		b, _ := json.Marshal(map[string]any{"ok": false, "error": msg})
		return string(b), nil
	}
	nodeName, command := str("node"), str("command")
	var node *store.Machine
	for _, m := range s.For(ctx, t) {
		if m.Name == nodeName || ID(m) == nodeName {
			node = &m
			break
		}
	}
	if node == nil {
		return refuse(fmt.Sprintf("no capability node %q for this project; sessions_list kind=capability shows the ones you can call", nodeName))
	}
	cmd := capability.Find(s.host.Commands(*node), command)
	if cmd == nil {
		return refuse(fmt.Sprintf("%s has no command %q; it answers %s", node.Name, command, strings.Join(capability.Names(s.host.Commands(*node)), ", ")))
	}
	if env := s.host.EnvOf(t); env != node.Env && cmd.Write {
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
	if n, _ := s.q.CountThreadCallsSince(ctx, store.CountThreadCallsSinceParams{ThreadID: pgval.PText(t.ID), CreatedAt: pgval.Tsz(time.Now().Add(-time.Minute))}); n >= capCallsPerMinute {
		return "", wire.Errf("rate_limited", "too many capability calls this minute; wait and try again")
	}
	call := capability.Call(cmd, checked)
	argv := capability.Argv(cmd, checked)
	id := ids.New("cc")
	audit := map[string]any{
		"call": id, "node": node.ID, "node_name": node.Name, "env": node.Env, "command": cmd.Name, "args": checked,
		"argv": argv, "write": cmd.Write, "thread": t.ID, "run": r.ID,
	}
	_ = s.q.AddCapabilityCall(ctx, store.AddCapabilityCallParams{ID: id, MachineID: node.ID, ThreadID: pgval.PText(t.ID), Command: cmd.Name, Call: call, Write: cmd.Write})
	finish := func(status string, rows int, extra map[string]any) {
		_ = s.q.FinishCapabilityCall(ctx, store.FinishCapabilityCallParams{ID: id, Status: status, Rows: int32(rows)})
		detail := map[string]any{"call": id, "node": node.ID, "status": status, "rows": rows}
		maps.Copy(detail, extra)
		s.host.Audit(ctx, "machine:"+d.ID, "capability.result", detail)
	}

	allowed, reason := s.host.Approve(ctx, r, t, *node, cmd, call, checked, argv)
	audit["decision"] = map[bool]string{true: "allow", false: "deny"}[allowed]
	s.host.Audit(ctx, "machine:"+d.ID, "capability.call", audit)
	if !allowed {
		finish("denied", 0, map[string]any{"reason": reason})
		return refuse("not approved: " + reason)
	}
	nd := s.online.Get(node.ID)
	if nd == nil {
		finish("failed", 0, map[string]any{"error": "offline"})
		return refuse(node.Name + " is offline")
	}
	ch := make(chan *pb.CapabilityResult, 1)
	s.mu.Lock()
	s.waiting[id] = ch
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.waiting, id)
		s.mu.Unlock()
	}()
	if err := nd.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_CapabilityRun{CapabilityRun: &pb.CapabilityRun{Call: id, Command: cmd.Name, Args: checked}}}); err != nil {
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
		b, _ := json.Marshal(map[string]any{"ok": false, "error": res.Error, "exit": res.Exit, "rows": text.NonNil(res.Rows)})
		return string(b), nil
	}
	finish("ok", len(res.Rows), extra)
	b, _ := json.Marshal(map[string]any{"ok": true, "node": node.Name, "call": call, "rows": text.NonNil(res.Rows), "truncated": res.Truncated})
	return string(b), nil
}

func (s *Service) Result(d *fleet.Machine, res *pb.CapabilityResult) {
	s.mu.Lock()
	ch := s.waiting[res.Call]
	s.mu.Unlock()
	if ch == nil {
		return
	}
	if row, err := s.q.GetCapabilityCall(context.Background(), res.Call); err != nil || row.MachineID != d.ID {
		return
	}
	select {
	case ch <- res:
	default:
	}
}

// Calls lists a node's recent calls for its detail page.
func (s *Service) Calls(ctx context.Context, machine string) (*pb.NodeCallList, error) {
	rows, err := s.q.RecentCapabilityCalls(ctx, machine)
	if err != nil {
		return nil, err
	}
	out := &pb.NodeCallList{}
	for _, c := range rows {
		out.Calls = append(out.Calls, &pb.CapabilityCallInfo{
			Id: c.ID, Thread: pgval.Text(c.ThreadID), ThreadTitle: c.ThreadTitle, Call: c.Call, Status: c.Status,
			Rows: c.Rows, AtMs: pgval.Ms(c.CreatedAt),
		})
	}
	return out, nil
}
