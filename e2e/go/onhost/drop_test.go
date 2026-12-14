package onhost

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/e2e/stack"
	"example.com/app/shared/db"
)

// T8.3: a broker whose project tables still hold a project refuses to start and names it, leaving the database as
// the release before left it (the frozen set only), so that release starts on it again and carries the project.
// Once nothing is held it starts, and drops the project tables.
func TestTheDropWaitsForHeldProjects(t *testing.T) {
	dsn := stack.FreshDB(t)
	before := errors.New("the release before")
	if err := db.UpBroker(dsn, func(context.Context, *sql.DB) error { return before }); !errors.Is(err, before) {
		t.Fatalf("the database of the release before: %v", err)
	}
	sqlOn(t, dsn, `INSERT INTO projects (id, name) VALUES ('pr_held', 'Held by the broker')`)

	p := stack.Start(t, "broker-refused", stack.Bin(t, "broker"), nil, "-data", t.TempDir(), "-db", dsn,
		"-http", fmt.Sprintf("127.0.0.1:%d", stack.FreePort(t)), "-daemon", fmt.Sprintf("127.0.0.1:%d", stack.FreePort(t)))
	if err := p.Wait(30 * time.Second); err == nil {
		t.Fatal("the broker started with a project in its own records")
	}
	if out := p.Output(); !strings.Contains(out, "pr_held (Held by the broker)") {
		t.Fatalf("the refusal does not name the project:\n%s", out)
	}
	if got := oneOn(t, dsn, `SELECT (SELECT count(*) FROM projects)::text || ' ' || (to_regclass('goose_control_version') IS NULL)::text || ' ' || (SELECT max(version_id) FROM goose_db_version)::text`); got != "1 true 52" {
		t.Fatalf("after the refusal: projects, no control set, frozen version = %q, want the database as the release before left it", got)
	}

	sqlOn(t, dsn, `DELETE FROM projects`)
	stack.StartBroker(t, stack.Options{DB: dsn})
	if got := oneOn(t, dsn, `SELECT (to_regclass('projects') IS NULL)::text || ' ' || (SELECT max(version_id) FROM goose_broker_version)::text`); got != "true 1" {
		t.Fatalf("after the start: no projects table, broker set's version = %q, want \"true 1\"", got)
	}
}

func sqlOn(t *testing.T, dsn, q string) {
	t.Helper()
	c, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(context.Background()) }()
	if _, err := c.Exec(context.Background(), q); err != nil {
		t.Fatal(err)
	}
}

func oneOn(t *testing.T, dsn, q string) string {
	t.Helper()
	c, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(context.Background()) }()
	var s string
	if err := c.QueryRow(context.Background(), q).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}
