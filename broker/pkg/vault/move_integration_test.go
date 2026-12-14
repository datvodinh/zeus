//go:build integration

package vault

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	"example.com/app/broker/pkg/lease/baotest"
	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// broker is a workspace's database and data folder as a broker before P4 left them, with vault.key.
type broker struct {
	sql  *sql.DB
	dir  string
	file *fileKey
	kv   *KV
	fake *baotest.KV
	bao  *fakeBao
}

func newBroker(t *testing.T) *broker {
	t.Helper()
	dsn := dbtest.Empty(t)
	if err := db.UpBrokerTo(dsn, 2); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	dir := t.TempDir()
	file, err := loadFileKey(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	f := baotest.New(t)
	return &broker{
		sql: conn, dir: dir, file: file, fake: f, bao: newFakeBao(t),
		kv: &KV{Addr: f.URL, TokenFile: f.TokenFile, Mount: "secret", Prefix: "workspaces/ws1"},
	}
}

func (b *broker) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := b.sql.ExecContext(context.Background(), q, args...); err != nil {
		t.Fatal(err)
	}
}

func (b *broker) seal(t *testing.T, key interface {
	seal(ctx context.Context, name string, plain []byte) ([]byte, error)
}, name, value string,
) []byte {
	t.Helper()
	out, err := key.seal(context.Background(), name, []byte(value))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Every value a broker before sealed in Postgres, under vault.key or OpenBao's Transit, under its own name, a former
// environment's or the old kind one kind moved it from, ends in the workspace's KV secret of its connector; the
// columns are emptied, vault.key deleted, and a second run does nothing.
func TestMoveTakesEverySealedValueIntoOpenBaoOnce(t *testing.T) {
	b := newBroker(t)
	ctx := context.Background()
	tr := b.bao.transit()
	b.exec(t, `INSERT INTO credentials (kind, name, value_sealed) VALUES ('connection', 'stripe', $1), ('connection', 'deploy/token', $2), ('github_token', 'github', $3)`,
		b.seal(t, b.file, "connection/stripe", ""), b.seal(t, b.file, "connection/deploy/token", ""), b.seal(t, tr, "github_token/github", "ghp_token"))
	b.exec(t, `INSERT INTO credential_values (kind, name, key, value_sealed, sealed_as) VALUES
		('connection', 'stripe', 'STRIPE_KEY', $1, ''), ('connection', 'stripe', 'HOOK', $2, 'connection/stripe/dev/HOOK'),
		('connection', 'deploy/token', 'DEPLOY_TOKEN', $3, 'env_var/deploy/token')`,
		b.seal(t, b.file, "connection/stripe/STRIPE_KEY", "sk_live"), b.seal(t, tr, "connection/stripe/dev/HOOK", "whsec"),
		b.seal(t, b.file, "env_var/deploy/token", "tok"))

	gone, err := Move(ctx, b.sql, Sealed{Dir: b.dir, Transit: tr}, b.kv)
	if err != nil || !gone {
		t.Fatalf("Move: gone %v, %v", gone, err)
	}
	for p, want := range map[string]string{
		"workspaces/ws1/connectors/stripe":       "HOOK=whsec STRIPE_KEY=sk_live",
		"workspaces/ws1/connectors/deploy/token": "DEPLOY_TOKEN=tok",
		"workspaces/ws1/github-token":            "token=ghp_token",
	} {
		var got []string
		for k, v := range b.fake.Secret(p) {
			got = append(got, k+"="+v)
		}
		if strings.Join(sorted(got), " ") != want {
			t.Errorf("%s holds %v, want %s", p, got, want)
		}
	}
	var left int
	if err := b.sql.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM credentials WHERE length(value_sealed) > 0 OR sealed_as <> '')
		+ (SELECT count(*) FROM credential_values WHERE length(value_sealed) > 0 OR sealed_as <> '')`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d values left in Postgres, %v", left, err)
	}
	if _, err := os.Stat(filepath.Join(b.dir, "vault.key")); !os.IsNotExist(err) {
		t.Fatalf("vault.key is still there: %v", err)
	}
	writes := b.fake.Writes()
	if _, err := Move(ctx, b.sql, Sealed{Dir: b.dir, Transit: tr}, b.kv); err != nil || b.fake.Writes() != writes {
		t.Fatalf("a second move: %v, %d more writes", err, b.fake.Writes()-writes)
	}
}

// A value that cannot be opened stops the move with the value's name and never its value; nothing is emptied.
func TestMoveStopsOnAValueItCannotOpen(t *testing.T) {
	ctx := context.Background()
	for name, c := range map[string]struct {
		as, want string
		gone     bool
	}{
		"vault.key is gone":            {"", "put the file back", true},
		"sealed for another row":       {"connection/other/KEY", "open connection/db/KEY", false},
		"a moved name it does not fit": {"env_var/other", "open connection/db/KEY", false},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBroker(t)
			b.exec(t, `INSERT INTO credentials (kind, name, value_sealed) VALUES ('connection', 'db', '\x00')`)
			sealedAs := "connection/db/KEY"
			if c.as != "" {
				sealedAs = c.as
			}
			b.exec(t, `INSERT INTO credential_values (kind, name, key, value_sealed, sealed_as) VALUES ('connection', 'db', 'KEY', $1, $2)`,
				b.seal(t, b.file, sealedAs, "pw-value"), c.as)
			if c.gone {
				if err := os.Remove(filepath.Join(b.dir, "vault.key")); err != nil {
					t.Fatal(err)
				}
			}
			_, err := Move(ctx, b.sql, Sealed{Dir: b.dir, Transit: b.bao.transit()}, b.kv)
			if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "pw-value") {
				t.Fatalf("Move = %v, want %q", err, c.want)
			}
			var n int
			if err := b.sql.QueryRowContext(ctx, `SELECT count(*) FROM credential_values WHERE length(value_sealed) > 0`).Scan(&n); err != nil || n != 1 {
				t.Fatalf("the value was emptied without being moved: %d, %v", n, err)
			}
		})
	}
}

// Once the columns are gone there is nothing to move.
func TestMoveAfterTheDropDoesNothing(t *testing.T) {
	b := newBroker(t)
	b.exec(t, `UPDATE credentials SET value_sealed = ''`)
	b.exec(t, `ALTER TABLE credentials DROP COLUMN value_sealed`)
	if gone, err := Move(context.Background(), b.sql, Sealed{Dir: b.dir}, b.kv); err != nil || gone || b.fake.Writes() != 0 {
		t.Fatalf("Move after the drop: %v, %v, %d writes", gone, err, b.fake.Writes())
	}
}

func sorted(s []string) []string {
	for i := range s {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
	return s
}
