package side

import (
	"context"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/capability"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/project/policy"
)

// nodesHost is what the nodes package needs from the broker.
type nodesHost struct{ s *Side }

func (h nodesHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h nodesHost) Commands(m store.Machine) []*pb.CapabilityCommand {
	return computers.FactsOf(m).Commands
}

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
	req.ApprovedInThread = h.s.Inbox.ApprovedInThread(ctx, t.ID, pattern)
	res := policy.Decide(h.s.Inbox.Rules(ctx), req)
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
	if _, err := h.s.q.ScheduleRunByThread(ctx, pgval.PText(t.ID)); err == nil {
		return false, h.s.Inbox.RefuseUnattended(ctx, t, node.Name+" "+call).GetReason()
	}
	dec, err := h.s.Inbox.Wait(ctx, r.ID, t, ap, pattern)
	if err != nil {
		return false, err.Error()
	}
	return dec.GetDecision() == "allow", dec.GetReason()
}
