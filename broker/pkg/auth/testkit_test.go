package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/shared/db/gen/store"
)

const (
	testRPID   = "broker.test"
	testOrigin = "https://broker.test"
	testAppID  = "TEAM123456.com.Example.App"
	testScheme = "com.example.app"
	// testSetupToken claims testWorkspace through the Claim function newTestAuth installs.
	testSetupToken = "setup-token"
	testWorkspace  = "ws_first"
)

var errDown = errors.New("database is down")

// downDB is a database that refuses every statement: a unit test reaches only what an Auth decides without one.
type downDB struct{}

type downRow struct{}

func (downRow) Scan(...any) error { return errDown }

func (downDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errDown
}

func (downDB) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, errDown }

func (downDB) QueryRow(context.Context, string, ...any) pgx.Row { return downRow{} }

// emptyDB counts nobody, and has no more than that.
type emptyDB struct{ downDB }

type zeroRow struct{}

func (zeroRow) Scan(...any) error { return nil }

func (emptyDB) QueryRow(context.Context, string, ...any) pgx.Row { return zeroRow{} }

func testConfig() Config {
	return Config{
		RPID: testRPID, Origins: []string{testOrigin}, PublicURL: testOrigin + "/", Secure: true,
		AppIDs: []string{testAppID},
		Claim: func(_ context.Context, token string) (string, bool) {
			return testWorkspace, token == testSetupToken
		},
	}
}

// newTestAuth builds an Auth on db with every route mounted; edit changes the config first.
func newTestAuth(t *testing.T, db store.DBTX, edit func(*Config)) (*Auth, http.Handler) {
	t.Helper()
	cfg := testConfig()
	if edit != nil {
		edit(&cfg)
	}
	a, err := New(store.New(db), cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	mux := http.NewServeMux()
	a.Routes(mux)
	return a, mux
}

func newDownAuth(t *testing.T, edit func(*Config)) (*Auth, http.Handler) {
	t.Helper()
	return newTestAuth(t, downDB{}, edit)
}

// call sends one request with the given cookies. A string body is sent as is, anything else as JSON.
func call(t *testing.T, h http.Handler, method, target string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rd = strings.NewReader(string(raw))
	}
	req := httptest.NewRequestWithContext(t.Context(), method, target, rd)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// postForm sends a form the way Apple posts its answer back.
func postForm(t *testing.T, h http.Handler, target string, form url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// setCookie returns the cookie a response set under name, or nil.
func setCookie(t *testing.T, rec *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, line := range rec.Header().Values("Set-Cookie") {
		c, err := http.ParseSetCookie(line)
		if err != nil {
			t.Fatalf("Set-Cookie %q: %v", line, err)
		}
		if c.Name == name {
			return c
		}
	}
	return nil
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, want, rec.Body.String())
	}
}

// wantRefusal checks a refusal: the status and the plain-text reason the spec's Error response carries.
func wantRefusal(t *testing.T, rec *httptest.ResponseRecorder, status int, reason string) {
	t.Helper()
	wantStatus(t, rec, status)
	if got := strings.TrimSpace(rec.Body.String()); got != reason {
		t.Fatalf("reason = %q, want %q", got, reason)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("Content-Type = %q, want text/plain", ct)
	}
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("body %q is not a JSON object: %v", rec.Body.String(), err)
	}
	return out
}

// authResult reads the result a redirect back to the web app carries in its fragment.
func authResult(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	wantStatus(t, rec, http.StatusSeeOther)
	loc := rec.Header().Get("Location")
	rest, ok := strings.CutPrefix(loc, testOrigin+"/#auth=")
	if !ok {
		t.Fatalf("Location = %q, want the app with #auth=", loc)
	}
	out, err := url.QueryUnescape(rest)
	if err != nil {
		t.Fatalf("Location %q: %v", loc, err)
	}
	return out
}

// nativeResult reads the query a redirect to the native app's scheme carries.
func nativeResult(t *testing.T, rec *httptest.ResponseRecorder) url.Values {
	t.Helper()
	wantStatus(t, rec, http.StatusSeeOther)
	u, err := url.Parse(rec.Header().Get("Location"))
	if err != nil || u.Scheme != testScheme || u.Host != "auth" {
		t.Fatalf("Location = %q, want %s://auth?…", rec.Header().Get("Location"), testScheme)
	}
	return u.Query()
}
