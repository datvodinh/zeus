package broker

import (
	"context"
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/desktops"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/wire"
)

// desktopsHost is what the desktops package may use from the rest of the broker.
type desktopsHost struct{ s *Server }

func (h desktopsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h desktopsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h desktopsHost) Facts(m store.Machine) desktops.Facts {
	f := factsOf(m)
	return desktops.Facts{Desktops: f.Desktops, HostScreen: f.HostScreen, HostOn: f.HostShown(), AgentsOnHost: f.AgentsOnScreen()}
}

func (h desktopsHost) KeepCover(ctx context.Context, f *pb.ScreenFrame) { h.s.covers.Keep(ctx, f) }

// An app session is a desktops.Viewer.
func (a *appSess) ViewerID() string                             { return a.id }
func (a *appSess) Who() auth.Identity                           { return a.who }
func (a *appSess) Push(ctx context.Context, ev *pb.Event) error { return a.conn.Push(ctx, ev) }

// setHostScreen flips a computer's two real-screen switches. Turning either on takes your passkey. Turning the
// screen off also turns agents off, hands it back and closes it; turning agents off takes it from the one using it.
func (s *Server) setHostScreen(ctx context.Context, who auth.Identity, id string, screen, agents *bool) error {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	f := factsOf(m)
	if !f.HostScreen && ((screen != nil && *screen) || (agents != nil && *agents)) {
		return wire.Errf("unavailable", "%s cannot show its real screen: its daemon runs without -host-screen", m.Name)
	}
	on, ag := f.HostShown(), f.AgentsOnScreen()
	wasOn, wasAg := on, ag
	if screen != nil {
		on = *screen
		if !on {
			ag = false
		}
	}
	if agents != nil {
		if *agents && !on {
			return wire.Errf("conflict", "turn on the real screen for %s first", m.Name)
		}
		ag = *agents
	}
	if ((on && !wasOn) || (ag && !wasAg)) && !s.auth.SteppedUp(ctx, who) {
		return &wire.Error{Code: "forbidden", Message: "confirm with your passkey to let anyone see or drive the real screen of " + m.Name, Reason: "passkey"}
	}
	f.HostOn, f.AgentsOnHost = on, ag
	b, _ := json.Marshal(f)
	if _, err := s.pool.Exec(ctx, `UPDATE machines SET facts = $2 WHERE id = $1`, id, b); err != nil {
		return err
	}
	s.audit(ctx, who.UserID, "machine.host_screen", map[string]any{"machine": m.Name, "screen": on, "agents": ag})
	s.desktops.HostSwitched(ctx, id, wasOn && !on, wasAg && !ag)
	return nil
}

// captionScreen puts the latest computer step on the run's live screen.
func (s *Server) captionScreen(ctx context.Context, r store.Run, evs []*pb.StreamEvent) {
	var last *pb.Step
	for _, ev := range evs {
		if st := ev.GetStep(); st != nil && st.Kind == "computer" {
			last = st
		}
	}
	if last == nil {
		return
	}
	you := s.desktops.Driving(s.desktops.PhysKey("run:" + r.ID))
	driving := "agent"
	if you {
		driving = "you"
	}
	s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: r.ID + ":screen", Body: &pb.StreamEvent_Screen{Screen: &pb.ScreenInfo{
		Run: r.ID, Live: true, Driving: driving, StepLabel: last.Label, StepIndex: last.Index}}})
}
