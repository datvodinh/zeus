//go:build integration

package dbtest_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db/dbtest"
)

func TestNewGivesEachCallItsOwnMigratedDatabase(t *testing.T) {
	t.Parallel()
	a, b := dbtest.New(t), dbtest.New(t)
	if a == b {
		t.Fatalf("two calls returned the same DSN %q", a)
	}
	ctx := context.Background()
	c, err := pgx.Connect(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	var n int
	if err := c.QueryRow(ctx, "SELECT count(*) FROM events").Scan(&n); err != nil {
		t.Fatalf("events table missing after New: %v", err)
	}
	if n != 0 {
		t.Fatalf("fresh database has %d events", n)
	}
}

func TestDatabaseIsDroppedWhenTheTestEnds(t *testing.T) {
	t.Parallel()
	var name string
	t.Run("inner", func(t *testing.T) {
		pool := dbtest.Pool(t)
		if err := pool.QueryRow(context.Background(), "SELECT current_database()").Scan(&name); err != nil {
			t.Fatal(err)
		}
	})
	ctx := context.Background()
	c, err := pgx.Connect(ctx, dbtest.DefaultAdminURL)
	if err != nil {
		t.Skipf("admin database is not at the default URL: %v", err)
	}
	defer func() { _ = c.Close(ctx) }()
	var exists bool
	if err := c.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if name == "" || exists {
		t.Fatalf("database %q still exists after cleanup", name)
	}
}

func TestNewFailsWithTheStartHintWhenPostgresIsDown(t *testing.T) {
	t.Setenv("E2E_DATABASE_URL", "postgres://app:app-dev@127.0.0.1:1/app?sslmode=disable")
	rec := &recorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { _ = recover() }()
		dbtest.New(rec)
	}()
	<-done
	if !rec.failed {
		t.Fatal("New did not fail the test")
	}
	const want = "docker compose -f e2e/compose.yaml up -d --wait postgres"
	if !contains(rec.msg, want) {
		t.Fatalf("message %q does not say %q", rec.msg, want)
	}
}
