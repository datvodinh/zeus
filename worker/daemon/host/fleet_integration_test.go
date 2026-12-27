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

// A computer that has updated itself may have been connected all along as the project's computer saw it: only its row
// tells that the threads that waited for it can start.
func TestAMirrorTellsThatAComputerIsNoLongerHeldBack(t *testing.T) {
	t.Parallel()
	ctx, broker, pool := t.Context(), fleetPool(t), fleetPool(t)
	says := func(updateTo string) bool {
		t.Helper()
		if _, err := broker.Exec(ctx, `INSERT INTO machines (id, name, role, os, arch, public_key, status, facts)
			VALUES ('m_1', 'box', 'code', 'linux', 'arm64', '\x01', 'approved', jsonb_build_object('updateTo', $1::text))
			ON CONFLICT (id) DO UPDATE SET facts = EXCLUDED.facts`, updateTo); err != nil {
			t.Fatal(err)
		}
		machines, err := fleetOf(ctx, broker)
		if err != nil {
			t.Fatal(err)
		}
		var freed bool
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) (err error) {
			freed, err = freeing(ctx, tx, func() error { return mirrorFleet(ctx, tx, machines) })
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return freed
	}
	for i, c := range []struct {
		updateTo string
		freed    bool
	}{{"", false}, {"1.2.0", false}, {"1.3.0", false}, {"", true}, {"", false}} {
		if got := says(c.updateTo); got != c.freed {
			t.Errorf("mirror %d, held back for %q: freed is %v", i, c.updateTo, got)
		}
	}
}
