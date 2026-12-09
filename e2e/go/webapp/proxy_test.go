// Package webapp checks how the broker serves the web app.
package webapp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/app/e2e/stack"
)

func get(t *testing.T, url string, header ...string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	// The default transport would ask for gzip and unpack it by itself; this one shows what is on the wire.
	res, err := (&http.Transport{DisableCompression: true}).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	return res, body
}

// The web app lives on a web server of its own and the broker stays the one address: pages and build files come
// through it, the session never reaches the web server, and while that server is away a page says so and loads again.
func TestWebAppComesThroughTheBrokerFromItsWebServer(t *testing.T) {
	cookies := make(chan string, 8)
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookies <- r.Header.Get("Cookie")
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Content-Type", "text/javascript")
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			_, _ = w.Write([]byte("export const from = 'the web server';"))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write([]byte("<!doctype html><title>App</title>"))
	}))
	defer web.Close()
	b := stack.StartBroker(t, stack.Options{WebURL: web.URL})

	res, body := get(t, b.URL+"/assets/index-abc123.js", "Cookie", "session=secret")
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "the web server") || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("a build file: status %d, cache %q, body %q", res.StatusCode, res.Header.Get("Cache-Control"), body)
	}
	if got := <-cookies; got != "" {
		t.Fatalf("the web server got the session cookie: %q", got)
	}
	for _, path := range []string{"/", "/projects/p_1/threads/th_1"} {
		res, body = get(t, b.URL+path, "Sec-Fetch-Mode", "navigate")
		<-cookies
		if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "<title>App</title>") || res.Header.Get("Cache-Control") != "no-cache" {
			t.Fatalf("%s: status %d, cache %q, body %q", path, res.StatusCode, res.Header.Get("Cache-Control"), body)
		}
		if res.Header.Get("X-Frame-Options") != "DENY" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s: the security headers are gone: %v", path, res.Header)
		}
	}

	web.Close()
	res, body = get(t, b.URL+"/projects/p_1", "Sec-Fetch-Mode", "navigate")
	if res.StatusCode != http.StatusServiceUnavailable || res.Header.Get("Retry-After") == "" || !strings.Contains(string(body), `http-equiv="refresh"`) {
		t.Fatalf("a page while the web server is away: status %d, retry %q, body %q", res.StatusCode, res.Header.Get("Retry-After"), body)
	}
	if res, _ = get(t, b.URL+"/assets/index-abc123.js"); res.StatusCode != http.StatusBadGateway {
		t.Fatalf("a build file while the web server is away: status %d, want 502", res.StatusCode)
	}
	// The broker itself is not touched by its web server going away.
	if res, body = get(t, b.URL+"/v1/health"); res.StatusCode != http.StatusOK || string(body) != "ok" {
		t.Fatalf("health while the web server is away: %d %q", res.StatusCode, body)
	}
}
