package content

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/artifact"
)

// fakeHomes keeps project p1 on machine m1 and answers a pass as the computer would, with headers of its own.
type fakeHomes struct {
	moving bool
	passed *http.Request
}

func (h *fakeHomes) Owner(_ context.Context, _, id string) string {
	if id == "p1" {
		return "m1"
	}
	return ""
}

func (h *fakeHomes) Settled(context.Context, string, string) bool { return !h.moving }

func (h *fakeHomes) Pass(w http.ResponseWriter, r *http.Request, home, _ string) {
	h.passed = r
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Set-Cookie", "session=1")
	_, _ = w.Write([]byte("<p>" + home + "</p>"))
}

func newService(h *fakeHomes, contentURL string) *Service {
	cfg := Config{Workspace: "ws1", PublicURL: "https://zeus.example.com", ContentURL: contentURL}
	return New(cfg, NewSigner(), h, func(context.Context) ([][]byte, error) { return nil, nil })
}

func TestOpenSignsAnAddressOfOneVersionForAnHour(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ contentURL, base string }{
		{"https://content.zeus.example.com/", "https://content.zeus.example.com/c/"},
		{"", "https://zeus.example.com/c/"},
	} {
		s := newService(&fakeHomes{}, c.contentURL)
		now := time.Unix(1_800_000_000, 0)
		s.now = func() time.Time { return now }
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/v1/artifacts/p1/q4-plan/open?version=2", nil)
		r.SetPathValue("project", "p1")
		r.SetPathValue("name", "q4-plan")
		s.Open(rec, r)
		var out struct {
			URL       string `json:"url"`
			ExpiresMs int64  `json:"expires_ms"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%d %s %v", rec.Code, rec.Body, err)
		}
		tok, ok := strings.CutPrefix(out.URL, c.base)
		if !ok || !strings.HasSuffix(tok, "/") || out.ExpiresMs != now.Add(time.Hour).UnixMilli() {
			t.Fatalf("url %q expires %d, want under %s for an hour", out.URL, out.ExpiresMs, c.base)
		}
		claim, err := s.signer.Check(strings.TrimSuffix(tok, "/"))
		if err != nil || claim != (Claim{Workspace: "ws1", Project: "p1", Name: "q4-plan", Version: 2, Expires: now.Add(time.Hour).Unix()}) {
			t.Fatalf("claim %+v, %v", claim, err)
		}
	}
}

func TestOpenRefusesWhatItCannotSign(t *testing.T) {
	t.Parallel()
	s := newService(&fakeHomes{}, "")
	for _, c := range []struct {
		project, name, query string
		code                 int
	}{
		{"p1", "q4-plan", "", http.StatusBadRequest},
		{"p1", "q4-plan", "version=0", http.StatusBadRequest},
		{"p1", "q4-plan", "version=v2", http.StatusBadRequest},
		{"p1", "Q4_Plan", "version=1", http.StatusBadRequest},
		{"p9", "q4-plan", "version=1", http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/v1/artifacts/x/y/open?"+c.query, nil)
		r.SetPathValue("project", c.project)
		r.SetPathValue("name", c.name)
		s.Open(rec, r)
		if rec.Code != c.code {
			t.Errorf("%s/%s?%s: %d, want %d", c.project, c.name, c.query, rec.Code, c.code)
		}
	}
}

func TestServePassesOneFileOfTheClaimedVersionUnderTheContentHostsHeaders(t *testing.T) {
	t.Parallel()
	h := &fakeHomes{}
	s := newService(h, "https://content.zeus.example.com")
	claim := Claim{Workspace: "ws1", Project: "p1", Name: "q4-plan", Version: 2}
	r := httptest.NewRequest(http.MethodGet, "https://content.zeus.example.com/c/tok/js/app.js", nil)
	r.Header.Set("Cookie", "session=app")
	r.Header.Set("Authorization", "Bearer app")
	r.Header.Set("If-None-Match", `"abc"`)
	rec := httptest.NewRecorder()
	s.Serve(rec, r, claim, "tok", "js/app.js")

	in := h.passed
	if in == nil || in.URL.Path != "/v1/artifacts/p1/q4-plan/raw" || in.URL.Query().Get("version") != "2" || in.URL.Query().Get("path") != "js/app.js" {
		t.Fatalf("passed %v", in)
	}
	if len(in.Header) != 1 || in.Header.Get("If-None-Match") != `"abc"` {
		t.Fatalf("passed the headers %v, want only If-None-Match", in.Header)
	}
	got := rec.Header()
	csp := got.Get("Content-Security-Policy")
	for _, part := range []string{
		"sandbox allow-scripts allow-forms;", "default-src 'none'", "connect-src https://content.zeus.example.com/c/tok/;", "frame-ancestors https://zeus.example.com", "form-action 'none'", "base-uri 'none'",
		"script-src https://content.zeus.example.com/c/tok/ https://content.zeus.example.com/lib/ 'unsafe-inline'", "font-src https://content.zeus.example.com/c/tok/ https://content.zeus.example.com/lib/ data:",
	} {
		if !strings.Contains(csp, part) {
			t.Errorf("the page's policy has no %q: %s", part, csp)
		}
	}
	if got.Get("X-Frame-Options") != "" || got.Get("Set-Cookie") != "" || got.Get("X-Robots-Tag") != "none" || got.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("headers = %v", got)
	}
	if rec.Body.String() != "<p>m1</p>" {
		t.Errorf("body = %q", rec.Body)
	}
}

func TestServeOpensNothingElse(t *testing.T) {
	t.Parallel()
	claim := Claim{Workspace: "ws1", Project: "p1", Name: "q4-plan", Version: 2}
	for _, c := range []struct {
		name, method, path string
		claim              Claim
		moving             bool
		code               int
	}{
		{"another workspace", http.MethodGet, "", Claim{Workspace: "ws2", Project: "p1", Name: "q4-plan", Version: 2}, false, http.StatusNotFound},
		{"a write", http.MethodPost, "", claim, false, http.StatusNotFound},
		{"a path out of the version", http.MethodGet, "../other/index.html", claim, false, http.StatusNotFound},
		{"a hidden file", http.MethodGet, ".git/config", claim, false, http.StatusNotFound},
		{"a project no computer holds", http.MethodGet, "", Claim{Workspace: "ws1", Project: "p9", Name: "x", Version: 1}, false, http.StatusNotFound},
		{"a project on its way to its computer", http.MethodGet, "", claim, true, http.StatusServiceUnavailable},
	} {
		h := &fakeHomes{moving: c.moving}
		s := newService(h, "")
		rec := httptest.NewRecorder()
		s.Serve(rec, httptest.NewRequest(c.method, "/c/tok/"+c.path, nil), c.claim, "tok", c.path)
		if rec.Code != c.code || h.passed != nil {
			t.Errorf("%s: %d (passed %v), want %d", c.name, rec.Code, h.passed != nil, c.code)
		}
	}
}

func tarOf(t *testing.T, files ...artifact.File) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := artifact.WriteTar(&b, files); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestIntakeRefusesAConnectorValueNamingTheFileAndLine(t *testing.T) {
	t.Parallel()
	value := []byte("supersecretvalue-123")
	clean := tarOf(t, artifact.File{Path: "index.md", Data: []byte("# Plan\n")})
	for _, c := range []struct {
		name   string
		body   []byte
		values func(context.Context) ([][]byte, error)
		code   int
		says   string
	}{
		{"a connector's value", tarOf(t, artifact.File{Path: "index.md", Data: []byte("# Plan\nkey " + string(value))}), nil, http.StatusUnprocessableEntity, "index.md line 2 holds the value of a connection"},
		{"a vault that does not answer", clean, func(context.Context) ([][]byte, error) { return nil, errors.New("sealed") }, http.StatusServiceUnavailable, "publish it again in a minute"},
		{"not a tar", []byte("hello"), nil, http.StatusBadRequest, "not a whole tar"},
		{"too big", make([]byte, artifact.MaxBundle+1), nil, http.StatusRequestEntityTooLarge, "16 MB"},
	} {
		values := c.values
		if values == nil {
			values = func(context.Context) ([][]byte, error) { return [][]byte{value}, nil }
		}
		s := New(Config{Workspace: "ws1"}, NewSigner(), &fakeHomes{}, values)
		passed := false
		rec := httptest.NewRecorder()
		s.Intake(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { passed = true })).ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/v1/artifacts/r1", bytes.NewReader(c.body)))
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.says) || passed {
			t.Errorf("%s: %d %q (passed %v), want %d saying %q", c.name, rec.Code, rec.Body, passed, c.code, c.says)
		}
	}

	s := New(Config{Workspace: "ws1"}, NewSigner(), &fakeHomes{}, func(context.Context) ([][]byte, error) { return [][]byte{value}, nil })
	var got []byte
	s.Intake(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got, _ = io.ReadAll(r.Body) })).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPut, "/v1/artifacts/r1", bytes.NewReader(clean)))
	if !bytes.Equal(got, clean) {
		t.Fatal("a clean publish did not reach the project's computer whole")
	}
}
