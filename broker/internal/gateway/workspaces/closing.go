package workspaces

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/broker/internal/server"
)

// hold takes the lock removal waits on for a workspace this broker opens; false while a removal holds it. Called
// with h.mu held. A lost connection loses every lock: a new one takes them again for what is open.
func (h *Host) hold(ctx context.Context, id string) (bool, error) {
	if h.locks == nil || h.locks.IsClosed() {
		c, err := pgx.Connect(context.WithoutCancel(ctx), h.cfg.DatabaseURL)
		if err != nil {
			return false, err
		}
		h.locks = c
		for open := range h.servers {
			_, _ = c.Exec(ctx, tryLockSQL, open)
		}
	}
	var ok bool
	if err := h.locks.QueryRow(ctx, tryLockSQL, id).Scan(&ok); err != nil {
		h.dropLocks()
		return false, err
	}
	return ok, nil
}

// unhold lets go of a workspace's lock. Called with h.mu held.
func (h *Host) unhold(ctx context.Context, id string) {
	if h.locks != nil {
		_, _ = h.locks.Exec(ctx, unlockSQL, id)
	}
}

// dropLocks closes the lock connection, which lets go of every lock it holds. Called with h.mu held, or at the end.
func (h *Host) dropLocks() {
	if h.locks != nil {
		_ = h.locks.Close(context.Background())
		h.locks = nil
	}
}

// removing are the ids among open that are being removed or are gone: a workspace beside the first with nobody to
// sign in and no setup link (Remove's first step), or no row.
func (h *Host) removing(ctx context.Context, open []string) ([]string, error) {
	rows, err := h.pool.Query(ctx, `SELECT o.id FROM unnest($1::text[]) AS o(id)
		WHERE o.id <> $2 AND NOT EXISTS (SELECT 1 FROM workspaces w WHERE w.id = o.id
			AND (w.setup_hash IS NOT NULL OR EXISTS (SELECT 1 FROM users u WHERE u.workspace_id = w.id)))`, open, h.home)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// closeRemoved closes every open workspace that is being removed, and then lets go of its lock.
func (h *Host) closeRemoved(ctx context.Context) {
	h.mu.Lock()
	open := make([]string, 0, len(h.servers))
	for id := range h.servers {
		open = append(open, id)
	}
	h.mu.Unlock()
	gone, err := h.removing(ctx, open)
	if err != nil {
		h.logger.Warn("workspaces being removed not read", "err", err)
		return
	}
	for _, id := range gone {
		h.mu.Lock()
		s, stop := h.servers[id], h.stops[id]
		delete(h.servers, id)
		delete(h.stops, id)
		h.uses.forget(id)
		h.unpin(id)
		h.mu.Unlock()
		if s == nil {
			continue
		}
		if stop != nil {
			stop()
		}
		s.Shut("the workspace was removed")
		h.mu.Lock()
		h.unhold(ctx, id)
		h.mu.Unlock()
		h.logger.Info("workspace removed: closed it and its computers' connections", "workspace", id)
	}
}

// sweepRemoved closes the workspaces being removed and those nobody used for a while, until ctx ends.
func (h *Host) sweepRemoved(ctx context.Context) {
	t := time.NewTicker(h.sweepEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.closeRemoved(ctx)
			h.closeIdle(ctx)
		}
	}
}

// start runs a workspace's own work, in a context its removal ends. Called with h.mu held, once the broker serves.
func (h *Host) start(id string, s *server.Server) {
	ctx, stop := context.WithCancel(h.running)
	h.stops[id] = stop
	s.Run(ctx)
}

// serve starts the work of every open workspace and of those opened later, and the sweep for removed ones.
func (h *Host) serve(ctx context.Context) {
	h.mu.Lock()
	h.running = ctx
	for id, s := range h.servers {
		h.start(id, s)
	}
	h.mu.Unlock()
	go h.sweepRemoved(ctx)
}
