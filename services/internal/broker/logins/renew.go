package logins

import (
	"context"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
)

// Renewal: only the keeper's copy of a shared sign-in renews, one renewal at a time, on the computer that keeps it,
// with the CLI's own code (contract section 17). The broker only says when: less than half the access token's life
// is left, and at least every Config.LoginRenewEvery. Only Codex has a known renewal call; Grok Build and OpenCode
// renew in file mode and the run's computer sends the changed file back to the keeper, sealed (loginFileChanged).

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
		row, err := s.Shared(ctx, h)
		if err != nil || row.State == "expired" || !s.renewDue(row) {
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
		d := s.online.Get(row.MachineID)
		if d == nil {
			// The keeper is off: it renews when it is back.
			s.renewDone(h)
			continue
		}
		if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRenew{LoginRenew: &pb.LoginRenew{Id: loginID(h), Harness: h}}}); err != nil {
			s.renewDone(h)
			continue
		}
		s.host.Audit(ctx, d.ID, "login.renew", map[string]string{"harness": h})
	}
}

func (s *Service) renewDue(row store.SharedLogin) bool {
	now := time.Now().UnixMilli()
	every := s.cfg.RenewEvery
	if every <= 0 {
		every = 24 * time.Hour
	}
	renewed, expires := pgval.Ms(row.RenewedAt), pgval.Ms(row.ExpiresAt)
	if now-renewed >= every.Milliseconds() {
		return true
	}
	return expires > 0 && expires-now < (expires-renewed)/2
}

func (s *Service) renewDone(h string) {
	s.mu.Lock()
	delete(s.renewing, h)
	s.mu.Unlock()
}

// renewReport notes the keeper renewed its copy (or took a renewed file a run sent back), or marks the sign-in expired
// when the vendor refused the renewal and raises the harness's one sign-in item. Anything else is retried at the
// next due check. Only the keeper's word counts.
func (s *Service) renewReport(ctx context.Context, d *fleet.Machine, h string, l *pb.LoginReport) error {
	s.renewDone(h)
	row, err := s.Shared(ctx, h)
	if err != nil || row.MachineID != d.ID {
		return nil //nolint:nilerr // nothing this computer keeps; the next due check tries again
	}
	if l.Ok {
		if err := s.keptBy(ctx, d, h, l); err != nil {
			return err
		}
		_ = s.q.SetSharedLoginPending(ctx, store.SetSharedLoginPendingParams{Harness: h})
		s.host.Audit(ctx, d.ID, "login.renewed", map[string]string{"harness": h})
		s.loginChanged(ctx, h)
		return nil
	}
	why := strings.ToLower(l.Error)
	if !slices.ContainsFunc(refusedWords, func(w string) bool { return strings.Contains(why, w) }) {
		s.logger.Warn("login renewal failed, trying again later", "harness", h, "err", l.Error)
		return nil
	}
	if err := s.q.SetSharedLoginState(ctx, store.SetSharedLoginStateParams{Harness: h, State: "expired", Hint: "The sign-in ended. Sign in again."}); err != nil {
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
