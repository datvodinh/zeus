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
	"time"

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
		PullPoll: time.Minute, PullIdle: 10 * time.Minute, KeysInFiles: true,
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
		h.dropLocks()
	})
	return h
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

// claimedWorkspace makes a workspace with `Add`, signs its owner in and gives its id, schema and the owner's cookie.
//
//nolint:gocritic // hugeParam: a test's own copy of the configuration
func claimedWorkspace(t *testing.T, h *Host, cfg server.Config, owner string) (id, schema string, cookie *http.Cookie) {
	t.Helper()
	if _, err := Add(t.Context(), cfg, owner+"'s"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := h.pool.QueryRow(t.Context(), `SELECT id, schema_name FROM workspaces ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&id, &schema); err != nil {
		t.Fatal(err)
	}
	return id, schema, session(t, h, owner, id, "token-"+owner, true)
}

func TestRemovingOneWorkspaceLeavesTheOthers(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.Workspaces = true
	h := started(t, cfg)
	h.sweepEvery = 50 * time.Millisecond
	home := session(t, h, "dana", h.home, "token-dana", true)
	gone, goneSchema, riley := claimedWorkspace(t, h, cfg, "riley")
	kept, keptSchema, sam := claimedWorkspace(t, h, cfg, "sam")
	app := h.appMux()
	servers := map[string]*server.Server{}
	for _, id := range []string{h.home, gone, kept} {
		s, err := h.server(t.Context(), id)
		if err != nil {
			t.Fatalf("server(%s): %v", id, err)
		}
		servers[id] = s
		if _, err := h.pool.Exec(t.Context(), `INSERT INTO `+map[string]string{h.home: "public", gone: goneSchema, kept: keptSchema}[id]+`.settings (key, value) VALUES ('p1', to_jsonb($1::text))`, id); err != nil {
			t.Fatal(err)
		}
	}
	h.serve(t.Context())

	removal, err := Remove(t.Context(), cfg, gone, true, 30*time.Second, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("Remove: %v (%v)", err, removal)
	}
	if len(removal.Left) != 0 {
		t.Fatalf("a removal with keys in the data folder left %v", removal.Left)
	}

	// The removed workspace: no server, schema, folder, row, person or sign-in; its computers name a CA nobody has.
	h.mu.Lock()
	_, open := h.servers[gone]
	h.mu.Unlock()
	if open || h.named(common.ServerName(servers[gone].Pin())) != servers[h.home] {
		t.Fatal("the removed workspace is still served")
	}
	var left int
	if err := h.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM information_schema.schemata WHERE schema_name = $1)
		+ (SELECT count(*) FROM workspaces WHERE id = $2) + (SELECT count(*) FROM users WHERE workspace_id = $2)`, goneSchema, gone).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d rows or schemas of the removed workspace are left (%v)", left, err)
	}
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "workspaces", gone)); !os.IsNotExist(err) {
		t.Fatalf("the removed workspace's folder: %v", err)
	}
	if w := get(app, http.MethodGet, "/v1/backups/p1", riley); w.Code != http.StatusUnauthorized {
		t.Fatalf("the removed workspace's owner: %d, want 401", w.Code)
	}
	if _, err := h.server(t.Context(), gone); err == nil {
		t.Fatal("the removed workspace opened again")
	}

	// The others: the same open server, their rows, folders and sign-ins.
	for id, schema := range map[string]string{h.home: "public", kept: keptSchema} {
		h.mu.Lock()
		s := h.servers[id]
		h.mu.Unlock()
		if s != servers[id] || h.named(common.ServerName(s.Pin())) != s {
			t.Fatalf("workspace %s was closed or opened again", id)
		}
		var name string
		if err := h.pool.QueryRow(t.Context(), `SELECT value #>> '{}' FROM `+schema+`.settings WHERE key = 'p1'`).Scan(&name); err != nil || name != id {
			t.Fatalf("workspace %s's row: %q, %v", id, name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "workspaces", kept, "ca.pem")); err != nil {
		t.Fatalf("the kept workspace's folder: %v", err)
	}
	for who, c := range map[string]*http.Cookie{"dana": home, "sam": sam} {
		if w := get(app, http.MethodGet, "/v1/backups/nothing", c); w.Code == http.StatusUnauthorized || w.Code == http.StatusServiceUnavailable {
			t.Fatalf("%s after the removal: %d", who, w.Code)
		}
	}
}
