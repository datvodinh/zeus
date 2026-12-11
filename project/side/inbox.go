package side

import (
	"context"

	"example.com/app/project/agents"
	"example.com/app/project/policy"
	"example.com/app/project/schedules"
	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// inboxHost is what the inbox package may use from the rest of the broker.
type inboxHost struct{ s *Side }

func (h inboxHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.Emit(ctx, stream, ev)
}

func (h inboxHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h inboxHost) Settings(ctx context.Context) *pb.Settings { return h.s.Settings(ctx) }

func (h inboxHost) AgentRules(ctx context.Context) []policy.Rule {
	return agents.Rules(h.s.Agents.List(ctx))
}

func (h inboxHost) Wake(ctx context.Context, project, kind, env string) {
	h.s.wake(ctx, project, kind, env)
}

func (h inboxHost) SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread {
	return h.s.Hub.SetState(ctx, id, state, reason, fix)
}

func (h inboxHost) Deliver(ctx context.Context, thread, msg, trust string, steer bool) {
	h.s.Hub.Deliver(ctx, thread, msg, trust, steer)
}

func (h inboxHost) SaveRule(ctx context.Context, rule []byte) error {
	return h.s.control.SaveRule(ctx, rule)
}

func (h inboxHost) PushApproval(ap *pb.Approval) { h.s.control.PushApproval(ap) }

func (h inboxHost) PushQuestion(q *pb.Question) { h.s.control.PushQuestion(q) }

func (h inboxHost) PushDecided(ctx context.Context, ap *pb.Approval, allowed bool) {
	h.s.Checkpoints.PushDecided(ctx, ap, allowed)
}

func (h inboxHost) PeerDecided(ctx context.Context, ap *pb.Approval, allowed bool, scope string) {
	h.s.Sessions.Decided(ctx, ap, allowed, scope)
}

func (h inboxHost) ScheduleDecided(ctx context.Context, pattern, status, by string) {
	h.s.Schedules.Decided(ctx, pattern, status, by)
}

func (h inboxHost) ScheduleEgress(ctx context.Context, thread string) []string {
	sr, err := h.s.q.ScheduleRunByThread(ctx, pgval.PText(thread))
	if err != nil {
		return nil
	}
	row, err := h.s.q.GetSchedule(ctx, sr.ScheduleID)
	if err != nil {
		return nil
	}
	return schedules.Of(row).Egress
}

func (h inboxHost) DefaultBranch(ctx context.Context, project string) string {
	pr, err := h.s.q.GetProject(ctx, project)
	if err != nil {
		return ""
	}
	return h.s.Forge.DefaultBranch(ctx, pr.Repository)
}

func (h inboxHost) DecideMachine(ctx context.Context, who who.Identity, id, decision string) error {
	return h.s.control.DecideMachine(ctx, who, id, decision)
}

func (h inboxHost) SteppedUp(ctx context.Context, id who.Identity) bool {
	return h.s.stepUp.SteppedUp(ctx, id)
}

func (h inboxHost) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	return h.s.control.MachineView(ctx, m)
}

func (h inboxHost) OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error) {
	return h.s.OwnRun(ctx, d, run)
}
