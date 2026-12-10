package githubapp

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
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

var formRE = regexp.MustCompile(`action="([^"]+)"[^>]*><input type="hidden" name="manifest" value="([^"]+)"`)

func TestStartPagePostsTheManifestToGitHub(t *testing.T) {
	dir := t.TempDir()
	state, _, err := begin(dir, "acme", "zeus-acme", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	mux := serve(t, Config{DataDir: dir, PublicURL: "https://b.example.com/", WebURL: "https://gh.example"})
	rec := get(mux, NewPath+"?state="+state)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "form-action https://gh.example") || !strings.Contains(csp, "script-src 'nonce-") {
		t.Fatalf("csp %q", csp)
	}
	m := formRE.FindStringSubmatch(rec.Body.String())
	if m == nil {
		t.Fatalf("no form in %s", rec.Body)
	}
	if got := html.UnescapeString(m[1]); got != "https://gh.example/organizations/acme/settings/apps/new?state="+state {
		t.Fatalf("action %q", got)
	}
	var man struct {
		Name     string            `json:"name"`
		URL      string            `json:"url"`
		Redirect string            `json:"redirect_url"`
		Public   bool              `json:"public"`
		Hook     map[string]any    `json:"hook_attributes"`
		Perms    map[string]string `json:"default_permissions"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(m[2])), &man); err != nil {
		t.Fatal(err)
	}
	if man.Name != "zeus-acme" || man.URL != "https://b.example.com" || man.Redirect != "https://b.example.com"+CallbackPath || man.Public || man.Hook["active"] != false {
		t.Fatalf("manifest %+v", man)
	}
	if len(man.Perms) != len(Permissions) || man.Perms["administration"] != "write" || man.Perms["checks"] != "read" {
		t.Fatalf("permissions %v", man.Perms)
	}
	// The start page does not use the link up: only GitHub's callback does.
	if _, err := check(dir, state, time.Now()); err != nil {
		t.Fatalf("start used the link: %v", err)
	}
}

func TestPersonalAccountAction(t *testing.T) {
	if got := action("", "", "s"); got != "https://github.com/settings/apps/new?state=s" {
		t.Fatal(got)
	}
}

func TestCallbackRefusals(t *testing.T) {
	dir := t.TempDir()
	state, _, err := begin(dir, "", "app", time.Now())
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

func TestNothingOnceAnAppIsSet(t *testing.T) {
	dir := t.TempDir()
	state, _, err := begin(dir, "", "app", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	mux := serve(t, Config{DataDir: dir, PublicURL: "http://localhost:8080", Configured: true})
	for _, path := range []string{NewPath + "?state=" + state, CallbackPath + "?code=c&state=" + state} {
		if rec := get(mux, path); rec.Code != http.StatusConflict {
			t.Fatalf("%s: %d", path, rec.Code)
		}
	}
	if take(dir) != "" {
		t.Fatal("handed on a code with an App set")
	}
}
