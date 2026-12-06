package side

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/who"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/project/sessions"
	"example.com/app/services/internal/project/threads"
	"example.com/app/services/internal/seam"
)

// threadsHost is what the threads package needs from the broker.
type threadsHost struct{ s *Side }

func (h threadsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.Emit(ctx, stream, ev)
}

func (h threadsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h threadsHost) MachineName(ctx context.Context, id string) string {
	return h.s.Hub.MachineName(ctx, id)
}

func (h threadsHost) EmitThreadState(ctx context.Context, t store.Thread) { h.s.Hub.EmitState(ctx, t) }

// forgeHost is what the forge package needs from the broker.
type forgeHost struct{ threadsHost }

func (h forgeHost) OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error) {
	return h.s.OwnRun(ctx, d, run)
}

func (h forgeHost) Repo(t store.Thread) string { return threads.NeedsFromJSON(t.Needs).GetRepo() }

func (h forgeHost) SteppedUp(ctx context.Context, id who.Identity) bool {
	return h.s.stepUp.SteppedUp(ctx, id)
}

func (h forgeHost) Ask(ctx context.Context, d *computers.Machine, a *pb.ApprovalAsk) (*pb.ApprovalDecision, error) {
	return h.s.Inbox.Ask(ctx, d, a)
}

// hubHost is what the threads hub needs from the broker: the chat and coordinator side, agent sessions and the apps.
type hubHost struct{ threadsHost }

func (h hubHost) Settings(ctx context.Context) *pb.Settings { return h.s.Settings(ctx) }

func (h hubHost) Wake(ctx context.Context, project, kind, env string) {
	h.s.wake(ctx, project, kind, env)
}

func (h hubHost) Envelope(kind, id, from, trust, name, text string) string {
	return Envelope(kind, id, from, trust, name, text)
}

func (h hubHost) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	return h.s.control.MachineView(ctx, m)
}

func (h hubHost) OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error) {
	return h.s.OwnRun(ctx, d, run)
}

func (h hubHost) ReplyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error) {
	return h.s.replyRef(ctx, stream, id)
}

func (h hubHost) RunAgentTool(ctx context.Context, r store.Run, t store.Thread, tool, argsJSON string) (string, error) {
	return h.s.Coordinator.AgentTool(ctx, r, t, tool, argsJSON)
}

func (h hubHost) SessionFinished(ctx context.Context, t store.Thread, summary string, parent bool) {
	h.s.Sessions.Finished(ctx, t, summary, parent)
}

func (h hubHost) CaptionScreen(ctx context.Context, r store.Run, evs []*pb.StreamEvent) {
	h.s.captionScreen(ctx, r, evs)
}

// sessionsHost is what agent sessions need from the rest of the broker (it is the hub's host, less what it does not use).
type sessionsHost struct{ hubHost }

func envOf(t store.Thread) string { return sessions.EnvOf(t) }

// chatHost is what the coordinator's side needs from the rest of the broker.
type chatHost struct{ hubHost }

func (h chatHost) Usages(ctx context.Context) ([]*pb.Usage, error) { return h.s.Hub.Usages(ctx) }

func (h chatHost) Connections(ctx context.Context) []*pb.CredentialInfo {
	return h.s.Hub.Credentials.Connections(ctx)
}

func (h chatHost) Machines(ctx context.Context) ([]*pb.Machine, error) {
	return h.s.control.Machines(ctx)
}

func (h chatHost) Projects(ctx context.Context) ([]seam.ProjectName, error) {
	return h.s.control.Projects(ctx)
}

func (h chatHost) MessageProject(ctx context.Context, m seam.ProjectMessage) error {
	return h.s.control.MessageProject(ctx, m)
}

func (h chatHost) HostChanged(ctx context.Context, project string, machines ...string) {
	h.s.Projects.Changed(ctx, project, true)
	h.s.control.MachinesChanged(ctx, machines...)
}

// wake queues one coordinator turn for a project.
func (s *Side) wake(ctx context.Context, project, kind, env string) {
	s.Coordinator.Wake(ctx, project, kind, env)
}

func (s *Side) replyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error) {
	return s.Messages.ReplyRef(ctx, stream, id)
}
