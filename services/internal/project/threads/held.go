package threads

import (
	"context"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
)

// input is one message for a run: yours, the coordinator's, another thread's or the system's.
type input struct {
	text, trust string
	steer       bool
}

// send pushes a message into a live run and counts it against the run's turn.
func (s *Hub) send(ctx context.Context, d *computers.Machine, run string, in input) {
	ts := s.turnOf(run)
	ts.mu.Lock()
	if ts.inTurn {
		ts.queued++
	}
	ts.inTurn = true
	ts.mu.Unlock()
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunInput{RunInput: &pb.RunInput{Run: run, Text: in.text, Trust: in.trust, Steer: in.steer}}})
}

// hold keeps a message for a run that cannot take it now: its computer is away, or the run has not reached it. The
// message goes in when the run is seen alive (accepted, or listed in a heartbeat), moves with the run to another
// computer, or starts the next run when this one ends. Held messages live in memory: after a broker restart the
// message is still in the thread, and the next message brings the agent to it.
func (s *Hub) hold(run string, in input) {
	s.mu.Lock()
	s.held[run] = append(s.held[run], in)
	s.mu.Unlock()
}

func (s *Hub) takeHeld(run string) []input {
	s.mu.Lock()
	defer s.mu.Unlock()
	ins := s.held[run]
	delete(s.held, run)
	return ins
}

// sendHeld gives a run that is alive on d the messages held for it, in order.
func (s *Hub) sendHeld(ctx context.Context, d *computers.Machine, run string) {
	for _, in := range s.takeHeld(run) {
		s.send(ctx, d, run, in)
	}
}

// heldPrompt is the held messages as the end of a new run's prompt.
func heldPrompt(ins []input) string {
	var out strings.Builder
	for _, in := range ins {
		out.WriteString("\n\nNew message: " + in.text)
	}
	return out.String()
}
