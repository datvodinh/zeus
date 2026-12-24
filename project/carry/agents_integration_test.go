//go:build integration

package carry

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db/dbtest"
)

// stays are the tables that are no project's: the control side's, and what a database knows about itself.
var stays = []string{
	"audit", "broker_clock", "connection_uses", "credential_values", "credentials", "deleted_projects", "devices", "email_codes",
	"goose_control_version", "goose_db_version", "goose_records_version", "leases", "machine_approvals", "machine_runs", "machines",
	"passkeys", "project_asides", "project_backups", "project_drops", "project_homes", "recovery_codes", "settings", "setup_codes",
	"shared_kept", "shared_marks", "usage_meters", "users", "web_sessions", "workspaces",
}

func TestEveryTableGoesWithItsProjectOrIsNoProjects(t *testing.T) {
	pool := dbtest.Pool(t)
	rows, err := pool.Query(context.Background(), `SELECT tablename::text FROM pg_tables WHERE schemaname = 'public'`)
	if err != nil {
		t.Fatal(err)
	}
	all, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range all {
		if slices.Contains(Names(), table) == slices.Contains(stays, table) {
			t.Errorf("%s: a new table goes in the list of those that hold a project, or in this test's list of the others", table)
		}
	}
}

func TestAnAgentsJournalGoesWithItsProject(t *testing.T) {
	from, to := dbtest.Pool(t), dbtest.Pool(t)
	seed(t, from)
	exec(t, to, `INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved')`)
	for thread, project := range map[string]string{"t1": "p1", "t2": "p2"} {
		exec(t, from, `INSERT INTO agent_journals (agent, project_id, run, n, ended, waits, idle) VALUES ($1, $2, 'r1', 2, 1, '{c1}', false)`, thread, project)
		exec(t, from, `INSERT INTO agent_lines (agent, n, run, line) VALUES ($1, 1, 'r1', '\x0001ff'), ($1, 2, 'r1', '\x')`, thread)
		exec(t, from, `INSERT INTO agent_mail (agent, n, id, item) VALUES ($1, -1, 'i1', '{"id": "i1", "text": "Go"}')`, thread)
		exec(t, from, `INSERT INTO agent_calls (agent, id, line, answer, got) VALUES ($1, 'c1', 1, '{"resultJson": "{}"}', true)`, thread)
	}
	err := inTx(t, to, func(tx pgx.Tx) error {
		for _, b := range export(t, from) {
			if err := Import(context.Background(), tx, b.table, b.rows); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`SELECT count(*) FROM agent_journals WHERE agent = 't1' AND run = 'r1' AND n = 2 AND ended = 1 AND waits = '{c1}' AND NOT idle`,
		`SELECT count(*) FROM agent_lines WHERE agent = 't1' AND n = 1 AND line = '\x0001ff'`,
		`SELECT count(*) FROM agent_mail WHERE agent = 't1' AND n = -1 AND item->>'text' = 'Go'`,
		`SELECT count(*) FROM agent_calls WHERE agent = 't1' AND answer->>'resultJson' = '{}' AND got`,
	} {
		if n := count(t, to, q); n != 1 {
			t.Errorf("%d rows on the other side: %s", n, q)
		}
	}
	if n := count(t, to, `SELECT (SELECT count(*) FROM agent_journals) + (SELECT count(*) FROM agent_lines)`); n != 3 {
		t.Errorf("%d journals and lines on the other side, want the project's own 3", n)
	}
	if err := inTx(t, from, func(tx pgx.Tx) error { return Delete(context.Background(), tx, "p1") }); err != nil {
		t.Fatal(err)
	}
	if n := count(t, from, `SELECT count(*) FROM agent_lines`); n != 2 {
		t.Errorf("%d lines are left, want those of the other project", n)
	}
}
