//go:build integration

package db_test

import (
	"context"
	"testing"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// No stand-ins (connectors P7): control/00004 drops plain, and a connection keeps its hosts.
func TestPlainGoesAndHostsStay(t *testing.T) {
	dsn := dbtest.Empty(t)
	if err := db.UpBrokerTo(dsn, 3); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	p := open(t, dsn)
	if _, err := p.Exec(ctx, `INSERT INTO credentials (kind, name, hosts, plain) VALUES ('connection', 'stripe', '{api.stripe.com}', false)`); err != nil {
		t.Fatal(err)
	}
	if err := db.UpBroker(dsn, nil); err != nil {
		t.Fatal(err)
	}
	var cols int
	if err := p.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'credentials' AND column_name = 'plain'`).Scan(&cols); err != nil || cols != 0 {
		t.Fatalf("plain left: %d, %v", cols, err)
	}
	var hosts []string
	if err := p.QueryRow(ctx, `SELECT hosts FROM credentials WHERE name = 'stripe'`).Scan(&hosts); err != nil || len(hosts) != 1 || hosts[0] != "api.stripe.com" {
		t.Fatalf("hosts: %v, %v", hosts, err)
	}
}
