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

// The case that broke in production: the records held this computer's key under the id an earlier broker gave it,
// and every mirror of the fleet, which has the key under another id, failed on machines_public_key.
func TestAMirrorTakesAKeyAnOldRowHolds(t *testing.T) {
	ctx := t.Context()
	broker, records := fleetPool(t), fleetPool(t)
	for _, q := range []string{
		`INSERT INTO machines (id, name, role, public_key, status) VALUES ('m_old', 'MacBook-Pro.local', 'worker', 'K', 'approved')`,
		`INSERT INTO projects (id, name, coordinator_machine) VALUES ('p1', 'One', 'm_old')`,
		`INSERT INTO threads (id, project_id, title, goal, state) VALUES ('t1', 'p1', 'a', 'a', 'done')`,
		`INSERT INTO runs (id, thread_id, state, harness, model, machine_id) VALUES ('r1', 't1', 'done', 'claude', 'm', 'm_old')`,
		`INSERT INTO machines (id, name, role, public_key, status) VALUES ('m_gone', 'gone', 'worker', 'G', 'approved')`,
	} {
		if _, err := records.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := broker.Exec(ctx, `INSERT INTO machines (id, name, role, public_key, status) VALUES ('m_new', 'MacBook-Pro.local', 'worker', 'K', 'approved')`); err != nil {
		t.Fatal(err)
	}
	if err := takeFleet(ctx, records, broker); err != nil {
		t.Fatalf("the mirror was not taken: %v", err)
	}
	var key []byte
	if err := records.QueryRow(ctx, `SELECT public_key FROM machines WHERE id = 'm_new'`).Scan(&key); err != nil || string(key) != "K" {
		t.Fatalf("the fleet's row has key %q (%v), want K", key, err)
	}
	var status string
	if err := records.QueryRow(ctx, `SELECT status FROM machines WHERE id = 'm_old'`).Scan(&status); err != nil || status != "revoked" {
		t.Fatalf("the old row the run names is %q (%v), want it kept as revoked", status, err)
	}
	var gone int
	if err := records.QueryRow(ctx, `SELECT count(*) FROM machines WHERE id = 'm_gone'`).Scan(&gone); err != nil || gone != 0 {
		t.Fatalf("a row nothing names and the fleet does not have is kept (%d, %v)", gone, err)
	}
}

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
