// Package dbtest gives an integration test its own migrated Postgres database.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/db"
)

// DefaultAdminURL is the Postgres of e2e/compose.yaml.
//
//nolint:gosec // the local test stack's password, written in e2e/compose.yaml too
const DefaultAdminURL = "postgres://app:app-dev@127.0.0.1:54330/app?sslmode=disable"

const startHint = "docker compose -f e2e/compose.yaml up -d --wait database"

func adminURL() string {
	if v := os.Getenv("E2E_DATABASE_URL"); v != "" {
		return v
	}
	return DefaultAdminURL
}

// New creates a database with a random name and every migration applied, drops it when the test ends, and returns
// its DSN. It fails the test when Postgres cannot be reached.
func New(t testing.TB) string {
	t.Helper()
	return create(t, func(ctx context.Context, c *pgx.Conn) (string, error) {
		name, err := Ready(ctx, c, adminURL(), "records", func(dsn string) error {
			_, err := db.Up(dsn)
			return err
		})
		return " TEMPLATE " + name, err
	})
}

// Empty is New with no migration applied.
func Empty(t testing.TB) string {
	t.Helper()
	return create(t, func(context.Context, *pgx.Conn) (string, error) { return "", nil })
}

func create(t testing.TB, from func(context.Context, *pgx.Conn) (string, error)) string {
	t.Helper()
	admin := adminURL()
	u, err := url.Parse(admin)
	if err != nil {
		t.Fatalf("dbtest: E2E_DATABASE_URL is not a URL: %v", err)
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	name := "t_" + hex.EncodeToString(b)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatalf("dbtest: Postgres is not reachable at %s (%v). Start it with: %s", u.Host, err, startHint)
	}
	defer func() { _ = c.Close(context.Background()) }()
	template, err := from(ctx, c)
	if err != nil {
		t.Fatalf("dbtest: migrate: %v", err)
	}
	if _, err := c.Exec(ctx, "CREATE DATABASE "+name+template); err != nil {
		t.Fatalf("dbtest: create database: %v", err)
	}
	t.Cleanup(func() { drop(admin, name) })
	// Only a crash of Postgres itself could show it, and a test makes thousands of commits.
	if _, err := c.Exec(ctx, "ALTER DATABASE "+name+" SET synchronous_commit = off"); err != nil {
		t.Fatalf("dbtest: no wait for the disk: %v", err)
	}

	u.Path = "/" + name
	return u.String()
}

// drop has a minute: it waits for a checkpoint, and a drop that is cut off leaves a database that only fills the disk.
func drop(admin, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	c, err := pgx.Connect(ctx, admin)
	if err != nil {
		return
	}
	defer func() { _ = c.Close(context.Background()) }()
	_, _ = c.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
}

// Pool is New plus an open pool on the new database, closed when the test ends.
func Pool(t testing.TB) *pgxpool.Pool {
	t.Helper()
	dsn := New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("dbtest: open pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("dbtest: ping: %v", err)
	}
	return pool
}
