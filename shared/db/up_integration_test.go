//go:build integration

package db_test

import (
	"context"
	"io/fs"
	"net/url"
	"strconv"
	"testing"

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
	want, files := newest(t)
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
		if got != want {
			t.Fatalf("Up = version %d, want the newest migration %d", got, want)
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
