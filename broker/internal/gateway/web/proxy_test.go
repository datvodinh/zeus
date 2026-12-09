package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// upstream is a web server that remembers the last request it got.
func upstream(t *testing.T, answer http.HandlerFunc) (*httptest.Server, *http.Request) {
	t.Helper()
	seen := &http.Request{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = *r.Clone(r.Context())
		answer(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, seen
}

func body(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func proxied(t *testing.T, rawURL string) http.Handler {
	t.Helper()
	p, err := Proxy(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func ask(t *testing.T, h http.Handler, target string, header map[string]string) *http.Response {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, target, http.NoBody)
	r.Host = "app.example.com"
	for k, v := range header {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	res := w.Result()
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func TestProxyPassesThePathAndTheAnswer(t *testing.T) {
	t.Parallel()
	srv, seen := upstream(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		_, _ = w.Write([]byte("export {}"))
	})
	res := ask(t, proxied(t, srv.URL), "/assets/index-abc123.js?v=1", map[string]string{"Accept-Encoding": "gzip"})
	if res.StatusCode != http.StatusOK || body(t, res) != "export {}" {
		t.Fatalf("status %d", res.StatusCode)
	}
	if res.Header.Get("Content-Type") != "text/javascript" || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("the web server's headers are gone: %v", res.Header)
	}
	if seen.URL.Path != "/assets/index-abc123.js" || seen.URL.RawQuery != "v=1" {
		t.Errorf("the web server was asked for %q?%q", seen.URL.Path, seen.URL.RawQuery)
	}
	if seen.Header.Get("Accept-Encoding") != "gzip" {
		t.Errorf("Accept-Encoding = %q: the web server compresses, not the broker", seen.Header.Get("Accept-Encoding"))
	}
	if seen.Header.Get("X-Forwarded-Host") != "app.example.com" {
		t.Errorf("X-Forwarded-Host = %q", seen.Header.Get("X-Forwarded-Host"))
	}
}

func TestProxyKeepsTheSessionFromTheWebServer(t *testing.T) {
	t.Parallel()
	srv, seen := upstream(t, func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "planted"})
		w.Header().Set("X-Frame-Options", "ALLOWALL")
		_, _ = w.Write([]byte("<html></html>"))
	})
	res := ask(t, proxied(t, srv.URL), "/", map[string]string{
		"Cookie": "session=secret", "Authorization": "Bearer secret", "X-Forwarded-For": "203.0.113.9",
	})
	if seen.Header.Get("Cookie") != "" || seen.Header.Get("Authorization") != "" {
		t.Errorf("the web server got the session: cookie %q, authorization %q", seen.Header.Get("Cookie"), seen.Header.Get("Authorization"))
	}
	if strings.Contains(seen.Header.Get("X-Forwarded-For"), "203.0.113.9") {
		t.Errorf("X-Forwarded-For = %q: what the client typed went through", seen.Header.Get("X-Forwarded-For"))
	}
	if len(res.Cookies()) != 0 {
		t.Errorf("the web server set a cookie on the broker's origin: %v", res.Cookies())
	}
	if res.Header.Get("X-Frame-Options") != "" {
		t.Errorf("X-Frame-Options = %q: the broker sets the security headers, not the web server", res.Header.Get("X-Frame-Options"))
	}
}

func TestProxyShowsAPageThatReloadsWhileTheWebServerIsAway(t *testing.T) {
	t.Parallel()
	srv, _ := upstream(t, func(http.ResponseWriter, *http.Request) {})
	gone := srv.URL
	srv.Close()
	p := proxied(t, gone)

	for name, header := range map[string]map[string]string{
		"a browser":     {"Sec-Fetch-Mode": "navigate"},
		"an old client": {"Accept": "text/html,application/xhtml+xml"},
	} {
		res := ask(t, p, "/projects/p_1", header)
		page := body(t, res)
		if res.StatusCode != http.StatusServiceUnavailable || res.Header.Get("Retry-After") == "" || res.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: status %d, headers %v", name, res.StatusCode, res.Header)
		}
		if !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") || !strings.Contains(page, `http-equiv="refresh"`) {
			t.Errorf("%s did not get a page that reloads: %q", name, page)
		}
	}
	// A script or a picture is not a page: the browser must see that it failed.
	for _, header := range []map[string]string{{"Sec-Fetch-Mode": "cors", "Accept": "text/html"}, {"Accept": "*/*"}, nil} {
		res := ask(t, p, "/assets/index-abc123.js", header)
		if res.StatusCode != http.StatusBadGateway || strings.Contains(body(t, res), "<html") {
			t.Errorf("%v: status %d, want a bare 502", header, res.StatusCode)
		}
	}
}

func TestProxyRefusesAnAddressThatIsNotAWebServer(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"", "web:8080", "ftp://web", "http://", "http://web:8080/app", "http://web:8080?x=1", "://"} {
		if _, err := Proxy(raw); err == nil {
			t.Errorf("Proxy(%q) made a proxy", raw)
		}
	}
	for _, raw := range []string{"http://web:8080", "http://web:8080/", "https://web.internal"} {
		if _, err := Proxy(raw); err != nil {
			t.Errorf("Proxy(%q): %v", raw, err)
		}
	}
}
