//go:build integration

package db_test

import (
	"context"
	"testing"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// Fewer settings (contract v1.107): control/00007 loses nothing a person chose. The model of new threads goes to its
// agent unless that has one, with the number at once it had, and a machine's labels end its description.
func TestWhatWasChosenInARemovedSettingIsKept(t *testing.T) {
	const cap500 = `rpad('x', 499, 'x')`
	for name, c := range map[string]struct {
		workspace, agents, want string
		alone                   bool
	}{
		"no agent yet": {
			`{"defaultWorkerModel":"sonnet","maxParallelPerSubscription":4,"coordinatorHosts":[{"harness":"codex"}]}`, `null`,
			`claude-code sonnet 4`, true,
		},
		"an agent with no model": {
			`{"defaultWorkerModel":"gpt-9"}`, `[{"id":"ag_1","harness":"codex","maxParallel":2,"autoTests":true},{"id":"ag_2","harness":"claude-code"}]`,
			`codex gpt-9 2, claude-code - -`, false,
		},
		"an agent with its own": {
			`{"defaultWorkerModel":"sonnet","coordinatorHosts":[{"harness":"codex"},{"harness":"claude-code"}]}`, `[{"id":"ag_2","harness":"claude-code","model":"opus","maxParallel":1}]`,
			`claude-code opus 1`, false,
		},
		"nothing chosen": {`{"timeZone":"UTC"}`, `[]`, ``, false},
	} {
		dsn := dbtest.Empty(t)
		if err := db.UpBrokerTo(dsn, 6); err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		p := open(t, dsn)
		for _, sql := range []string{
			`INSERT INTO settings (key, value) VALUES ('workspace', '` + c.workspace + `'), ('agents', '` + c.agents + `')`,
			`INSERT INTO machines (id, name, role, public_key, facts) VALUES
			  ('m1', 'one', 'computer', '\x01', '{"description":"Renders video","labels":["gpu=yes","room=studio"],"sandbox":true}'),
			  ('m2', 'two', 'computer', '\x02', '{"labels":["gpu=yes"]}'),
			  ('m3', 'three', 'computer', '\x03', '{"labels":[]}'),
			  ('m4', 'four', 'computer', '\x04', jsonb_build_object('description', ` + cap500 + `, 'labels', '["gpu=yes"]'::jsonb))`,
		} {
			if _, err := p.Exec(ctx, sql); err != nil {
				t.Fatal(err)
			}
		}
		if err := db.UpBrokerTo(dsn, 7); err != nil {
			t.Fatal(err)
		}
		var agents, described string
		var left, alone bool
		if err := p.QueryRow(ctx, `SELECT
			(SELECT COALESCE(string_agg(concat_ws(' ', a->>'harness', COALESCE(a->>'model', '-'), COALESCE(a->>'maxParallel', '-')), ', ' ORDER BY n), '')
			 FROM settings, jsonb_array_elements(value) WITH ORDINALITY e(a, n) WHERE key = 'agents'),
			(SELECT string_agg(COALESCE(facts->>'description', '-'), ' | ' ORDER BY id) FROM machines WHERE id <> 'm4'),
			(SELECT bool_or(facts ? 'labels' OR length(facts->>'description') > 500) FROM machines)
			 OR (SELECT bool_or(value ? 'defaultWorkerModel' OR value::text LIKE '%autoTests%') FROM settings),
			(SELECT value->>'coordinatorAlone' = 'true' FROM settings WHERE key = 'workspace') IS TRUE`).Scan(&agents, &described, &left, &alone); err != nil {
			t.Fatal(err)
		}
		if agents != c.want {
			t.Errorf("%s: agents %q, want %q", name, agents, c.want)
		}
		if want := "Renders video; gpu=yes, room=studio | gpu=yes | -"; described != want {
			t.Errorf("%s: described %q, want %q", name, described, want)
		}
		if alone != c.alone {
			t.Errorf("%s: nobody steps in: %v, want %v", name, alone, c.alone)
		}
		if left {
			t.Errorf("%s: a removed setting is still there, or a description is too long", name)
		}
	}
}
