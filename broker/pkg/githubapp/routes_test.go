package githubapp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func serve(t *testing.T, cfg Config) *http.ServeMux {
	t.Helper()
	mux := http.NewServeMux()
	New(cfg).Routes(mux)
	return mux
}

func get(mux *http.ServeMux, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
	return rec
}

func TestPersonalAccountAction(t *testing.T) {
	if got := action("", "", "s"); got != "https://github.com/settings/apps/new?state=s" {
		t.Fatal(got)
	}
}

func TestCallbackRefusals(t *testing.T) {
	dir := t.TempDir()
	state, _, err := begin(dir, link{Name: "app"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	mux := serve(t, Config{DataDir: dir, PublicURL: "http://localhost:8080"})
	for path, want := range map[string]int{
		CallbackPath + "?code=c":                        http.StatusBadRequest,
		CallbackPath + "?state=" + state:                http.StatusBadRequest,
		CallbackPath + "?code=c&state=wrong":            http.StatusForbidden,
		NewPath + "?state=wrong":                        http.StatusForbidden,
		NewPath:                                         http.StatusBadRequest,
		CallbackPath + "?code=c&state=" + state + "x":   http.StatusForbidden,
		CallbackPath + "?code=c&state=" + state[:10]:    http.StatusForbidden,
		CallbackPath + "?code=c&state=%20" + state[1:]:  http.StatusForbidden,
		CallbackPath + "?code=c&state=" + state + "%00": http.StatusForbidden,
	} {
		if rec := get(mux, path); rec.Code != want {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	if take(dir) != "" {
		t.Fatal("a refused callback handed on a code")
	}
	if rec := get(mux, CallbackPath+"?code=c1&state="+state); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "c1") {
		t.Fatalf("callback: %d %s", rec.Code, rec.Body)
	}
	if rec := get(mux, CallbackPath+"?code=c2&state="+state); rec.Code != http.StatusForbidden {
		t.Fatalf("reused: %d", rec.Code)
	}
	if got := take(dir); got != "c1" {
		t.Fatalf("code %q", got)
	}
}
