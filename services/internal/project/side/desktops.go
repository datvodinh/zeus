package side

import (
	"context"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/desktops"
)

// desktopsHost is what the desktops package may use from the rest of the broker.
type desktopsHost struct{ s *Side }

func (h desktopsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	if h.s.elsewhere != nil && strings.HasPrefix(stream, "thread:") && h.s.elsewhere.Append(ctx, stream, ev) {
		return ev
	}
	return h.s.Emit(ctx, stream, ev)
}

func (h desktopsHost) Run(ctx context.Context, id string) (store.Run, store.Thread, error) {
	r, err := h.s.q.GetRun(ctx, id)
	if err != nil {
		if h.s.elsewhere != nil {
			return h.s.elsewhere.Run(ctx, id)
		}
		return r, store.Thread{}, err
	}
	t, _ := h.s.q.GetThread(ctx, r.ThreadID)
	return r, t, nil
}

func (h desktopsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h desktopsHost) Facts(m store.Machine) desktops.Facts {
	f := computers.FactsOf(m)
	return desktops.Facts{Desktops: f.Desktops, HostScreen: f.HostScreen, HostOn: f.HostShown(), AgentsOnHost: f.AgentsOnScreen()}
}

func (h desktopsHost) KeepCover(ctx context.Context, f *pb.ScreenFrame) { h.s.Covers.Keep(ctx, f) }

// captionScreen puts the latest computer step on the run's live screen.
func (s *Side) captionScreen(ctx context.Context, r store.Run, evs []*pb.StreamEvent) {
	var last *pb.Step
	for _, ev := range evs {
		if st := ev.GetStep(); st != nil && st.Kind == "computer" {
			last = st
		}
	}
	if last == nil {
		return
	}
	you := s.Desktops.Driving(s.Desktops.PhysKey("run:" + r.ID))
	driving := "agent"
	if you {
		driving = "you"
	}
	s.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: r.ID + ":screen", Body: &pb.StreamEvent_Screen{Screen: &pb.ScreenInfo{
		Run: r.ID, Live: true, Driving: driving, StepLabel: last.Label, StepIndex: last.Index,
	}}})
}
