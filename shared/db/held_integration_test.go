//go:build integration

package db_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// The broker refuses to start the drop while its own records hold a project, and names each one; with none, or once
// the tables are gone, it goes on.
func TestTheDropWaitsForHeldProjectsCheck(t *testing.T) {
	dsn := dbtest.Empty(t)
	stop := errors.New("the release before")
	if err := db.UpBroker(dsn, func(context.Context, *sql.DB) error { return stop }); !errors.Is(err, stop) {
		t.Fatalf("UpBroker = %v", err)
	}
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	ctx := context.Background()
	if err := db.RefuseHeld(ctx, conn); err != nil {
		t.Fatalf("no project held: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO projects (id, name) VALUES ('pr_b', 'Billing'), ('pr_a', 'Atlas')`); err != nil {
		t.Fatal(err)
	}
	err = db.RefuseHeld(ctx, conn)
	var held *db.HeldError
	if !errors.As(err, &held) || len(held.Projects) != 2 {
		t.Fatalf("RefuseHeld = %v, want both projects named", err)
	}
	for _, want := range []string{"pr_a (Atlas)", "pr_b (Billing)"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%q does not name %s", err, want)
		}
	}
	if _, err := conn.ExecContext(ctx, `DROP TABLE projects CASCADE`); err != nil {
		t.Fatal(err)
	}
	if err := db.RefuseHeld(ctx, conn); err != nil {
		t.Fatalf("with the tables dropped: %v", err)
	}
}
