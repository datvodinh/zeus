//go:build integration

package db_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// Records from before every agent had a journal come up to this release: what was open then goes on with a journal,
// and nothing that waited is lost.
func TestWhatHadNoJournalGoesOnWithOne(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dsn := dbtest.New(t)
	if _, err := open(t, dsn).Exec(ctx, "CREATE SCHEMA second"); err != nil {
		t.Fatal(err)
	}
	if v, err := db.UpIn(dsn, "second", 64); err != nil || v != 64 {
		t.Fatalf("UpIn to 64 = %d, %v", v, err)
	}
	p := open(t, dsn+"&search_path=second")
	if _, err := p.Exec(ctx, `
		INSERT INTO projects (id, name) VALUES ('p', 'One'), ('q', 'Two');
		INSERT INTO threads (id, project_id, title, goal, state, harness, in_turn) VALUES
			('busy', 'p', '', '', 'working', 'claude-code', true), ('quiet', 'p', '', '', 'working', 'claude-code', false),
			('of-now', 'p', '', '', 'working', 'claude-code', true), ('waits', 'p', '', '', 'working', 'claude-code', true),
			('script', 'p', '', '', 'working', 'script', true), ('started', 'p', '', '', 'working', 'claude-code', false),
			('opened', 'p', '', '', 'working', 'claude-code', false), ('paused', 'p', '', '', 'paused', 'claude-code', false);
		INSERT INTO events (stream, seq, id, kind, body) VALUES
			('thread:opened', 1, 'e1', 'thread.state', '{"threadState": {"thread": {"state": "done"}}}'),
			('thread:opened', 2, 'e2', 'thread.state', '{"threadState": {"thread": {"state": "working"}}}'),
			('thread:started', 1, 'e3', 'thread.state', '{"threadState": {"thread": {"state": "working"}}}');
		INSERT INTO runs (id, thread_id, state, harness, model, native_session, core, created_at) VALUES
			('r-over', 'busy', 'finished', 'claude-code', '', 's-over', 0, now() - interval '1 hour'),
			('r-busy', 'busy', 'running', 'claude-code', '', 's-busy', 0, now()),
			('r-quiet', 'quiet', 'running', 'claude-code', '', 's-quiet', 0, now()),
			('r-of-now', 'of-now', 'running', 'claude-code', '', 's-of-now', 1, now()),
			('r-before', 'waits', 'failed', 'claude-code', '', '', 0, now() - interval '1 hour'),
			('r-waits', 'waits', 'queued', 'claude-code', '', '', 0, now()),
			('r-script', 'script', 'starting', 'script', '', '', 0, now());
		INSERT INTO held_inputs (run_id, n, text, trust, steer) VALUES
			('r-busy', 1, 'In red', 'human', false), ('r-waits', 1, 'And go on', '', true), ('r-waits', 2, 'Look at this', 'peer', false),
			('r-before', 7, 'Before that', 'coordinator', false), ('r-script', 1, 'What is it for', 'human', false);
		INSERT INTO agent_journals (agent, project_id) VALUES ('waits', 'p');
		INSERT INTO agent_mail (agent, n, id, item) VALUES ('waits', 4, 'm-1', '{"id": "m-1", "from": "human", "text": "First"}');
		INSERT INTO wakes (id, project_id, kind, envelope, state) VALUES
			('w-lost', 'p', 'message', '{}', 'running'), ('w-has', 'q', 'message', '{}', 'running'), ('w-over', 'p', 'message', '{}', 'done');
		INSERT INTO coordinator_agents (project_id, agent, wake) VALUES ('q', 'coordinator-q', 'w-has')`); err != nil {
		t.Fatal(err)
	}
	if v, err := db.UpIn(dsn, "second", 0); err != nil || v != newestRecords(t) {
		t.Fatalf("UpIn to the newest = %d, %v", v, err)
	}
	for _, c := range []struct {
		what, query string
		want        []string
	}{
		{"runs", `SELECT id || ' ' || state || ' ' || native_session || CASE WHEN ended_at IS NULL THEN '' ELSE ' ended' END FROM runs ORDER BY id`, []string{
			"r-before failed ", "r-busy failed s-busy ended", "r-of-now running ", "r-over finished s-over", "r-quiet finished s-quiet ended",
			"r-script failed  ended", "r-waits failed  ended",
		}},
		{"threads in a turn", `SELECT id FROM threads WHERE in_turn ORDER BY id`, []string{"busy", "of-now", "script", "started", "waits"}},
		{"mail", `SELECT agent || ' ' || n || ' ' || (item->>'from') || ' ' || (item->>'text') || CASE WHEN (item->>'now')::boolean THEN ' now' ELSE '' END
			FROM agent_mail WHERE id = item->>'id' ORDER BY agent, n`, []string{
			"busy 1 human In red", "waits 4 human First", "waits 5 coordinator Before that", "waits 6 system And go on now", "waits 7 peer Look at this",
		}},
		{"journals", `SELECT agent || ' ' || project_id FROM agent_journals ORDER BY agent`, []string{"busy p", "waits p"}},
		{"wakes", `SELECT id || ' ' || state FROM wakes ORDER BY id`, []string{"w-has running", "w-lost queued", "w-over done"}},
		{"what is left of it", `SELECT table_name || '.' || column_name FROM information_schema.columns WHERE table_schema = 'second'
			AND (table_name = 'held_inputs' OR column_name IN ('core', 'last_dseq') OR (table_name, column_name) = ('runs', 'prompt'))`, nil},
	} {
		rows, err := p.Query(ctx, c.query)
		if err != nil {
			t.Fatalf("%s: %v", c.what, err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %v\n got %s\nwant %s", c.what, err, fmt.Sprintf("%q", got), fmt.Sprintf("%q", c.want))
		}
	}
}
