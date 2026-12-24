package server

import (
	"context"
	"encoding/json"

	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
)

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
	patch, _ := json.Marshal(map[string]bool{"hostOn": on, "agentsOnHost": ag})
	if _, err := s.q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: id, Patch: patch}); err != nil {
		return err
	}
	s.audit(ctx, who.UserID, "machine.host_screen", map[string]any{"machine": m.Name, "screen": on, "agents": ag})
	s.Desktops.HostSwitched(ctx, id, wasOn && !on, wasAg && !ag)
	return nil
}
