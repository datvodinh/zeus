//go:build integration

package db_test

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// One kind (connectors P3): every env var, secret, SSH key and login is a connection after control/00002, with one
// value under the variable its name spelled and what it was sealed as; a taken name gets its kind as a suffix; leases
// follow; github_token stays; agent scope and lease length are gone.
func TestOldKindsBecomeConnections(t *testing.T) {
	dsn := dbtest.Empty(t)
	if err := db.UpBrokerTo(dsn, 1); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	p := open(t, dsn)
	for _, sql := range []string{
		`INSERT INTO credentials (kind, name, value_sealed, hint, machines) VALUES
		  ('env_var', 'deploy/token', '\x01', 'oken', '{box}'), ('secret', 'stripe', '\x02', '', '{}'),
		  ('ssh_key', 'box', '\x03', '', '{}'), ('login', 'shop', '\x04', '', '{}'), ('secret', '1pass', '\x05', '', '{}'),
		  ('env_var', 'stripe', '\x06', '', '{}'), ('connection', 'shop', '\x07', '', '{}'), ('github_token', 'github', '\x08', '', '{}')`,
		`UPDATE credentials SET sealed_as = 'secret/STRIPE/dev' WHERE kind = 'secret' AND name = 'stripe'`,
		`INSERT INTO leases (id, kind, name, run_id, machine_id, harness, expires_at) VALUES ('ls1', 'ssh_key', 'box', 'r1', 'm1', 'claude-code', now())`,
	} {
		if _, err := p.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.UpBroker(dsn, nil); err != nil {
		t.Fatal(err)
	}
	rows, err := p.Query(ctx, `SELECT c.kind, c.name, c.plain, c.sealed_as, coalesce(v.key, ''), coalesce(v.sealed_as, ''), coalesce(encode(v.value_sealed, 'hex'), ''), c.description
		FROM credentials c LEFT JOIN credential_values v USING (kind, name) ORDER BY c.kind, c.name`)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for rows.Next() {
		var kind, name, as, key, vas, val, desc string
		var plain bool
		if err := rows.Scan(&kind, &name, &plain, &as, &key, &vas, &val, &desc); err != nil {
			t.Fatal(err)
		}
		if kind == "connection" && name != "shop" && (!plain || !strings.HasPrefix(desc, "Moved from ") || !strings.HasSuffix(desc, ": say what it is for and where it is used")) {
			t.Errorf("%s is not a plain connection that asks what it is for: %v %q", name, plain, desc)
		}
		got = append(got, strings.Join([]string{kind, name, as, key, vas, val}, " "))
	}
	want := []string{
		"connection 1pass secret/1pass _1PASS secret/1pass 05",
		"connection box ssh_key/box BOX ssh_key/box 03",
		"connection deploy/token env_var/deploy/token DEPLOY_TOKEN env_var/deploy/token 01",
		"connection shop    ",
		"connection shop_LOGIN login/shop SHOP login/shop 04",
		"connection stripe env_var/stripe STRIPE env_var/stripe 06",
		"connection stripe_SECRET secret/STRIPE/dev STRIPE secret/STRIPE/dev 02",
		"github_token github    ",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("after the move:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	var lease string
	if err := p.QueryRow(ctx, `SELECT kind || ' ' || name FROM leases WHERE id = 'ls1'`).Scan(&lease); err != nil || lease != "connection box" {
		t.Fatalf("the lease is %q, %v", lease, err)
	}
	if has(t, dsn, "one_kind") {
		t.Fatal("the migration left its table")
	}
	var cols int
	if err := p.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'credentials' AND column_name IN ('agents', 'lease_s')`).Scan(&cols); err != nil || cols != 0 {
		t.Fatalf("agent scope and lease length are still columns: %d, %v", cols, err)
	}
}
