//go:build integration

package db_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// A scheduled run that an earlier version lost sight of is over, and one that is still on its way goes on.
func TestScheduledRunsThatNobodyEndedAreOver(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dsn := dbtest.New(t)
	if _, err := open(t, dsn).Exec(ctx, "CREATE SCHEMA second"); err != nil {
		t.Fatal(err)
	}
	if v, err := db.UpIn(dsn, "second", 66); err != nil || v != 66 {
		t.Fatalf("UpIn to 66 = %d, %v", v, err)
	}
	p := open(t, dsn+"&search_path=second")
	if _, err := p.Exec(ctx, `
		INSERT INTO projects (id, name) VALUES ('p', 'One');
		INSERT INTO schedules (id, project_id, body, state) VALUES ('s', 'p', '{}', 'active');
		INSERT INTO threads (id, project_id, title, goal, state, in_turn) VALUES
			('works', 'p', '', '', 'working', true), ('paused', 'p', '', '', 'paused', false), ('done', 'p', '', '', 'done', false),
			('idle', 'p', '', '', 'working', false), ('failed', 'p', '', '', 'failed', false);
		INSERT INTO schedule_runs (id, schedule_id, for_at, state, thread_id, created_at)
			SELECT 'of ' || id, 's', now() - row_number() OVER (ORDER BY id) * interval '1 day', 'running', id, now() - interval '1 day' FROM threads;
		INSERT INTO schedule_runs (id, schedule_id, for_at, state, created_at) VALUES
			('forgotten', 's', now() - interval '7 days', 'running', now() - interval '7 days'), ('waited', 's', now() - interval '6 days', 'queued', now() - interval '6 days'),
			('just now', 's', now(), 'running', now()), ('over', 's', now() - interval '8 days', 'skipped', now() - interval '8 days')`); err != nil {
		t.Fatal(err)
	}
	if v, err := db.UpIn(dsn, "second", 0); err != nil || v != newestRecords(t) {
		t.Fatalf("UpIn to the newest = %d, %v", v, err)
	}
	rows, err := p.Query(ctx, `SELECT id || ': ' || state || CASE WHEN ended_at IS NULL THEN '' ELSE ', ended' END FROM schedule_runs ORDER BY id COLLATE "C"`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if want := []string{
		"forgotten: missed, ended", "just now: running", "of done: succeeded, ended", "of failed: failed, ended", "of idle: succeeded, ended",
		"of paused: running", "of works: running", "over: skipped", "waited: missed, ended",
	}; err != nil || !slices.Equal(got, want) {
		t.Errorf("%v\n got %q\nwant %q", err, got, want)
	}
}
