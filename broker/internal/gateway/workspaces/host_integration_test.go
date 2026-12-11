//go:build integration

package workspaces

import (
	"crypto/sha256"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"example.com/app/broker/internal/gateway/apicheck"
	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/common"
	"example.com/app/shared/db/dbtest"
)

func config(t *testing.T) server.Config {
	t.Helper()
	return server.Config{
		DataDir: t.TempDir(), DatabaseURL: dbtest.New(t), Migrate: true,
		PublicURL: "http://localhost:8080", DaemonURL: "https://localhost:8443",
	}
}

//nolint:gocritic // hugeParam: a test's own copy of the configuration
func started(t *testing.T, cfg server.Config) *Host {
	t.Helper()
	h, err := New(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		for _, s := range h.servers {
			s.Close()
		}
		h.pool.Close()
	})
	return h
}

func setupToken(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "owner-setup-token"))
	if err != nil {
		t.Fatalf("setup token: %v", err)
	}
	return strings.TrimSpace(string(b))
}

func get(h http.Handler, method, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, http.NoBody)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAFreshBrokerHasOneWorkspaceThatItsSetupLinkClaims(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	h := started(t, cfg)
	if h.home == "" || len(h.servers) != 1 || h.servers[h.home] == nil {
		t.Fatalf("home = %q, %d workspaces open; want the first workspace open", h.home, len(h.servers))
	}
	st, err := os.Stat(filepath.Join(cfg.DataDir, "owner-setup-token"))
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("owner-setup-token: %v, mode %v; want a file only the broker reads", err, st.Mode().Perm())
	}
	token := setupToken(t, cfg.DataDir)
	if id, ok := h.claim(t.Context(), token); !ok || id != h.home {
		t.Fatalf("claim(the setup token) = %q, %v; want the first workspace", id, ok)
	}
	if id, ok := h.claim(t.Context(), token+"x"); ok {
		t.Fatalf("another token claimed workspace %q", id)
	}
	if h.owner(t.Context(), h.home) != "" {
		t.Fatal("a fresh workspace has an owner")
	}
	var plain int
	if err := h.pool.QueryRow(t.Context(), `SELECT count(*) FROM workspaces WHERE position($1::bytea in setup_hash) > 0`, []byte(token)).Scan(&plain); err != nil || plain != 0 {
		t.Fatalf("the setup token is stored as it is (%d rows, %v)", plain, err)
	}
}

func TestStartingAgainKeepsTheFirstWorkspaceItsTokenAndItsCA(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	first := started(t, cfg)
	token, pin := setupToken(t, cfg.DataDir), first.servers[first.home].Pin()
	again := started(t, cfg)
	if again.home != first.home {
		t.Fatalf("the second start made workspace %q beside %q", again.home, first.home)
	}
	if setupToken(t, cfg.DataDir) != token {
		t.Fatal("the second start wrote a new setup token")
	}
	if again.servers[again.home].Pin() != pin {
		t.Fatal("the second start made a new CA: paired computers would be refused")
	}
}

func TestAWorkspaceIsNoLongerClaimedOnceSomeoneSignsInToIt(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	h := started(t, cfg)
	if _, err := h.pool.Exec(t.Context(), `INSERT INTO users (id, name, workspace_id) VALUES ('u1', 'Ada', $1)`, h.home); err != nil {
		t.Fatal(err)
	}
	if id, ok := h.claim(t.Context(), setupToken(t, cfg.DataDir)); ok {
		t.Fatalf("the setup link still claims %q though it has an owner", id)
	}
	if got := h.owner(t.Context(), h.home); got != "u1" {
		t.Fatalf("owner = %q, want u1", got)
	}
}

func TestAddMakesAWorkspaceThatOnlyABrokerServingSeveralLetsItsLinkClaim(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	one := started(t, cfg)
	link, err := Add(t.Context(), cfg, "  Acme  ")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	u, err := url.Parse(link)
	if err != nil || !strings.HasPrefix(link, "http://localhost:8080/#setup=") {
		t.Fatalf("link = %q (%v)", link, err)
	}
	token := strings.TrimPrefix(u.Fragment, "setup=")
	if id, ok := one.claim(t.Context(), token); ok {
		t.Fatalf("a broker that serves one workspace let a link claim %q", id)
	}

	cfg.Workspaces = true
	several := started(t, cfg)
	id, ok := several.claim(t.Context(), token)
	if !ok || id == several.home {
		t.Fatalf("claim = %q, %v; want the new workspace", id, ok)
	}
	var name, schema, dir string
	if err := several.pool.QueryRow(t.Context(), `SELECT name, schema_name, dir FROM workspaces WHERE id = $1`, id).Scan(&name, &schema, &dir); err != nil {
		t.Fatal(err)
	}
	if name != "Acme" || !schemaName.MatchString(schema) || dir != filepath.Join("workspaces", id) {
		t.Fatalf("workspace row = %q %q %q", name, schema, dir)
	}
	if len(several.servers) != 1 {
		t.Fatalf("%d workspaces open at start, want the unclaimed one left closed", len(several.servers))
	}
}

func TestAWorkspaceBesideTheFirstOpensInItsOwnSchemaFolderAndCA(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.Workspaces = true
	if _, err := Add(t.Context(), cfg, "Acme"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	h := started(t, cfg)
	var id, schema string
	if err := h.pool.QueryRow(t.Context(), `SELECT id, schema_name FROM workspaces WHERE id <> $1`, h.home).Scan(&id, &schema); err != nil {
		t.Fatal(err)
	}

	s, err := h.server(t.Context(), id)
	if err != nil {
		t.Fatalf("server: %v", err)
	}
	home := h.servers[h.home]
	if s == home || s.Pin() == home.Pin() {
		t.Fatal("the second workspace shares the first one's server or CA")
	}
	if again, _ := h.server(t.Context(), id); again != s {
		t.Fatal("a workspace was opened twice")
	}
	var tables int
	if err := h.pool.QueryRow(t.Context(), `SELECT count(*) FROM information_schema.tables WHERE table_schema = $1 AND table_name = 'machines'`, schema).Scan(&tables); err != nil || tables != 1 {
		t.Fatalf("schema %s has %d machines tables (%v), want its own", schema, tables, err)
	}
	if st, err := os.Stat(filepath.Join(cfg.DataDir, "workspaces", id)); err != nil || !st.IsDir() {
		t.Fatalf("the workspace has no data folder of its own: %v", err)
	}
	if h.named(common.ServerName(s.Pin())) != s || h.named(common.ServerName(home.Pin())) != home {
		t.Fatal("a computer that names a workspace's CA does not get that workspace")
	}
	if h.named("") != home || h.named("broker.example.com") != home || h.named(common.ServerName("unknownpin")) != home {
		t.Fatal("a computer that names no workspace does not get the first one")
	}
	if _, err := h.server(t.Context(), "w_nowhere"); err == nil || err.Error() != "no such workspace" {
		t.Fatalf("server(unknown) = %v", err)
	}
}

func TestTheAppListenerAnswersHealthAndInstallForAnyoneAndTheRestOnlySignedIn(t *testing.T) {
	t.Parallel()
	h := started(t, config(t))
	app := apicheck.Wrap("app", h.appMux())

	w := get(app, http.MethodGet, "/v1/health", nil)
	if w.Code != http.StatusOK || w.Body.String() != "ok" {
		t.Fatalf("health: %d %q", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Frame-Options") != "DENY" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("health has no security headers: %v", w.Header())
	}
	if w := get(app, http.MethodGet, "/v1/install.sh", nil); w.Code != http.StatusOK || !strings.HasPrefix(w.Body.String(), "#!") {
		t.Fatalf("install.sh: %d %.40q", w.Code, w.Body.String())
	}
	for _, path := range []string{"/v1/ws", "/v1/backups/p1", "/v1/anything"} {
		if w := get(app, http.MethodGet, path, nil); w.Code != http.StatusUnauthorized || strings.TrimSpace(w.Body.String()) != "sign in first" {
			t.Errorf("%s with no session: %d %q, want 401", path, w.Code, w.Body.String())
		}
	}
	if w := get(app, http.MethodGet, "/v1/backups/p1", &http.Cookie{Name: auth.CookieName, Value: "forged"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("a forged session: %d", w.Code)
	}
	// With no web server named, the broker has no web app to show.
	if w := get(app, http.MethodGet, "/", nil); w.Code != http.StatusNotFound {
		t.Fatalf("/ with no web server: %d, want 404", w.Code)
	}
}

func TestTheWebAppComesFromItsWebServerAndNothingUnderV1Does(t *testing.T) {
	t.Parallel()
	var asked []string
	var mu sync.Mutex
	webServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.Method+" "+r.URL.Path+" cookie="+r.Header.Get("Cookie"))
		mu.Unlock()
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		_, _ = w.Write([]byte("<html>the app</html>"))
	}))
	t.Cleanup(webServer.Close)
	cfg := config(t)
	cfg.WebURL = webServer.URL
	app := apicheck.Wrap("app", started(t, cfg).appMux())

	for _, path := range []string{"/", "/projects/p_1/threads/th_1", "/assets/index-abc123.js"} {
		w := get(app, http.MethodGet, path, &http.Cookie{Name: auth.CookieName, Value: "secret"})
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "the app") {
			t.Fatalf("%s: %d %q", path, w.Code, w.Body.String())
		}
		if got := w.Header().Values("X-Frame-Options"); len(got) != 1 || got[0] != "DENY" {
			t.Fatalf("%s: X-Frame-Options = %v, want the broker's alone", path, got)
		}
	}
	if w := get(app, http.MethodPost, "/", nil); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /: %d, want 405", w.Code)
	}
	if w := get(app, http.MethodGet, "/v1/anything", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("/v1/anything with no session: %d, want 401", w.Code)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"GET / cookie=", "GET /projects/p_1/threads/th_1 cookie=", "GET /assets/index-abc123.js cookie="}
	if !slices.Equal(asked, want) {
		t.Fatalf("the web server was asked %q, want %q", asked, want)
	}
}

func TestABrokerDoesNotStartWithAWebServerAddressItCannotUse(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.WebURL = "web:8080"
	if _, err := New(t.Context(), cfg, slog.New(slog.DiscardHandler)); err == nil {
		t.Fatal("New took a web server address with no scheme")
	}
}

func session(t *testing.T, h *Host, user, workspace, token string, mfa bool) *http.Cookie {
	t.Helper()
	if _, err := h.pool.Exec(t.Context(), `INSERT INTO users (id, name, workspace_id) VALUES ($1, $1, $2)`, user, workspace); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256([]byte(token))
	if _, err := h.pool.Exec(t.Context(), `INSERT INTO web_sessions (token_hash, user_id, expires_at, mfa_ok) VALUES ($1, $2, now() + interval '1 hour', $3)`, hash[:], user, mfa); err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: auth.CookieName, Value: token}
}

func TestASignedInRequestGoesToTheWorkspaceOfThePersonWhoAsks(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	// Kept as a file by an older broker: the start moves it into the workspace's blob store.
	dir := filepath.Join(cfg.DataDir, "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "p1"), []byte("sealed"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := started(t, cfg)
	app := h.appMux()

	mine := session(t, h, "u1", h.home, "token-1", true)
	if w := get(app, http.MethodGet, "/v1/backups/p1", mine); w.Code != http.StatusOK || w.Body.String() != "sealed" {
		t.Fatalf("my workspace's backup: %d %q", w.Code, w.Body.String())
	}
	half := session(t, h, "u2", h.home, "token-2", false)
	if w := get(app, http.MethodGet, "/v1/backups/p1", half); w.Code != http.StatusUnauthorized {
		t.Fatalf("a session still waiting for its passkey: %d, want 401", w.Code)
	}
	lost := session(t, h, "u3", "w_gone", "token-3", true)
	w := get(app, http.MethodGet, "/v1/backups/p1", lost)
	if w.Code != http.StatusServiceUnavailable || strings.TrimSpace(w.Body.String()) != "your workspace is not available" {
		t.Fatalf("a person whose workspace is gone: %d %q, want 503", w.Code, w.Body.String())
	}
}

func TestNewFailsWhenTheDatabaseCannotBeMigrated(t *testing.T) {
	t.Parallel()
	cfg := server.Config{DataDir: t.TempDir(), DatabaseURL: "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1", Migrate: true, PublicURL: "http://localhost:8080"}
	if _, err := New(t.Context(), cfg, slog.New(slog.DiscardHandler)); err == nil || !strings.HasPrefix(err.Error(), "migrate: ") {
		t.Fatalf("New = %v, want the migration's error", err)
	}
	if _, err := Add(t.Context(), cfg, "x"); err == nil {
		t.Fatal("Add succeeded with no database")
	}
}
