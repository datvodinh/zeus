//go:build integration

package db_test

import (
	"context"
	"testing"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// A second schema of one database comes up to a chosen version and then to the newest, each step in its own version
// table, and the database's own schema is not touched (spike S1 of project-host-resilience).
func TestUpInBringsASecondSchemaToAVersionAndOn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dsn := dbtest.New(t)
	pool := open(t, dsn)
	want, _ := newest(t)
	if _, err := pool.Exec(ctx, "CREATE SCHEMA second"); err != nil {
		t.Fatal(err)
	}
	got, err := db.UpIn(dsn, "second", 25)
	if err != nil || got != 25 {
		t.Fatalf("UpIn to 25 = %d, %v", got, err)
	}
	var has bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns
		WHERE table_schema = 'second' AND table_name = 'projects' AND column_name = 'repos')`).Scan(&has); err != nil || !has {
		t.Fatalf("the second schema at 25 has no projects.repos (%v)", err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO second.projects (id, name, instructions, repos) VALUES ('p1', 'One', '', '{acme/one}')"); err != nil {
		t.Fatal(err)
	}
	if got, err = db.UpIn(dsn, "second", 0); err != nil || got != newestRecords(t) {
		t.Fatalf("UpIn to the newest = %d, %v; want %d", got, err, newestRecords(t))
	}
	var repo string
	if err := pool.QueryRow(ctx, "SELECT repository FROM second.projects WHERE id = 'p1'").Scan(&repo); err != nil || repo != "acme/one" {
		t.Fatalf("the row brought forward: %q, %v", repo, err)
	}
	var mine int64
	if err := pool.QueryRow(ctx, "SELECT max(version_id) FROM public.goose_db_version").Scan(&mine); err != nil || mine != want {
		t.Fatalf("the database's own version is %d (%v), want %d", mine, err, want)
	}
	var rows int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM public.projects").Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("the database's own projects: %d, %v", rows, err)
	}
}

func TestUpInRefusesASchemaThatIsNotThere(t *testing.T) {
	t.Parallel()
	if v, err := db.UpIn(dbtest.New(t), "no_such_schema", 25); err == nil {
		t.Fatalf("UpIn = %d into a schema that does not exist", v)
	}
}
