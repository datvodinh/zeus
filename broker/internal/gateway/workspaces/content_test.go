package workspaces

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/app/broker/internal/server"
)

func TestTheContentHostIsANameOfItsOwn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, url string
		ok        bool
	}{
		{"none: pages run under the app's /c/", "", true},
		{"a name of its own", "https://pages.example", true},
		{"the app's name", "https://APP.example", false},
		{"the app's name on another port", "https://app.example:8444", false},
		{"the editor's name", "https://editor.example", false},
		{"no scheme", "pages.example", false},
		{"not http", "ftp://pages.example", false},
	}
	for _, c := range cases {
		err := contentHost(c.url, "https://app.example", "https://editor.example")
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

func TestTheContentGateKeepsPagesOnTheirOwnHost(t *testing.T) {
	t.Parallel()
	h := &Host{cfg: server.Config{PublicURL: "https://app.example", ContentURL: "https://pages.example"}}
	gate := h.contentGate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "passed") }))
	cases := []struct {
		host, path string
		status     int
	}{
		{"pages.example", "/c/tok/", http.StatusOK},
		{"PAGES.example", "/c/tok/app.js", http.StatusOK},
		{"pages.example", "/v1/health", http.StatusNotFound},
		{"pages.example", "/", http.StatusNotFound},
		{"app.example", "/c/tok/", http.StatusNotFound},
		{"app.example", "/v1/health", http.StatusOK},
		{"pages.example", "/lib/d3@7.9.2/dist/d3.min.js", http.StatusOK},
		{"app.example", "/lib/d3@7.9.2/dist/d3.min.js", http.StatusNotFound},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, c.path, http.NoBody)
		r.Host = c.host
		rec := httptest.NewRecorder()
		gate.ServeHTTP(rec, r)
		if rec.Code != c.status {
			t.Errorf("%s%s = %d, want %d", c.host, c.path, rec.Code, c.status)
		}
	}
}
