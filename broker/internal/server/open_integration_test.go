//go:build integration

package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/internal/worker/backup"
	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/lease"
	"example.com/app/broker/pkg/lease/baotest"
	"example.com/app/broker/pkg/push"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// apple is a stand-in for APNs: it keeps what it was sent and answers each device token as told.
type apple struct {
	mu     sync.Mutex
	sent   map[string]map[string]any
	header map[string]http.Header
	gone   map[string]bool
	srv    *httptest.Server
}

func newApple(t *testing.T) *apple {
	t.Helper()
	a := &apple{sent: map[string]map[string]any{}, header: map[string]http.Header{}, gone: map[string]bool{}}
	a.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.URL.Path, "/3/device/")
		body, _ := io.ReadAll(r.Body)
		payload := map[string]any{}
		_ = json.Unmarshal(body, &payload)
		a.mu.Lock()
		a.sent[token], a.header[token] = payload, r.Header.Clone()
		gone := a.gone[token]
		a.mu.Unlock()
		if gone {
			w.WriteHeader(http.StatusGone)
			_, _ = w.Write([]byte(`{"reason":"Unregistered"}`))
		}
	}))
	t.Cleanup(a.srv.Close)
	return a
}

func (a *apple) got(token string) (map[string]any, http.Header) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sent[token], a.header[token]
}

func (a *apple) client(t *testing.T) *push.APNs {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "apns.p8")
	if err := os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := push.New(file, "KEYID", "TEAMID", a.srv.URL)
	if err != nil || p == nil {
		t.Fatalf("push.New: %v", err)
	}
	return p
}

type opts struct {
	apns *push.APNs
	dir  string
	dsn  string
}

// open is one workspace on its own database and data folder, with keys in files.
func open(t *testing.T, o opts) (*Server, *pgxpool.Pool) {
	t.Helper()
	if o.dsn == "" {
		o.dsn = dbtest.New(t)
	}
	if o.dir == "" {
		o.dir = t.TempDir()
	}
	pool, err := pgxpool.New(t.Context(), o.dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	a, err := auth.New(store.New(pool), auth.Config{RPID: "localhost", Origins: []string{"http://localhost:8080"}, PublicURL: "http://localhost:8080"})
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	cfg := Config{
		DataDir: o.dir, DatabaseURL: o.dsn, PublicURL: "http://localhost:8080", DaemonURL: "https://broker.example.test:8443",
		AppIDs: []string{"TEAM.com.example.app"}, KeysInFiles: true,
	}
	cfg.Defaults()
	s, err := Open(t.Context(), "w1", cfg, Shared{
		Auth: a, APNs: o.apns, Logger: slog.New(slog.DiscardHandler), First: "w1",
		Owner: func(context.Context, string) string { return "u1" },
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(s.Close)
	return s, pool
}

type quiet struct{}

func (quiet) Push(context.Context, *pb.Event) error { return nil }
func (quiet) Close(string)                          {}

func (s *Server) connect(id string) *computers.Machine {
	d := computers.NewMachine(id, "name of "+id, quiet{})
	s.online.Add(d)
	return d
}

func addMachine(t *testing.T, pool *pgxpool.Pool, id, role, status string, harnesses ...string) {
	t.Helper()
	facts, _ := json.Marshal(map[string]any{"harnesses": harnesses})
	if _, err := store.New(pool).CreateMachine(t.Context(), store.CreateMachineParams{ID: id, Name: "row of " + id, Role: role, Os: "linux", Arch: "arm64", Facts: facts, PublicKey: []byte("key of " + id)}); err != nil {
		t.Fatalf("machine %s: %v", id, err)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE machines SET status = $2 WHERE id = $1`, id, status); err != nil {
		t.Fatalf("machine %s: %v", id, err)
	}
}

func TestOpenGivesTheWorkspaceACAAndALeafForTheDaemonURL(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	if s.Pin() == "" {
		t.Fatal("an open workspace has no pin for its CA")
	}
	leaf := s.Leaf()
	if leaf == nil || len(leaf.Certificate) != 2 {
		t.Fatalf("Leaf = %v, want the certificate and its CA", leaf)
	}
	cert, err := x509.ParseCertificate(leaf.Certificate[0])
	if err != nil {
		t.Fatalf("leaf does not parse: %v", err)
	}
	for _, host := range []string{"broker.example.test", "localhost", "127.0.0.1"} {
		if _, err := cert.Verify(x509.VerifyOptions{Roots: s.ca.Pool(), DNSName: host}); err != nil {
			t.Errorf("the leaf does not answer for %s: %v", host, err)
		}
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: s.ca.Pool(), DNSName: "other.example.test"}); err == nil {
		t.Error("the leaf answers for a host name the broker is not reached at")
	}
	if s.App() == nil || s.Daemon() == nil || s.Installs() == nil {
		t.Fatal("an open workspace has no handlers")
	}
}

func TestReopeningADataFolderKeepsItsCAAndAnotherFolderGetsAnother(t *testing.T) {
	t.Parallel()
	dir, dsn := t.TempDir(), dbtest.New(t)
	first, _ := open(t, opts{dir: dir, dsn: dsn})
	again, _ := open(t, opts{dir: dir, dsn: dsn})
	other, _ := open(t, opts{})
	if first.Pin() != again.Pin() {
		t.Fatal("the same data folder opened twice has two CAs: every paired computer would be refused")
	}
	if first.Pin() == other.Pin() {
		t.Fatal("two workspaces share one CA")
	}
}

func TestOpenFailsWhenTheDatabaseCannotBeMigrated(t *testing.T) {
	t.Parallel()
	cfg := Config{DataDir: t.TempDir(), DatabaseURL: "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1", Migrate: true, KeysInFiles: true}
	_, err := Open(t.Context(), "w1", cfg, Shared{Logger: slog.New(slog.DiscardHandler)})
	if err == nil || !strings.HasPrefix(err.Error(), "migrate: ") {
		t.Fatalf("Open = %v, want the migration's error", err)
	}
}

func TestTheGitHubTokenIsKeptInTheWorkspacesVault(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	bao := baotest.New(t)
	var err error
	if s.lease, err = lease.Open(t.Context(), "w1", lease.Keys{Addr: bao.URL, TokenFile: bao.TokenFile}); err != nil {
		t.Fatal(err)
	}
	if err := s.PutGitHubToken(t.Context(), "ghp_token"); err != nil {
		t.Fatalf("PutGitHubToken: %v", err)
	}
	if got, err := s.lease.Named(t.Context(), "github_token", "github"); err != nil || got != "ghp_token" {
		t.Fatalf("read back %q, %v", got, err)
	}
	if got := bao.Secret("workspaces/w1/github-token"); got["token"] != "ghp_token" {
		t.Fatal("the token is not in the workspace's OpenBao path")
	}
	var rows int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM credentials WHERE kind = 'github_token'`).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("the token's row: %d, %v", rows, err)
	}
}

func TestAppServesAProjectsBackupAnd404WhenThereIsNone(t *testing.T) {
	t.Parallel()
	// An older broker kept the backup as a file: the start moves it into the blob store, which serves it from then on.
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "backups"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "backups", "p1"), []byte("sealed"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, _ := open(t, opts{dir: dir})
	get := func(project string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.App().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/backups/"+project, http.NoBody))
		return w
	}
	if w := get("p2"); w.Code != http.StatusNotFound {
		t.Fatalf("status %d with no backup, want 404", w.Code)
	}
	if w := get("p1"); w.Code != http.StatusOK || w.Body.String() != "sealed" || w.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("status %d body %q type %q", w.Code, w.Body.String(), w.Header().Get("Content-Type"))
	}
	if _, err := os.Stat(filepath.Join(dir, "backups")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the old backups folder is still there: %v", err)
	}
	if !s.blobs.Has(backup.Name("p1")) {
		t.Fatal("the backup is not in the blob store")
	}
}

func TestARequestAboutAProjectIsPassedToItsComputer(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	serve := func(fromMachine bool, project string) (*httptest.ResponseRecorder, bool) {
		called := false
		mux := http.NewServeMux()
		own := s.onItsComputer(fromMachine, func(w http.ResponseWriter, _ *http.Request) {
			called = true
			_, _ = w.Write([]byte("own"))
		})
		mux.Handle("GET /x/{project}", own)
		mux.Handle("GET /x", own)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, strings.TrimSuffix("/x/"+project, "/"), http.NoBody))
		return w, called
	}

	if w, called := serve(false, ""); !called || w.Body.String() != "own" {
		t.Fatalf("a request that names no project: status %d, own handler called = %v", w.Code, called)
	}
	if w, called := serve(false, "nowhere"); called || w.Code != http.StatusNotFound {
		t.Fatalf("a project no computer holds: status %d, own handler called = %v", w.Code, called)
	}

	if err := s.homes.SetProjectHome(t.Context(), "there", "m1"); err != nil {
		t.Fatal(err)
	}
	w, called := serve(false, "there")
	if called || w.Code != http.StatusServiceUnavailable || strings.TrimSpace(w.Body.String()) != "the project's computer is offline" {
		t.Fatalf("a project on a computer that is away: status %d body %q, own handler called = %v", w.Code, w.Body.String(), called)
	}

	w, called = serve(true, "there")
	if called || w.Code != http.StatusUnauthorized || strings.TrimSpace(w.Body.String()) != "client certificate required" {
		t.Fatalf("a computer's request with no certificate: status %d body %q", w.Code, w.Body.String())
	}

	s.homes.SetMoving("moving", true)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	mux := http.NewServeMux()
	mux.Handle("GET /x/{project}", s.onItsComputer(false, func(http.ResponseWriter, *http.Request) { called = true }))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x/moving", http.NoBody).WithContext(ctx))
	if called || w.Code != http.StatusServiceUnavailable || strings.TrimSpace(w.Body.String()) != "the project is moving to its computer" {
		t.Fatalf("a project on its way: status %d body %q", w.Code, w.Body.String())
	}
}

func TestPickHostIsAConnectedApprovedComputerWithTheFirstHostsHarness(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	if got := s.pickHost(t.Context()); got != "" {
		t.Fatalf("pickHost with no computer = %q", got)
	}
	addMachine(t, pool, "m1-offline", "worker", "approved", "claude-code")
	addMachine(t, pool, "m2-pending", "worker", "pending", "claude-code")
	addMachine(t, pool, "m3-other", "worker", "approved", "codex")
	addMachine(t, pool, "m4-node", "capability", "approved", "claude-code")
	for _, id := range []string{"m2-pending", "m3-other", "m4-node"} {
		s.connect(id)
	}
	if got := s.pickHost(t.Context()); got != "" {
		t.Fatalf("pickHost = %q, want none: no computer is connected, approved and has the harness", got)
	}
	addMachine(t, pool, "m5-worker", "worker", "approved", "claude-code", "codex")
	s.connect("m5-worker")
	if got := s.pickHost(t.Context()); got != "m5-worker" {
		t.Fatalf("pickHost = %q, want m5-worker", got)
	}
	addMachine(t, pool, "m6-coordinator", computers.RoleCoordinator, "approved", "claude-code")
	s.connect("m6-coordinator")
	if got := s.pickHost(t.Context()); got != "m6-coordinator" {
		t.Fatalf("pickHost = %q, want the computer paired for coordinators before the others", got)
	}
}

func TestSaveSettingsRefusesNoHostAndRepairsWhatItKeeps(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	err := s.saveSettings(t.Context(), &pb.Settings{})
	wantBad(t, err, "the coordinator needs at least one host")

	st := &pb.Settings{CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "codex", NoLogin: true}}, MaxParallelPerSubscription: -4, QuietHours: "01:00-02:00"}
	if err := s.saveSettings(t.Context(), st); err != nil {
		t.Fatalf("saveSettings: %v", err)
	}
	got := s.settings(t.Context())
	if len(got.CoordinatorHosts) != 1 || got.CoordinatorHosts[0].Harness != "codex" || got.CoordinatorHosts[0].NoLogin {
		t.Fatalf("hosts = %v, want codex with the no-login mark cleared", got.CoordinatorHosts)
	}
	if got.MaxParallelPerSubscription != 3 || got.QuietHours != "01:00-02:00" {
		t.Fatalf("settings = %v", got)
	}
}

func TestHostSignedInIsFalseOnlyWhenEveryComputerThatCanHostSaysNo(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	host := &pb.CoordinatorHost{Harness: "claude-code"}
	if s.hostSignedIn(t.Context(), host) {
		t.Fatal("signed in with no computer at all")
	}
	if !s.hostSignedIn(t.Context(), &pb.CoordinatorHost{Harness: "opencode"}) {
		t.Fatal("OpenCode's free models need no sign-in, with or without a computer")
	}
	if s.hostSignedIn(t.Context(), &pb.CoordinatorHost{Harness: "opencode", Model: "anthropic/claude"}) {
		t.Fatal("OpenCode on another provider's model counts as signed in with no computer")
	}
	said := func(id, state string) {
		facts, _ := json.Marshal(map[string]any{"harnesses": []string{"claude-code"}, "signIns": []map[string]string{{"harness": "claude-code", "state": state}}})
		if _, err := pool.Exec(t.Context(), `UPDATE machines SET facts = $2 WHERE id = $1`, id, facts); err != nil {
			t.Fatal(err)
		}
	}
	addMachine(t, pool, "m1", "worker", "approved", "claude-code")
	if !s.hostSignedIn(t.Context(), host) {
		t.Fatal("a computer whose daemon said nothing of sign-in counts as maybe signed in")
	}
	said("m1", "no")
	if s.hostSignedIn(t.Context(), host) {
		t.Fatal("signed in though the only computer says no")
	}
	addMachine(t, pool, "m2", "worker", "approved", "claude-code")
	said("m2", "unknown")
	if !s.hostSignedIn(t.Context(), host) {
		t.Fatal("a computer that cannot tell counts as maybe signed in")
	}
}
