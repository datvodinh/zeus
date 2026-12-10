package lease

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Open reads nothing from the database, so these run with no Postgres: the queries are nil.

func TestOpenWithNoOpenBaoKeepsTheKeyInTheDataFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Open(t.Context(), dir, "w1", Keys{}, nil); err != nil {
		t.Fatalf("Open: %v", err)
	}
	st, err := os.Stat(filepath.Join(dir, "vault.key"))
	if err != nil {
		t.Fatalf("vault.key: %v", err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("vault.key has mode %v: others can read it", st.Mode().Perm())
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
	_, err := Open(t.Context(), dir, "acme", Keys{Addr: bao.URL, TokenFile: token, Mount: "transit"}, nil)
	if err == nil || !strings.Contains(err.Error(), "broker-acme") {
		t.Fatalf("Open = %v, want an error that names the key", err)
	}
}
