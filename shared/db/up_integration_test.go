//go:build integration

package db_test

import (
	"context"
	"database/sql"
	"io/fs"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

func newest(t *testing.T) (version int64, count int) {
	t.Helper()
	names, err := fs.Glob(db.Migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		v, err := strconv.ParseInt(n[len("migrations/"):len("migrations/")+5], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		version = max(version, v)
	}
	return version, len(names)
}

// newestRecords is the records' newest version: they run on from the frozen set into records/.
func newestRecords(t *testing.T) int64 {
	t.Helper()
	version, _ := newest(t)
	names, err := fs.Glob(db.Migrations, "records/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		v, err := strconv.ParseInt(n[len("records/"):len("records/")+5], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		version = max(version, v)
	}
	return version
}

func open(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestUpAppliesEveryMigrationOnceAndASecondRunChangesNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dsn := dbtest.New(t)
	pool := open(t, dsn)
	_, files := newest(t)
	var applied int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM goose_db_version WHERE version_id > 0 AND is_applied").Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied != files {
		t.Fatalf("%d migrations applied, %d files", applied, files)
	}
	var tables int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'").Scan(&tables); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		got, err := db.Up(dsn)
		if err != nil {
			t.Fatal(err)
		}
		if got != newestRecords(t) {
			t.Fatalf("Up = version %d, want the newest migration %d", got, newestRecords(t))
		}
	}
	var after, tablesAfter int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM goose_db_version WHERE version_id > 0").Scan(&after); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'").Scan(&tablesAfter); err != nil {
		t.Fatal(err)
	}
	if after != files || tablesAfter != tables {
		t.Fatalf("a second run changed the schema: %d versions (want %d), %d tables (want %d)", after, files, tablesAfter, tables)
	}
}

func TestUpKeepsTheRowsThatAreThere(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dsn := dbtest.New(t)
	pool := open(t, dsn)
	if _, err := pool.Exec(ctx, "INSERT INTO projects (id, name, instructions) VALUES ('p1', 'One', '')"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Up(dsn); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := pool.QueryRow(ctx, "SELECT name FROM projects WHERE id = 'p1'").Scan(&name); err != nil || name != "One" {
		t.Fatalf("the project after Up: %q, %v", name, err)
	}
}

func TestUpFailsOnADatabaseThatIsNotThere(t *testing.T) {
	t.Parallel()
	u, err := url.Parse(dbtest.New(t))
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/no_such_database_here"
	if v, err := db.Up(u.String()); err == nil {
		t.Fatalf("Up = %d on a database that does not exist", v)
	}
}

func TestEveryTableTheQueriesNeedIsThere(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	for _, table := range []string{
		"projects", "threads", "runs", "machines", "events", "stream_heads", "setup_codes", "approvals", "questions",
		"schedules", "state_changes", "project_homes", "wakes",
	} {
		var n int
		if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Errorf("table %s: %v", table, err)
		} else if n != 0 {
			t.Errorf("table %s has %d rows in a fresh database", table, n)
		}
	}
}

// projectTables are the tables the broker's own set drops: project/carry's list.
var projectTables = []string{
	"projects", "threads", "coordinator_state", "wakes", "schedules", "schedule_runs", "conversations", "peer_messages",
	"project_outbox", "memory_entries", "memory_versions", "project_files", "project_file_versions", "file_uploads",
	"pull_requests", "pull_request_streams", "approvals", "questions", "runs", "held_inputs", "project_takes",
	"checkpoints", "capability_calls", "state_changes", "policy_files", "state_files", "state_heads", "state_holds",
	"file_proposals", "artifacts", "artifact_versions", "artifact_comments", "artifact_proposals",
}

func tables(t *testing.T, dsn string) map[string]bool {
	t.Helper()
	rows, err := open(t, dsn).Query(context.Background(), `SELECT table_name::text FROM information_schema.tables WHERE table_schema = current_schema()`)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[n] = true
	}
	return out
}

// T8.4: the broker's database has no project table and none of a project's events, and keeps its own streams; a
// computer's records have every table. Each table a computer has and the broker does not is a project's.
func TestTheBrokerHasNoProjectTables(t *testing.T) {
	t.Parallel()
	broker, records := dbtest.Empty(t), dbtest.Empty(t)
	streams := []string{"chat:p1", "thread:t1", "files:p1", "schedules:p1", "inbox", "fleet", "projects"}
	// The check runs after the frozen set: the events are there as an older broker left them.
	err := db.UpBroker(broker, func(ctx context.Context, c *sql.DB) error {
		for _, s := range streams {
			if _, err := c.ExecContext(ctx, `INSERT INTO events (stream, seq, id, kind, body) VALUES ($1, 1, 'x', 'k', '{}')`, s); err != nil {
				return err
			}
			if _, err := c.ExecContext(ctx, `INSERT INTO stream_heads (stream, seq) VALUES ($1, 1)`, s); err != nil {
				return err
			}
		}
		return db.RefuseHeld(ctx, c)
	})
	if err != nil {
		t.Fatalf("UpBroker: %v", err)
	}
	if _, err := db.Up(records); err != nil {
		t.Fatalf("Up: %v", err)
	}
	ours, theirs := tables(t, broker), tables(t, records)
	var missing []string
	for n := range theirs {
		if !ours[n] && !strings.HasPrefix(n, "goose_") {
			missing = append(missing, n)
		}
	}
	slices.Sort(missing)
	want := slices.Sorted(slices.Values(projectTables))
	if !slices.Equal(missing, want) {
		t.Fatalf("the broker lacks %v, want exactly the project tables %v", missing, want)
	}
	for _, n := range append([]string{"machine_approvals", "machine_runs", "project_homes", "events", "machines"}, projectTables...) {
		if !theirs[n] {
			t.Fatalf("a computer's records lack %s", n)
		}
	}
	for _, q := range []string{`SELECT stream FROM events ORDER BY stream`, `SELECT stream FROM stream_heads ORDER BY stream`} {
		rows, err := open(t, broker).Query(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		left, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(left, []string{"fleet", "inbox", "projects"}) {
			t.Fatalf("%s: %v, want the broker's own streams only", q, left)
		}
	}
	if v := versionOf(t, broker, "goose_broker_version"); v != 1 {
		t.Fatalf("goose_broker_version at %d", v)
	}
}
