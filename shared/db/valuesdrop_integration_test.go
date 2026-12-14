//go:build integration

package db_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// Values in OpenBao (connectors P4): control/00003 drops the sealed columns only once the step before it has moved
// and emptied every value; with a value left it stops the start, and the database stays as it was.
func TestTheSealedColumnsGoOnlyOnceEveryValueIsMoved(t *testing.T) {
	dsn := dbtest.Empty(t)
	if err := db.UpBrokerTo(dsn, 2); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	p := open(t, dsn)
	if _, err := p.Exec(ctx, `INSERT INTO credentials (kind, name, value_sealed) VALUES ('connection', 'stripe', '\x01');
		INSERT INTO credential_values (kind, name, key, value_sealed) VALUES ('connection', 'stripe', 'KEY', '\x02')`); err != nil {
		t.Fatal(err)
	}
	if err := db.UpBroker(dsn, nil); err == nil || !strings.Contains(err.Error(), "still sealed in Postgres") {
		t.Fatalf("with values left: %v", err)
	}
	if v := versionOf(t, dsn, "goose_control_version"); v != 2 {
		t.Fatalf("the control set went on to %d", v)
	}
	ran := 0
	empty := db.Step{Before: 3, Run: func(ctx context.Context, conn *sql.DB) error {
		ran++
		var n int
		if err := conn.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'credentials' AND column_name = 'value_sealed'`).Scan(&n); err != nil || n == 0 {
			return err
		}
		_, err := conn.ExecContext(ctx, `UPDATE credentials SET value_sealed = ''; UPDATE credential_values SET value_sealed = ''`)
		return err
	}}
	if err := db.UpBroker(dsn, nil, empty); err != nil {
		t.Fatal(err)
	}
	var cols int
	if err := p.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_name IN ('credentials', 'credential_values') AND column_name IN ('value_sealed', 'sealed_as')`).Scan(&cols); err != nil || cols != 0 {
		t.Fatalf("sealed columns left: %d, %v", cols, err)
	}
	if err := db.UpBroker(dsn, nil, empty); err != nil || ran != 2 {
		t.Fatalf("a start after the drop: %v, ran %d", err, ran)
	}
}
