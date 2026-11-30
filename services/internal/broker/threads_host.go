package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/sessions"
)

// threadsHost is what the threads package needs from the broker.
type threadsHost struct{ s *Server }

func (h threadsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h threadsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h threadsHost) MachineName(ctx context.Context, id string) string {
	return h.s.hub.MachineName(ctx, id)
}

func (h threadsHost) EmitThreadState(ctx context.Context, t store.Thread) { h.s.hub.EmitState(ctx, t) }

// forgeHost is what the forge package needs from the broker.
type forgeHost struct{ threadsHost }

func (h forgeHost) OwnRun(ctx context.Context, d *fleet.Machine, run string) (store.Run, error) {
	return h.s.ownRun(ctx, d, run)
}

func (h forgeHost) Repo(t store.Thread) string { return needsFromJSON(t.Needs).GetRepo() }

func (h forgeHost) SteppedUp(ctx context.Context, who auth.Identity) bool {
	return h.s.auth.SteppedUp(ctx, who)
}

func (h forgeHost) Ask(ctx context.Context, d *fleet.Machine, a *pb.ApprovalAsk) (*pb.ApprovalDecision, error) {
	return h.s.inbox.Ask(ctx, d, a)
}

// hubHost is what the threads hub needs from the broker: the chat and coordinator side, agent sessions and the apps.
type hubHost struct{ threadsHost }

func (h hubHost) Settings(ctx context.Context) *pb.Settings { return h.s.settings(ctx) }

func (h hubHost) Wake(ctx context.Context, project, kind, env string) {
	h.s.wake(ctx, project, kind, env)
}

func (h hubHost) Envelope(kind, id, from, trust, name, text string) string {
	return envelope(kind, id, from, trust, name, text)
}

func (h hubHost) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	return h.s.machines.View(ctx, m)
}

func (h hubHost) OwnRun(ctx context.Context, d *fleet.Machine, run string) (store.Run, error) {
	return h.s.ownRun(ctx, d, run)
}

func (h hubHost) ReplyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error) {
	return h.s.replyRef(ctx, stream, id)
}

func (h hubHost) RunAgentTool(ctx context.Context, r store.Run, t store.Thread, tool, argsJSON string) (string, error) {
	return h.s.coordinator.AgentTool(ctx, r, t, tool, argsJSON)
}

func (h hubHost) SessionFinished(ctx context.Context, t store.Thread, summary string, parent bool) {
	h.s.sessions.Finished(ctx, t, summary, parent)
}

func (h hubHost) CaptionScreen(ctx context.Context, r store.Run, evs []*pb.StreamEvent) {
	h.s.captionScreen(ctx, r, evs)
}

// sessionsHost is what agent sessions need from the rest of the broker (it is the hub's host, less what it does not use).
type sessionsHost struct{ hubHost }

func envOf(t store.Thread) string { return sessions.EnvOf(t) }

// threadSpawn is New Thread: the new thread's detail.
func (s *Server) threadSpawn(ctx context.Context, who string, ts *pb.ThreadSpawn) (*pb.ThreadDetail, error) {
	id, err := s.sessions.Spawn(ctx, who, ts)
	if err != nil {
		return nil, err
	}
	return s.hub.Detail(ctx, id)
}

// chatHost is what the coordinator's side needs from the rest of the broker.
type chatHost struct{ hubHost }

func (h chatHost) Usages(ctx context.Context) ([]*pb.Usage, error) { return h.s.hub.Usages(ctx) }

func (h chatHost) Machines(ctx context.Context) ([]*pb.Machine, error) { return h.s.machines.List(ctx) }

func (h chatHost) HostChanged(ctx context.Context, project string, machines ...string) {
	h.s.projects.Changed(ctx, project, true)
	for _, m := range machines {
		if m != "" {
			h.s.machines.Changed(ctx, m)
		}
	}
}

// wake queues one coordinator turn for a project.
func (s *Server) wake(ctx context.Context, project, kind, env string) {
	s.coordinator.Wake(ctx, project, kind, env)
}

func (s *Server) replyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error) {
	return s.messages.ReplyRef(ctx, stream, id)
}
