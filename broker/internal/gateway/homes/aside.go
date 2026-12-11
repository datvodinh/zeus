package homes

import (
	"context"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// SetAside writes down that a computer must put its rows of a project aside when it is next here: the project's
// standby runs it now. ClearAside takes that back.
func (s *Service) SetAside(ctx context.Context, project, machine string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO project_asides (project_id, machine_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, project, machine)
	return err
}

func (s *Service) ClearAside(ctx context.Context, project, machine string) {
	_, _ = s.pool.Exec(ctx, `DELETE FROM project_asides WHERE project_id = $1 AND machine_id = $2`, project, machine)
}

// Asides has a computer that said hello put aside each project written down for it, and forgets the ones it did.
// It is asked before its first mirror, so nothing was routed to it yet, and again whenever one is written down
// while it is here.
func (s *Service) Asides(ctx context.Context, machine string) error {
	rows, err := s.pool.Query(ctx, `SELECT project_id FROM project_asides WHERE machine_id = $1`, machine)
	if err != nil {
		return err
	}
	projects, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(projects) == 0 {
		return err
	}
	s.mu.Lock()
	h := s.homes[machine]
	s.mu.Unlock()
	if h == nil || !h.greeted {
		return nil
	}
	for _, p := range projects {
		if _, err := h.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindCopyAside, Body: []byte(p)}); err != nil {
			return err
		}
		s.ClearAside(ctx, p, machine)
		s.logger.Info("a project its standby took over was set aside", "project", p, "machine", machine)
	}
	return nil
}

// ForgetRemoved lets go of what was written down for the computers you removed to do when they are next here: the
// asides and the deleted projects' records and folders. None of them ever says hello again.
func (s *Service) ForgetRemoved(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM project_asides WHERE machine_id IN (SELECT id FROM machines WHERE status = 'revoked')`); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM project_drops WHERE machine_id IN (SELECT id FROM machines WHERE status = 'revoked')`)
	return err
}
