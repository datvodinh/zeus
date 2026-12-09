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
	if err := v.Put(t.Context(), "secret", "stripe/api-key", "prod", "stripe", []byte("sk_live_value"), pgtype.Timestamptz{Time: exp, Valid: true}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, err := v.Get(t.Context(), "secret", "stripe/api-key", "prod")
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

	if err := v.Put(t.Context(), "secret", "stripe/api-key", "prod", "stripe", []byte("rotated"), pgtype.Timestamptz{}); err != nil {
		t.Fatalf("Put again: %v", err)
	}
	if got, _ := v.Get(t.Context(), "secret", "stripe/api-key", "prod"); string(got) != "rotated" {
		t.Fatalf("after a second Put, Get = %q", got)
	}
}

func TestGetOfWhatWasNeverStoredOrOfAnotherEnvironmentFails(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	v, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Put(t.Context(), "secret", "db", "dev", "", []byte("dev-password"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string][3]string{
		"another environment": {"secret", "db", "prod"},
		"another kind":        {"ssh_key", "db", "dev"},
		"another name":        {"secret", "db2", "dev"},
	} {
		if got, err := v.Get(t.Context(), c[0], c[1], c[2]); !errors.Is(err, pgx.ErrNoRows) {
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
	for _, env := range []string{"dev", "prod"} {
		if err := v.Put(t.Context(), "secret", "db", env, "", []byte(env+"-password"), pgtype.Timestamptz{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(t.Context(), `UPDATE credentials SET value_sealed = (SELECT value_sealed FROM credentials WHERE env = 'prod') WHERE env = 'dev'`); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Get(t.Context(), "secret", "db", "dev"); err == nil {
		t.Fatalf("the production value opened as the dev one: %q", got)
	}
}

func TestAVaultOpenedWithAnotherKeyFileOpensNothing(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	v, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Put(t.Context(), "secret", "db", "dev", "", []byte("password"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	other, err := Open(t.Context(), Options{Dir: t.TempDir()}, store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := other.Get(t.Context(), "secret", "db", "dev"); err == nil {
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
	if err := v.PutValue(t.Context(), "connection", "stripe", "dev", "STRIPE_KEY", []byte("v"), ""); err == nil {
		t.Fatal("a value was stored for a connection that does not exist")
	}
	if err := v.Put(t.Context(), "connection", "stripe", "dev", "", nil, pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Values(t.Context(), "connection", "stripe", "dev"); err != nil || len(got) != 0 {
		t.Fatalf("Values of a connection with none = %v, %v", got, err)
	}
	for k, val := range map[string]string{"STRIPE_KEY": "sk_live_1", "STRIPE_HOOK": "whsec_2"} {
		if err := v.PutValue(t.Context(), "connection", "stripe", "dev", k, []byte(val), "hint"); err != nil {
			t.Fatalf("PutValue %s: %v", k, err)
		}
	}
	got, err := v.Values(t.Context(), "connection", "stripe", "dev")
	if err != nil || len(got) != 2 || string(got["STRIPE_KEY"]) != "sk_live_1" || string(got["STRIPE_HOOK"]) != "whsec_2" {
		t.Fatalf("Values = %v, %v", got, err)
	}
	if raw := stored(t, pool, "credential_values", `key = 'STRIPE_KEY'`); bytes.Contains(raw, []byte("sk_live_1")) {
		t.Fatal("a connection's value is stored in the clear")
	}
	if _, err := pool.Exec(t.Context(), `UPDATE credential_values SET value_sealed = (SELECT value_sealed FROM credential_values WHERE key = 'STRIPE_HOOK') WHERE key = 'STRIPE_KEY'`); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Values(t.Context(), "connection", "stripe", "dev"); err == nil {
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
	if err := file.Put(t.Context(), "secret", "db", "dev", "", []byte("password"), pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if err := file.Put(t.Context(), "connection", "stripe", "dev", "", nil, pgtype.Timestamptz{}); err != nil {
		t.Fatal(err)
	}
	if err := file.PutValue(t.Context(), "connection", "stripe", "dev", "STRIPE_KEY", []byte("sk_live_1"), ""); err != nil {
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
	if got, err := v.Get(t.Context(), "secret", "db", "dev"); err != nil || string(got) != "password" {
		t.Fatalf("Get after the move = %q, %v", got, err)
	}
	if got, err := v.Values(t.Context(), "connection", "stripe", "dev"); err != nil || string(got["STRIPE_KEY"]) != "sk_live_1" {
		t.Fatalf("Values after the move = %v, %v", got, err)
	}

	before := len(bao.seen())
	if _, err := Open(t.Context(), Options{Dir: dir, Transit: bao.transit()}, q); err != nil {
		t.Fatalf("Open again: %v", err)
	}
	// The check that the key answers seals one probe; the two stored values are sealed already.
	if n := countOf(bao.seen()[before:], "encrypt"); n > 1 {
		t.Fatalf("the second start sealed %d values, want none of the stored ones again", n)
	}
	if err := v.Put(t.Context(), "secret", "new", "dev", "", []byte("fresh"), pgtype.Timestamptz{}); err != nil {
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
	if err := file.Put(t.Context(), "secret", "db", "dev", "", []byte("password"), pgtype.Timestamptz{}); err != nil {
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
