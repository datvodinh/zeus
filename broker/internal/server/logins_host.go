package server

import (
	"context"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// loginsHost is what the logins package may use from the rest of the broker.
type loginsHost struct{ s *Server }

func (h loginsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h loginsHost) Card(ctx context.Context, id string) *pb.StreamEvent {
	ev, err := h.s.log.Item(ctx, eventlog.InboxStream, id)
	if err != nil {
		h.s.logger.Warn("read a card", "id", id, "err", err)
	}
	return ev
}

func (h loginsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h loginsHost) MachineName(ctx context.Context, id string) string {
	return h.s.Hub.MachineName(ctx, id)
}

func (h loginsHost) OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error) {
	return h.s.ownRunAnywhere(ctx, d, run)
}

func (h loginsHost) Thread(ctx context.Context, id string) (store.Thread, error) {
	return h.s.threadAnywhere(ctx, id)
}

func (h loginsHost) SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread {
	return h.s.setThreadState(ctx, id, state, reason, fix)
}

func (h loginsHost) SetThreadSignIn(ctx context.Context, id, signIn string) {
	h.s.setThreadSignIn(ctx, id, signIn)
}

func (h loginsHost) ReplacePaused(ctx context.Context) { h.s.replacePaused(ctx) }

func (h loginsHost) Online(id string) *computers.Machine { return h.s.online.Get(id) }
