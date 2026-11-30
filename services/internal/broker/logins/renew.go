package logins

import (
	"context"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
)

// The keeper: only the broker's copy of a shared sign-in renews, one renewal at a time, on one computer that has the
// CLI, with the CLI's own code (contract section 17). It renews when less than half the access token's life is
// left, and at least every Config.LoginRenewEvery. Only Codex has a known renewal call; Grok Build and OpenCode
// renew in file mode and send the changed file back (loginFileChanged).

// renewable are the harnesses the keeper renews.
var renewable = []string{"codex"}

// renewWait is how long a renewal may run before another computer is asked.
const renewWait = 5 * time.Minute

// refusedWords mark a renewal the vendor refused (the sign-in is over), as against a network failure.
var refusedWords = []string{
	"invalid_grant", "refresh_token_reused", "refresh_token_expired", "refresh_token_invalidated", "revoked",
	"already been used", "signed out", "unauthorized",
}

func (s *Service) Renew(ctx context.Context) {
	for _, h := range renewable {
		b, err := s.Shared(ctx, h)
		if err != nil || b.State == "expired" || !s.renewDue(b) {
			continue
		}
		s.mu.Lock()
		at, busy := s.renewing[h]
		if busy && time.Since(at) < renewWait {
			s.mu.Unlock()
			continue
		}
		if s.renewing == nil {
			s.renewing = map[string]time.Time{}
		}
		s.renewing[h] = time.Now()
		s.mu.Unlock()
		d := s.signinMachine(ctx, h)
		if d == nil {
			s.renewDone(h)
			continue
		}
		if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRenew{LoginRenew: &pb.LoginRenew{Id: loginID(h), Harness: h, File: b.File}}}); err != nil {
			s.renewDone(h)
			continue
		}
		s.host.Audit(ctx, d.ID, "login.renew", map[string]string{"harness": h})
	}
}

func (s *Service) renewDue(b *Blob) bool {
	now := time.Now().UnixMilli()
	every := s.cfg.RenewEvery
	if every <= 0 {
		every = 24 * time.Hour
	}
	if now-b.RenewedMs >= every.Milliseconds() {
		return true
	}
	return b.ExpiresMs > 0 && b.ExpiresMs-now < (b.ExpiresMs-b.RenewedMs)/2
}

func (s *Service) renewDone(h string) {
	s.mu.Lock()
	delete(s.renewing, h)
	s.mu.Unlock()
}

// renewReport stores the renewed file, or marks the sign-in expired when the vendor refused the renewal and raises
// the harness's one sign-in item. Anything else is retried at the next due check.
func (s *Service) renewReport(ctx context.Context, d *fleet.Machine, h string, l *pb.LoginReport) error {
	s.renewDone(h)
	b, err := s.Shared(ctx, h)
	if err != nil {
		return nil //nolint:nilerr // nothing shared to renew; the next due check tries again
	}
	if l.Ok && l.File != "" {
		li := readLoginFile(h, l.File)
		b.File, b.RenewedMs, b.State, b.Hint = l.File, time.Now().UnixMilli(), "ok", ""
		if !li.Expires.IsZero() {
			b.ExpiresMs = li.Expires.UnixMilli()
		}
		if err := s.putSharedLogin(ctx, h, b); err != nil {
			return err
		}
		s.host.Audit(ctx, d.ID, "login.renewed", map[string]string{"harness": h})
		s.pushLoginUpdated(ctx, h, false)
		s.loginChanged(ctx, h)
		return nil
	}
	why := strings.ToLower(l.Error)
	if !slices.ContainsFunc(refusedWords, func(w string) bool { return strings.Contains(why, w) }) {
		s.logger.Warn("login renewal failed, trying again later", "harness", h, "err", l.Error)
		return nil
	}
	b.State, b.Hint = "expired", "The sign-in ended. Sign in again."
	if err := s.putSharedLogin(ctx, h, b); err != nil {
		return err
	}
	s.host.Audit(ctx, d.ID, "login.expired", map[string]string{"harness": h})
	s.loginChanged(ctx, h)
	s.raiseLoginRequired(ctx, h)
	return nil
}

// raiseLoginRequired is the harness's one sign-in item: in the Inbox, with no computer.
func (s *Service) raiseLoginRequired(ctx context.Context, h string) {
	s.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: loginID(h), Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{Harness: h}}})
}
