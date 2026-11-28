package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/inbox"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/broker/schedules"
)

// inboxHost is what the inbox package may use from the rest of the broker.
type inboxHost struct{ s *Server }

func (h inboxHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h inboxHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h inboxHost) Settings(ctx context.Context) *pb.Settings { return h.s.settings(ctx) }

func (h inboxHost) AgentRules(ctx context.Context) []policy.Rule {
	return agentRules(h.s.agents.List(ctx))
}

func (h inboxHost) Wake(ctx context.Context, project, kind, env string) {
	h.s.wake(ctx, project, kind, env)
}

func (h inboxHost) SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread {
	return h.s.hub.SetState(ctx, id, state, reason, fix)
}

func (h inboxHost) Deliver(ctx context.Context, thread, msg, trust string, steer bool) {
	h.s.hub.Deliver(ctx, thread, msg, trust, steer)
}

func (h inboxHost) PushApproval(ap *pb.Approval) { h.s.pushApproval(ap) }

func (h inboxHost) PushQuestion(q *pb.Question) { h.s.pushQuestion(q) }

func (h inboxHost) PushDecided(ctx context.Context, ap *pb.Approval, allowed bool) {
	h.s.checkpoints.PushDecided(ctx, ap, allowed)
}

func (h inboxHost) PeerDecided(ctx context.Context, ap *pb.Approval, allowed bool, scope string) {
	h.s.sessions.Decided(ctx, ap, allowed, scope)
}

func (h inboxHost) ScheduleDecided(ctx context.Context, pattern, status, by string) {
	h.s.schedules.Decided(ctx, pattern, status, by)
}

func (h inboxHost) ScheduleEgress(ctx context.Context, thread string) []string {
	sr, err := h.s.q.ScheduleRunByThread(ctx, ptext(thread))
	if err != nil {
		return nil
	}
	row, err := h.s.q.GetSchedule(ctx, sr.ScheduleID)
	if err != nil {
		return nil
	}
	return schedules.Of(row).Egress
}

func (h inboxHost) DecideMachine(ctx context.Context, who auth.Identity, id, decision string) error {
	return h.s.decideMachine(ctx, who, id, decision)
}

func (h inboxHost) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	return h.s.machineView(ctx, m)
}

func (h inboxHost) OwnRun(ctx context.Context, d *fleet.Machine, run string) (store.Run, error) {
	return h.s.ownRun(ctx, d, run)
}

func questionItems(raw any) ([]*pb.QuestionItem, error) { return inbox.QuestionItems(raw) }
