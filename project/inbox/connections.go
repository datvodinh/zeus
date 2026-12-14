package inbox

import "context"

// Disallow revokes a thread's approval of a connection (connectors D26): the thread asks again the next time it needs
// it. A schedule's connections are its own (D17) and stay.
func (s *Service) Disallow(ctx context.Context, thread, name string) error {
	_, err := s.pool.Exec(ctx, `UPDATE approvals SET status = 'revoked', decided_at = now()
		WHERE thread_id = $1 AND pattern = $2 AND status = 'allowed'`, thread, "secret|"+name)
	return err
}
