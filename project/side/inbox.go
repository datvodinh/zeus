package side

import (
	"context"
	"slices"

	"example.com/app/project/agents"
	"example.com/app/project/policy"
	"example.com/app/project/schedules"
	"example.com/app/project/threads"
	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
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
	t, _ := h.s.Hub.Move(ctx, id, state, reason, fix)
	return t
}

func (h inboxHost) QueueWake(ctx context.Context, q *store.Queries, project, kind, env string) error {
	return h.s.Coordinator.QueueWake(ctx, q, project, kind, env)
}

func (h inboxHost) KickWakes() { h.s.Coordinator.KickWakes() }

func (h inboxHost) DeliverWith(ctx context.Context, thread, msg string, ev *pb.StreamEvent, also func(*store.Queries) error) error {
	return h.s.Hub.DeliverWith(ctx, thread, msg, ev, also)
}

func (h inboxHost) SaveRule(ctx context.Context, rule []byte) error {
	return h.s.control.SaveRule(ctx, rule)
}

func (h inboxHost) PushApproval(ap *pb.Approval) { h.s.control.PushApproval(ap) }

func (h inboxHost) PushQuestion(q *pb.Question) { h.s.control.PushQuestion(q) }

func (h inboxHost) PeerDecided(ctx context.Context, ap *pb.Approval, allowed bool, scope string) {
	h.s.Sessions.Decided(ctx, ap, allowed, scope)
}

func (h inboxHost) ConnectionAllowed(ctx context.Context, ap *pb.Approval) {
	if h.s.Hub.Credentials != nil {
		at := seam.ConnectionAt{Project: ap.Project, ProjectName: ap.ProjectName, Thread: ap.Thread, Title: ap.ThreadTitle}
		h.s.Hub.Credentials.Allow(ctx, at, ap.Detail)
	}
}

func (h inboxHost) ScheduleDecided(ctx context.Context, pattern, status, by, asked string) {
	h.s.Schedules.Decided(ctx, pattern, status, by, asked)
}

func (h inboxHost) RepositoryDecided(ctx context.Context, approval string, keep bool, by string) {
	h.s.State.Decide(ctx, approval, keep, by)
}

// ThreadEgress adds the hosts of the connections a thread may have to its allowlist (D20): a connection's values
// reach the run as they are, so where they are used is a host it is let reach without asking.
func (h inboxHost) ThreadEgress(ctx context.Context, thread string) []string {
	var out []string
	if sr, err := h.s.q.ScheduleRunByThread(ctx, pgval.PText(thread)); err == nil {
		if row, err := h.s.q.GetSchedule(ctx, sr.ScheduleID); err == nil {
			out = append(out, schedules.Of(row).Egress...)
		}
	}
	t, err := h.s.q.GetThread(ctx, thread)
	if err != nil || h.s.Hub.Credentials == nil {
		return out
	}
	named := threads.NeedsFromJSON(t.Needs).Secrets
	for _, c := range h.s.Hub.Credentials.Scopes(ctx) {
		if slices.Contains(named, c.Name) && h.s.Inbox.ConnectorApproved(ctx, thread, c.Name) {
			out = append(out, c.Hosts...)
		}
	}
	return out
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

// AllowMachine records an answered ask: always on the project's list, once with the thread it was for.
func (h inboxHost) AllowMachine(ctx context.Context, project, thread, machine string) {
	if thread == "" {
		h.s.Projects.AllowAlways(ctx, project, machine)
		return
	}
	h.s.Hub.AllowOnce(ctx, thread, machine)
	h.s.Projects.Changed(ctx, project, true)
}

// MachinesChanged places the threads that waited for a machine again, away from the request that answered the ask.
func (h inboxHost) MachinesChanged(ctx context.Context, project string) {
	h.s.Projects.Changed(ctx, project, true)
	go h.s.Hub.ReplacePaused(context.WithoutCancel(ctx))
}
