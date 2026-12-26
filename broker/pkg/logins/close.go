package logins

import (
	"context"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	coordinator = "coordinator"
	// over is the expiry of a card with nothing left to do.
	over = 1
	// restsFor is how long the coordinator's closed card stays away: no app has a Sign In that would bring it back.
	restsFor = 24 * time.Hour
)

func cardID(machine, harness string) string { return "login:" + harness + ":" + machine }

// Close takes a sign-in's card out of the Inbox. Its last event says so, which keeps a fresh code for the same sign-in
// out too, after a restart as well, until Sign In is pressed or a run that started later needs it.
func (s *Service) Close(ctx context.Context, by string, r *pb.SignInClose) error {
	last := s.host.Card(ctx, cardID(r.Machine, r.Harness)).GetLoginRequired()
	if last == nil {
		return wire.Errf("not_found", "no such sign-in")
	}
	if last.ExpiresMs == over {
		return nil
	}
	s.show(ctx, &pb.LoginRequired{Harness: last.Harness, Machine: last.Machine, MachineName: last.MachineName, ExpiresMs: over, Closed: true})
	s.host.Audit(ctx, by, "login.closed", map[string]string{"harness": r.Harness, "machine": r.Machine})
	return nil
}

// closed is the event that closed a card, nil while the card is not closed.
func (s *Service) closed(ctx context.Context, id string) *pb.StreamEvent {
	if ev := s.host.Card(ctx, id); ev.GetLoginRequired().GetClosed() {
		return ev
	}
	return nil
}

// ends takes a card away once its sign-in is over. One you closed stays closed when the sign-in came to nothing.
func (s *Service) ends(ctx context.Context, l *pb.LoginRequired, ok bool) {
	if ok || s.closed(ctx, cardID(l.Machine, l.Harness)) == nil {
		s.show(ctx, l)
	}
}

func (s *Service) rests(ctx context.Context, harness string) bool {
	ev := s.closed(ctx, cardID(coordinator, harness))
	return ev != nil && time.Since(time.UnixMilli(ev.TsMs)) < restsFor
}
