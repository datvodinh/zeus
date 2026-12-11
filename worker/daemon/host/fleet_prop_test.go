//go:build integration

package host

import (
	"fmt"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"pgregory.net/rapid"
)

// Bug: records holding a computer's key under an old id failed every mirror on machines_public_key (2026-12-11).
// Fix: mirrorFleet takes the key from that row first. Property: whatever records and fleets, each mirror is taken,
// the fleet's ids hold its rows, and any other row is revoked, named by a run and holds none of the fleet's keys.
func TestAMirrorAlwaysLeavesTheFleet(t *testing.T) {
	ctx := t.Context()
	broker, records := fleetPool(t), fleetPool(t)
	type machine struct{ id, key, status string }
	ids, keys := []string{"m_a", "m_b", "m_c", "m_d"}, []string{"K1", "K2", "K3", "K4"}
	drawFleet := func(rt *rapid.T, label string) []machine {
		n := rapid.IntRange(0, len(ids)).Draw(rt, label+" size")
		mi := rapid.Permutation(ids).Draw(rt, label+" ids")[:n]
		mk := rapid.Permutation(keys).Draw(rt, label+" keys")[:n]
		var out []machine
		for i := range n {
			out = append(out, machine{mi[i], mk[i], rapid.SampledFrom([]string{"approved", "pending", "revoked"}).Draw(rt, label+" status")})
		}
		return out
	}
	exec := func(rt *rapid.T, q string, args ...any) {
		if _, err := records.Exec(ctx, q, args...); err != nil {
			rt.Fatal(err)
		}
	}
	rapid.Check(t, func(rt *rapid.T) {
		exec(rt, `TRUNCATE machines, projects CASCADE`)
		exec(rt, `INSERT INTO projects (id, name) VALUES ('p', 'P')`)
		exec(rt, `INSERT INTO threads (id, project_id, title, goal, state) VALUES ('t', 'p', 'a', 'a', 'done')`)
		for _, m := range drawFleet(rt, "records") {
			exec(rt, `INSERT INTO machines (id, name, role, public_key, status) VALUES ($1, $1, 'worker', $2, $3)`, m.id, []byte(m.key), m.status)
		}
		runs := 0
		for step := range rapid.IntRange(1, 4).Draw(rt, "mirrors") {
			// Runs start on whichever computers the records have before this mirror.
			var have []string
			if err := records.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM machines`).Scan(&have); err != nil {
				rt.Fatal(err)
			}
			for _, id := range have {
				if rapid.Bool().Draw(rt, fmt.Sprintf("run on %s at %d", id, step)) {
					runs++
					exec(rt, `INSERT INTO runs (id, thread_id, state, harness, model, machine_id) VALUES ($1, 't', 'done', 'claude', 'm', $2)`, fmt.Sprintf("r%d", runs), id)
				}
			}
			fleet := drawFleet(rt, fmt.Sprintf("fleet %d", step))
			if _, err := broker.Exec(ctx, `TRUNCATE machines CASCADE`); err != nil {
				rt.Fatal(err)
			}
			for _, m := range fleet {
				if _, err := broker.Exec(ctx, `INSERT INTO machines (id, name, role, public_key, status) VALUES ($1, $1 || convert_from($2, 'UTF8'), 'worker', $2, $3)`, m.id, []byte(m.key), m.status); err != nil {
					rt.Fatal(err)
				}
			}
			if err := takeFleet(ctx, records, broker); err != nil {
				rt.Fatalf("mirror %d was not taken: %v", step, err)
			}
			got := map[string]machine{}
			named := map[string]bool{}
			rows, err := records.Query(ctx, `SELECT m.id, m.name, m.public_key, m.status, EXISTS (SELECT 1 FROM runs r WHERE r.machine_id = m.id) FROM machines m`)
			if err != nil {
				rt.Fatal(err)
			}
			var id, name, status string
			var key []byte
			var run bool
			if _, err := pgx.ForEachRow(rows, []any{&id, &name, &key, &status, &run}, func() error {
				got[id] = machine{id, string(key), status}
				named[id] = run
				if !slices.ContainsFunc(fleet, func(m machine) bool { return m.id == id }) {
					return nil
				}
				if want := id + string(key); name != want {
					return fmt.Errorf("%s is named %q, not the fleet's %q", id, name, want)
				}
				return nil
			}); err != nil {
				rt.Fatal(err)
			}
			for _, m := range fleet {
				if got[m.id] != m {
					rt.Fatalf("after mirror %d the records have %+v, the fleet %+v", step, got[m.id], m)
				}
				delete(got, m.id)
			}
			for _, m := range got {
				if m.status != "revoked" || !named[m.id] {
					rt.Fatalf("after mirror %d %+v is kept, not in the fleet (named by a run: %v)", step, m, named[m.id])
				}
				if slices.ContainsFunc(fleet, func(f machine) bool { return f.key == m.key }) {
					rt.Fatalf("after mirror %d %s still holds the fleet's key %s", step, m.id, m.key)
				}
			}
			var left int
			if err := records.QueryRow(ctx, `SELECT count(*) FROM runs`).Scan(&left); err != nil || left != runs {
				rt.Fatalf("after mirror %d %d runs are left of %d (%v)", step, left, runs, err)
			}
		}
	})
}
