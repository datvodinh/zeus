//go:build integration

package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
)

func stored(t *testing.T, pool *pgxpool.Pool, table, where string) []byte {
	t.Helper()
	var b []byte
	if err := pool.QueryRow(t.Context(), `SELECT value_sealed FROM `+table+` WHERE `+where).Scan(&b); err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	return b
}

func TestPutSealsAValueAndGetOpensIt(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	v, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	exp := time.Now().Add(time.Hour).Truncate(time.Second)
	if err := v.Put(t.Context(), "secret", "stripe/api-key", "stripe", []byte("sk_live_value"), pgtype.Timestamptz{Time: exp, Valid: true}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, err := v.Get(t.Context(), "secret", "stripe/api-key")
	if err != nil || string(got) != "sk_live_value" {
		t.Fatalf("Get = %q, %v", got, err)
	}
	if raw := stored(t, pool, "credentials", `name = 'stripe/api-key'`); bytes.Contains(raw, []byte("sk_live_value")) || isTransit(raw) {
		t.Fatalf("stored value is not sealed under the key file: %q", raw)
	}
	var at time.Time
	if err := pool.QueryRow(t.Context(), `SELECT expires_at FROM credentials WHERE name = 'stripe/api-key'`).Scan(&at); err != nil || !at.Equal(exp) {
		t.Fatalf("expires_at = %v (%v), want %v", at, err, exp)
	}

	if err := v.Put(t.Context(), "secret", "stripe/api-key", "stripe", []byte("rotated"), pgtype.Timestamptz{}); err != nil {
		t.Fatalf("Put again: %v", err)
	}
	if got, _ := v.Get(t.Context(), "secret", "stripe/api-key"); string(got) != "rotated" {
		t.Fatalf("after a second Put, Get = %q", got)
	}
}

func TestGetOfWhatWasNeverStoredFails(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	v, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Put(t.Context(), "secret", "db", "", []byte("dev-password"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string][2]string{
		"another kind": {"ssh_key", "db"},
		"another name": {"secret", "db2"},
	} {
		if got, err := v.Get(t.Context(), c[0], c[1]); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: Get = %q, %v; want no rows", name, got, err)
		}
	}
}

func TestASealedValueMovedToAnotherRowDoesNotOpen(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	v, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"db", "db_admin"} {
		if err := v.Put(t.Context(), "secret", name, "", []byte(name+"-password"), pgtype.Timestamptz{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(t.Context(), `UPDATE credentials SET value_sealed = (SELECT value_sealed FROM credentials WHERE name = 'db_admin') WHERE name = 'db'`); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Get(t.Context(), "secret", "db"); err == nil {
		t.Fatalf("the admin value opened as the other one: %q", got)
	}
}

func TestAVaultOpenedWithAnotherKeyFileOpensNothing(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	v, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Put(t.Context(), "secret", "db", "", []byte("password"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	other, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := other.Get(t.Context(), "secret", "db"); err == nil {
		t.Fatalf("a vault with another key read %q", got)
	}
}

func TestValuesOfAConnectionAreSealedEachUnderItsOwnKey(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	v, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	if err := v.PutValue(t.Context(), "connection", "stripe", "STRIPE_KEY", []byte("v"), ""); err == nil {
		t.Fatal("a value was stored for a connection that does not exist")
	}
	if err := v.Put(t.Context(), "connection", "stripe", "", nil, pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Values(t.Context(), "connection", "stripe"); err != nil || len(got) != 0 {
		t.Fatalf("Values of a connection with none = %v, %v", got, err)
	}
	for k, val := range map[string]string{"STRIPE_KEY": "sk_live_1", "STRIPE_HOOK": "whsec_2"} {
		if err := v.PutValue(t.Context(), "connection", "stripe", k, []byte(val), "hint"); err != nil {
			t.Fatalf("PutValue %s: %v", k, err)
		}
	}
	got, err := v.Values(t.Context(), "connection", "stripe")
	if err != nil || len(got) != 2 || string(got["STRIPE_KEY"]) != "sk_live_1" || string(got["STRIPE_HOOK"]) != "whsec_2" {
		t.Fatalf("Values = %v, %v", got, err)
	}
	if raw := stored(t, pool, "credential_values", `key = 'STRIPE_KEY'`); bytes.Contains(raw, []byte("sk_live_1")) {
		t.Fatal("a connection's value is stored in the clear")
	}
	if _, err := pool.Exec(t.Context(), `UPDATE credential_values SET value_sealed = (SELECT value_sealed FROM credential_values WHERE key = 'STRIPE_HOOK') WHERE key = 'STRIPE_KEY'`); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Values(t.Context(), "connection", "stripe"); err == nil {
		t.Fatalf("a value moved under another key opened: %v", got)
	}
}

func TestOpeningWithOpenBaoMovesEveryFileKeyValueOnceAndTheyStillOpen(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	dir := t.TempDir()
	file, err := Open(t.Context(), Options{Dir: dir}, q)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Put(t.Context(), "secret", "db", "", []byte("password"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if err := file.Put(t.Context(), "connection", "stripe", "", nil, pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if err := file.PutValue(t.Context(), "connection", "stripe", "STRIPE_KEY", []byte("sk_live_1"), ""); err != nil {
		t.Fatal(err)
	}

	bao := newFakeBao(t)
	v, err := Open(t.Context(), Options{Dir: dir, Transit: bao.transit()}, q)
	if err != nil {
		t.Fatalf("Open with OpenBao: %v", err)
	}
	if !isTransit(stored(t, pool, "credentials", `name = 'db'`)) || !isTransit(stored(t, pool, "credential_values", `key = 'STRIPE_KEY'`)) {
		t.Fatal("a value is still sealed under the key file after the move")
	}
	if got, err := v.Get(t.Context(), "secret", "db"); err != nil || string(got) != "password" {
		t.Fatalf("Get after the move = %q, %v", got, err)
	}
	if got, err := v.Values(t.Context(), "connection", "stripe"); err != nil || string(got["STRIPE_KEY"]) != "sk_live_1" {
		t.Fatalf("Values after the move = %v, %v", got, err)
	}

	// Every value moved, so the key file is no copy of anything any more: it goes.
	if _, err := os.Stat(filepath.Join(dir, "vault.key")); !errors.Is(err, os.ErrNotExist) || !v.RemovedKeyFile() {
		t.Fatalf("vault.key after the move: %v, removed %v", err, v.RemovedKeyFile())
	}
	before := len(bao.seen())
	again, err := Open(t.Context(), Options{Dir: dir, Transit: bao.transit()}, q)
	if err != nil {
		t.Fatalf("Open again: %v", err)
	}
	if again.RemovedKeyFile() {
		t.Fatal("the second start says it removed a key file that was gone")
	}
	// The check that the key answers seals one probe; the two stored values are sealed already.
	if n := countOf(bao.seen()[before:], "encrypt"); n > 1 {
		t.Fatalf("the second start sealed %d values, want none of the stored ones again", n)
	}
	if err := v.Put(t.Context(), "secret", "new", "", []byte("fresh"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if !isTransit(stored(t, pool, "credentials", `name = 'new'`)) {
		t.Fatal("a value stored after the move is not sealed by OpenBao")
	}
}

func countOf(all []string, one string) int {
	n := 0
	for _, s := range all {
		if s == one {
			n++
		}
	}
	return n
}

func TestOpeningWithOpenBaoStopsWhenFileKeyValuesAreLeftAndTheKeyFileIsGone(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	dir := t.TempDir()
	file, err := Open(t.Context(), Options{Dir: dir}, q)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Put(t.Context(), "secret", "db", "", []byte("password"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	before := stored(t, pool, "credentials", `name = 'db'`)
	if err := os.Remove(filepath.Join(dir, "vault.key")); err != nil {
		t.Fatal(err)
	}

	_, err = Open(t.Context(), Options{Dir: dir, Transit: newFakeBao(t).transit()}, q)

	if err == nil || !strings.Contains(err.Error(), "vault.key") {
		t.Fatalf("Open = %v, want it to stop and name vault.key", err)
	}
	if !bytes.Equal(stored(t, pool, "credentials", `name = 'db'`), before) {
		t.Fatal("the value nobody can open was overwritten")
	}
}

// A move that fails (OpenBao refuses one value) leaves vault.key where it is: it is still the only copy.
func TestAFailedMoveKeepsTheKeyFile(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	dir := t.TempDir()
	file, err := Open(t.Context(), Options{Dir: dir}, q)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Put(t.Context(), "secret", "db", "", []byte("password"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.ListCredentialsSealed(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE credentials SET value_sealed = 'not sealed by anyone' WHERE name = 'db'`); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), Options{Dir: dir, Transit: newFakeBao(t).transit()}, q); err == nil {
		t.Fatal("a value that does not open moved")
	}
	if _, err := os.Stat(filepath.Join(dir, "vault.key")); err != nil {
		t.Fatalf("vault.key after a failed move: %v", err)
	}
}

func TestOpeningResealsAValueKeptFromWhenCredentialsHadAnEnvironmentOnce(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	dir := t.TempDir()
	v, err := Open(t.Context(), Options{Dir: dir}, q)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	old := func(name string, plain string) []byte {
		b, err := v.key.seal(ctx, name, []byte(plain))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, r := range []struct {
		name, as string
		sealed   []byte
	}{
		{"STRIPE", "secret/STRIPE/dev", old("secret/STRIPE/dev", "test-key")},
		{"STRIPE_PROD", "secret/STRIPE/prod", old("secret/STRIPE/prod", "live-key")},
		{"TAKEN", "secret/STRIPE/prod", old("secret/STRIPE/prod", "live-key")},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO credentials (kind, name, value_sealed, sealed_as) VALUES ('secret', $1, $2, $3)`, r.name, r.sealed, r.as); err != nil {
			t.Fatal(err)
		}
	}
	if err := v.Put(ctx, "connection", "db", "", nil, pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO credential_values (kind, name, key, value_sealed, sealed_as) VALUES ('connection', 'db', 'DB_PASSWORD', $1, 'connection/db/dev/DB_PASSWORD')`,
		old("connection/db/dev/DB_PASSWORD", "pw")); err != nil {
		t.Fatal(err)
	}

	again, err := Open(ctx, Options{Dir: dir}, q)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for name, want := range map[string]string{"STRIPE": "test-key", "STRIPE_PROD": "live-key"} {
		if got, err := again.Get(ctx, "secret", name); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", name, got, err, want)
		}
	}
	if got, err := again.Values(ctx, "connection", "db"); err != nil || string(got["DB_PASSWORD"]) != "pw" {
		t.Errorf("values = %v, %v", got, err)
	}
	if got, err := again.Get(ctx, "secret", "TAKEN"); err == nil {
		t.Errorf("a value written into another row under a former name opened: %q", got)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM credentials WHERE sealed_as <> '' AND name <> 'TAKEN') + (SELECT count(*) FROM credential_values WHERE sealed_as <> '')`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d values still carry a former name, %v", left, err)
	}
	before := stored(t, pool, "credentials", `name = 'STRIPE_PROD'`)
	if _, err := Open(ctx, Options{Dir: dir}, q); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored(t, pool, "credentials", `name = 'STRIPE_PROD'`), before) {
		t.Fatal("a second start resealed a value again")
	}
}

func TestFormerNamesAreOnlyTheRowsOwn(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ kind, name, as, want string }{
		{"secret", "STRIPE", "secret/STRIPE/dev", "secret/STRIPE/dev"},
		{"secret", "STRIPE_PROD", "secret/STRIPE/prod", "secret/STRIPE/prod"},
		{"secret", "STRIPE_STAGING", "secret/STRIPE/staging", "secret/STRIPE/staging"},
		{"github_token", "github", "github_token/github/", "github_token/github/"},
		{"secret", "STRIPE_PROD", "secret/STRIPE/dev", ""},
		{"secret", "OTHER", "secret/STRIPE/prod", ""},
		{"ssh_key", "STRIPE", "secret/STRIPE/dev", ""},
		{"secret", "STRIPE", "", ""},
	} {
		if got := former(c.kind, c.name, c.as); got != c.want {
			t.Errorf("former(%s, %s, %s) = %q, want %q", c.kind, c.name, c.as, got, c.want)
		}
	}
	if got := formerValue("connection", "db", "KEY", "connection/db/dev/KEY"); got != "connection/db/dev/KEY" {
		t.Errorf("formerValue = %q", got)
	}
	if got := formerValue("connection", "db", "KEY", "connection/db/dev/OTHER"); got != "" {
		t.Errorf("formerValue of another key = %q", got)
	}
}

// One kind (migration control/00002): a value moved from an old kind into a connection opens under what it was sealed
// as, for that connection and the variable its old name spells only.
func TestAMovedValueOpensOnlyInTheConnectionItWasMovedTo(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, key, as, want string }{
		{"deploy/token", "DEPLOY_TOKEN", "env_var/deploy/token", "env_var/deploy/token"},
		{"stripe_SECRET", "STRIPE", "secret/stripe", "secret/stripe"},
		{"box", "BOX", "ssh_key/box", "ssh_key/box"},
		{"shop", "SHOP", "login/shop", "login/shop"},
		{"other", "STRIPE", "secret/stripe", ""},
		{"stripe", "OTHER", "secret/stripe", ""},
		{"stripe", "STRIPE", "connection/stripe", ""},
		{"stripe", "STRIPE", "github_token/stripe", ""},
	} {
		if got := formerValue("connection", c.name, c.key, c.as); got != c.want {
			t.Errorf("formerValue(%s, %s, %s) = %q, want %q", c.name, c.key, c.as, got, c.want)
		}
		if got := former("connection", c.name, c.as); (got != "") != (c.want != "" || (c.key == "OTHER" && c.name == "stripe")) {
			t.Errorf("former(%s, %s) = %q", c.name, c.as, got)
		}
	}
	if got := formerValue("secret", "deploy/token", "DEPLOY_TOKEN", "env_var/deploy/token"); got != "" {
		t.Errorf("a row that is not a connection took a moved name: %q", got)
	}
}
