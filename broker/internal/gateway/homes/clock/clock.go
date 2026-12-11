// Package clock is what the broker knows of time across its own restarts: when this broker started, when the one
// before it last ticked (broker_clock), and when it last heard each computer (machines.last_seen).
package clock

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Every is how often the broker writes that it is alive.
const Every = 10 * time.Second

// Clock is one broker's start and the last tick of the broker before it.
type Clock struct {
	pool *pgxpool.Pool
	// Started is when this broker started; Before is the last tick of the one before it, zero when none ticked.
	Started, Before time.Time
	ticked          time.Time
}

// Start reads the last tick of the broker before this one and writes this one's first.
func Start(ctx context.Context, pool *pgxpool.Pool) (*Clock, error) {
	c := &Clock{pool: pool, Started: time.Now()}
	err := pool.QueryRow(ctx, `SELECT alive_at FROM broker_clock`).Scan(&c.Before)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err := c.tick(ctx, c.Started); err != nil {
		return nil, err
	}
	return c, nil
}

// Tick writes that the broker is alive, at most once every Every.
func (c *Clock) Tick(ctx context.Context) {
	if now := time.Now(); now.Sub(c.ticked) >= Every {
		_ = c.tick(ctx, now)
	}
}

func (c *Clock) tick(ctx context.Context, now time.Time) error {
	_, err := c.pool.Exec(ctx, `INSERT INTO broker_clock (alive_at) VALUES ($1)
		ON CONFLICT (one) DO UPDATE SET alive_at = EXCLUDED.alive_at`, now)
	if err == nil {
		c.ticked = now
	}
	return err
}

// LastSeen is when the broker last heard each computer it ever heard.
func (c *Clock) LastSeen(ctx context.Context) (map[string]time.Time, error) {
	rows, err := c.pool.Query(ctx, `SELECT id, last_seen FROM machines WHERE last_seen IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var id string
		var at time.Time
		if err := rows.Scan(&id, &at); err != nil {
			return nil, err
		}
		out[id] = at
	}
	return out, rows.Err()
}
