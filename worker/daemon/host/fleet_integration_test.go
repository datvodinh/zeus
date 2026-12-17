//go:build integration

package host

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/shared/db/dbtest"
)

// fleetPool is a migrated database of its own.
func fleetPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return inSchema(t, dbtest.New(t), "public")
}

// fleetOf is the machines of the mirror the broker with database pool sends (homes.snapshot).
func fleetOf(ctx context.Context, pool *pgxpool.Pool) ([]*structpb.Value, error) {
	rows, err := pool.Query(ctx, `SELECT to_jsonb(m) - 'last_seen' FROM machines m ORDER BY id`)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
	if err != nil {
		return nil, err
	}
	var out []*structpb.Value
	for _, m := range all {
		v, err := structpb.NewValue(m)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// takeFleet mirrors the fleet of the broker with database broker onto the records in pool.
func takeFleet(ctx context.Context, pool, broker *pgxpool.Pool) error {
	machines, err := fleetOf(ctx, broker)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return mirrorFleet(ctx, tx, machines) })
}
