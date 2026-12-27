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

// Bug (2026-12-27): the agent that you put first was passed over as long as the one before it would have been, because which
// one a coordinator has was only a place in your order.
func TestTheAgentYouPutFirstIsTheFirstToBeAsked(t *testing.T) {
	t.Parallel()
	ctx, pool := t.Context(), fleetPool(t)
	if _, err := pool.Exec(ctx, `INSERT INTO projects (id, name) VALUES ('p1', 'p1'); INSERT INTO coordinator_state (project_id) VALUES ('p1')`); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, settings string
		passedOver     bool // still, once the settings are these
	}{
		{"the first ones", `{"coordinatorHosts": [{"harness": "codex"}, {"harness": "claude-code"}]}`, false},
		{"the same", `{"coordinatorHosts": [{"harness": "codex"}, {"harness": "claude-code"}]}`, true},
		{"only other hours", `{"coordinatorHosts": [{"harness": "codex"}, {"harness": "claude-code"}], "quietHours": "22:00-07:00"}`, true},
		{"another one first", `{"coordinatorHosts": [{"harness": "claude-code"}, {"harness": "codex"}]}`, false},
		{"another model", `{"coordinatorHosts": [{"harness": "claude-code", "model": "opus"}, {"harness": "codex"}]}`, false},
		{"none", ``, false},
	} {
		if _, err := pool.Exec(ctx, `UPDATE coordinator_state SET host_index = 1, switched_until = now() + interval '1 hour'`); err != nil {
			t.Fatal(err)
		}
		settings := map[string]*structpb.Value{"agents": structpb.NewStringValue(`{}`)}
		if c.settings != "" {
			settings["workspace"] = structpb.NewStringValue(c.settings)
		}
		var others bool
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) (err error) {
			others, err = mirrorSettings(ctx, tx, settings)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if others != (c.name != "the same" && c.settings != "") {
			t.Errorf("%s: your settings are others: %v", c.name, others)
		}
		var passedOver bool
		var stored int
		if err := pool.QueryRow(ctx, `SELECT host_index = 1 AND switched_until IS NOT NULL, (SELECT count(*) FROM settings) FROM coordinator_state`).Scan(&passedOver, &stored); err != nil {
			t.Fatal(err)
		}
		if passedOver != c.passedOver || stored != len(settings) {
			t.Errorf("%s: the first is passed over: %v, and %d settings are stored of %d", c.name, passedOver, stored, len(settings))
		}
	}
}
