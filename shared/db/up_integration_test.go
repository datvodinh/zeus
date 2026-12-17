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
