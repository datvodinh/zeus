package broker

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/common/capability"
)

// pairHost is what fleet's pairing needs from the broker.
type pairHost struct{ s *Server }

func (h pairHost) RequestPair(ctx context.Context, m store.Machine) { h.s.inbox.RequestPair(ctx, m) }

func (h pairHost) Facts(role string, f *pb.Machine) []byte {
	b, _ := json.Marshal(machineFacts{
		Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(),
		HostScreen: f.GetScreen().GetHost(), Commands: fleet.CheckedCommands(role, f.Commands),
	})
	return b
}

// machinesHost is what managing computers needs from the rest of the broker.
type machinesHost struct{ s *Server }

func (h machinesHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h machinesHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h machinesHost) MoveRunsOff(ctx context.Context, machine, why string) {
	h.s.hub.MoveRunsOff(ctx, machine, why)
}

func (h machinesHost) ReplacePaused(ctx context.Context) { h.s.hub.ReplacePaused(ctx) }

func (h machinesHost) HostHarnesses(ctx context.Context) []string {
	return hostHarnesses(h.s.settings(ctx))
}

func (h machinesHost) HostedProjects(ctx context.Context, machine string) []string {
	ps, _ := h.s.q.ProjectsHostedOn(ctx, machine)
	return ps
}

func (h machinesHost) ClearPairing(ctx context.Context, machine, status string) {
	h.s.inbox.ClearPairing(ctx, machine, status)
}

// nodesHost is what the nodes package needs from the broker.
type nodesHost struct{ s *Server }

func (h nodesHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h nodesHost) Commands(m store.Machine) []*pb.CapabilityCommand { return factsOf(m).Commands }

func (h nodesHost) EnvOf(t store.Thread) string { return envOf(t) }

// Approve decides one call with the node's environment: reads collapse per command (so a prod read is
// asked once per thread), writes always ask with their exact arguments and never become an always-allow rule.
func (h nodesHost) Approve(ctx context.Context, r store.Run, t store.Thread, node store.Machine, cmd *pb.CapabilityCommand, call string,
	args map[string]string, argv []string,
) (bool, string) {
	key := node.Name + " " + cmd.Name + "("
	if cmd.Write {
		key = node.Name + " " + call
	} else {
		key += "*"
	}
	req := policy.Request{Project: t.ProjectID, Env: node.Env, Action: "capability", Detail: node.Name + " " + call, Harness: r.Harness, Write: cmd.Write, NowMs: time.Now().UnixMilli()}
	pattern := node.Env + "|capability|" + key
	req.ApprovedInThread = h.s.inbox.ApprovedInThread(ctx, t.ID, pattern)
	res := policy.Decide(h.s.inbox.Rules(ctx), req)
	switch res.Effect {
	case policy.Deny:
		return false, "blocked by policy"
	case policy.Allow:
		return true, ""
	case policy.Ask:
		// Falls through to the approval below.
	}
	ap := &pb.Approval{
		Action: "capability", Detail: call, Env: node.Env, Machine: node.ID, NodeName: node.Name, Write: cmd.Write, Harness: r.Harness,
		Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, Risk: res.Risk, Why: cmd.Description,
	}
	if pr, err := h.s.q.GetProject(ctx, t.ProjectID); err == nil {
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
	if _, err := h.s.q.ScheduleRunByThread(ctx, ptext(t.ID)); err == nil {
		return false, h.s.inbox.RefuseUnattended(ctx, t, node.Name+" "+call).GetReason()
	}
	dec, err := h.s.inbox.Wait(ctx, r.ID, t, ap, pattern)
	if err != nil {
		return false, err.Error()
	}
	return dec.GetDecision() == "allow", dec.GetReason()
}
