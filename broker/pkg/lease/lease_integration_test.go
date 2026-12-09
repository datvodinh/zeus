//go:build integration

package lease

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
)

func opened(t *testing.T, pool *pgxpool.Pool, dir string) *Leaser {
	t.Helper()
	l, err := Open(t.Context(), dir, "w1", Keys{}, store.New(pool))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return l
}

func TestOpenWithNoOpenBaoKeepsTheKeyInTheDataFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	opened(t, dbtest.Pool(t), dir)
	st, err := os.Stat(filepath.Join(dir, "vault.key"))
	if err != nil {
		t.Fatalf("vault.key: %v", err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("vault.key has mode %v: others can read it", st.Mode().Perm())
	}
}

func TestPutThenNamedAndSecretReadTheValueBack(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	l := opened(t, pool, t.TempDir())
	exp := time.Now().Add(2 * time.Hour).Truncate(time.Second)
	if err := l.Put(t.Context(), "secret", "deploy", "prod", "fly", "token-value", exp); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if err := l.Put(t.Context(), "ssh_key", "deploy", "prod", "", "key-value", time.Time{}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if got, err := l.Secret(t.Context(), "deploy", "prod"); err != nil || got != "token-value" {
		t.Fatalf("Secret = %q, %v", got, err)
	}
	if got, err := l.Named(t.Context(), "ssh_key", "deploy", "prod"); err != nil || got != "key-value" {
		t.Fatalf("Named = %q, %v", got, err)
	}
	if got, err := l.Secret(t.Context(), "deploy", "dev"); err == nil {
		t.Fatalf("Secret of another environment = %q", got)
	}
	var withExpiry, without int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE expires_at = $1), count(*) FILTER (WHERE expires_at IS NULL) FROM credentials`, exp).Scan(&withExpiry, &without); err != nil {
		t.Fatal(err)
	}
	if withExpiry != 1 || without != 1 {
		t.Fatalf("%d rows with the expiry and %d with none, want one of each: a zero time means no expiry", withExpiry, without)
	}
}

func TestValuesAreAConnectionsValuesByVariable(t *testing.T) {
	t.Parallel()
	l := opened(t, dbtest.Pool(t), t.TempDir())
	if err := l.Put(t.Context(), "connection", "stripe", "dev", "", "", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if err := l.PutValue(t.Context(), "connection", "stripe", "dev", "STRIPE_KEY", "sk_live_1", "ve_1"); err != nil {
		t.Fatalf("PutValue: %v", err)
	}
	if err := l.PutValue(t.Context(), "connection", "stripe", "dev", "STRIPE_KEY", "sk_live_2", "ve_2"); err != nil {
		t.Fatalf("PutValue again: %v", err)
	}
	got, err := l.Values(t.Context(), "connection", "stripe", "dev")
	if err != nil || len(got) != 1 || got["STRIPE_KEY"] != "sk_live_2" {
		t.Fatalf("Values = %v, %v; want the newest value", got, err)
	}
	if got, err := l.Values(t.Context(), "connection", "stripe", "prod"); err != nil || len(got) != 0 {
		t.Fatalf("Values of another environment = %v, %v", got, err)
	}
}

func TestOpenWithOpenBaoUsesTheWorkspacesOwnKeyAndWritesNoKeyFile(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var paths []string
	bao := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path+" "+r.Header.Get("X-Vault-Token"))
		mu.Unlock()
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		data := map[string]string{"ciphertext": "vault:v1:" + in["plaintext"]}
		if strings.Contains(r.URL.Path, "/decrypt/") {
			data = map[string]string{"plaintext": strings.TrimPrefix(in["ciphertext"], "vault:v1:")}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(bao.Close)
	dir := t.TempDir()
	token := filepath.Join(dir, "token")
	if err := os.WriteFile(token, []byte("s.token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pool := dbtest.Pool(t)

	l, err := Open(t.Context(), dir, "acme", Keys{Addr: bao.URL, TokenFile: token, Mount: "transit"}, store.New(pool))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := l.Put(t.Context(), "secret", "deploy", "dev", "", "token-value", time.Time{}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if got, err := l.Secret(t.Context(), "deploy", "dev"); err != nil || got != "token-value" {
		t.Fatalf("Secret = %q, %v", got, err)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range paths {
		if p != "/v1/transit/encrypt/broker-acme s.token" && p != "/v1/transit/decrypt/broker-acme s.token" {
			t.Fatalf("OpenBao was asked %q, want only the workspace's key with the broker's token", p)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "vault.key")); err == nil {
		t.Fatal("a key file was written though the key is in OpenBao")
	}
	var sealed []byte
	if err := pool.QueryRow(t.Context(), `SELECT value_sealed FROM credentials WHERE name = 'deploy'`).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	if want := base64.StdEncoding.EncodeToString([]byte("token-value")); !strings.Contains(string(sealed), "vault:v1:"+want) {
		t.Fatalf("stored %q, want what OpenBao sealed", sealed)
	}
}

func TestOpenFailsWhenOpenBaoRefusesTheBroker(t *testing.T) {
	t.Parallel()
	bao := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errors":["permission denied"]}`))
	}))
	t.Cleanup(bao.Close)
	dir := t.TempDir()
	token := filepath.Join(dir, "token")
	if err := os.WriteFile(token, []byte("s.token"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Open(t.Context(), dir, "acme", Keys{Addr: bao.URL, TokenFile: token, Mount: "transit"}, store.New(dbtest.Pool(t)))
	if err == nil || !strings.Contains(err.Error(), "broker-acme") {
		t.Fatalf("Open = %v, want an error that names the key", err)
	}
}
