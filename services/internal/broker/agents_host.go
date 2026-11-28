package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/agents"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/policy"
)

// agentsHost and credentialsHost are what the agents and credentials packages may use from the rest of the broker.
type agentsHost struct{ s *Server }

func (h agentsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h agentsHost) ReplacePaused(ctx context.Context) { h.s.replacePaused(ctx) }

type credentialsHost struct{ agentsHost }

func (h credentialsHost) StopClaudeSetup(ctx context.Context) { h.s.logins.StopClaudeSetup(ctx) }

func (h credentialsHost) CancelRevoked(ctx context.Context, r store.Run) {
	d := h.s.daemonFor(text(r.MachineID))
	if d == nil {
		return
	}
	h.s.mu.Lock()
	h.s.release[r.ID] = true
	h.s.mu.Unlock()
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: r.ID, Reason: "credential revoked"}}})
}

func agentFor(as []*pb.Agent, harness string) *pb.Agent { return agents.For(as, harness) }

func agentRules(as []*pb.Agent) []policy.Rule { return agents.Rules(as) }

var knownHarnesses = agents.KnownHarnesses
