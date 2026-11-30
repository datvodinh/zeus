// Package webapp checks how the broker serves the built web app.
package webapp

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"io"
	"net/http"
	"os"
	"path/filepath"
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

// The web app's text files travel compressed, the build's hashed files are cached for good, and the page itself
// is checked on every load so a new build shows at once.
func TestWebAppIsCompressedAndCached(t *testing.T) {
	web := t.TempDir()
	script := []byte(strings.Repeat("export const greeting = 'hello from the app';\n", 2000))
	picture := make([]byte, 20000)
	_, _ = rand.Read(picture)
	page := []byte("<!doctype html><title>App</title><script type=module src=/assets/index-abc123.js></script>" + strings.Repeat("<!-- pad -->", 200))
	write := func(name string, b []byte) {
		p := filepath.Join(web, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", page)
	write("assets/index-abc123.js", script)
	write("assets/core-abc123.wasm", script)
	write("assets/mochi-abc123.png", picture)
	b := stack.StartBroker(t, stack.Options{WebDir: web})

	// A browser that takes gzip gets the script small, and it unpacks to the file.
	res, body := get(t, b.URL+"/assets/index-abc123.js", "Accept-Encoding", "gzip, deflate, br")
	if res.Header.Get("Content-Encoding") != "gzip" || len(body) > len(script)/5 {
		t.Fatalf("script: encoding %q, %d bytes on the wire for a %d byte file", res.Header.Get("Content-Encoding"), len(body), len(script))
	}
	zr, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if plain, _ := io.ReadAll(zr); !bytes.Equal(plain, script) {
		t.Fatal("the unpacked script is not the file")
	}
	if cc := res.Header.Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Fatalf("a hashed build file should be cached for good: %q", cc)
	}
	if !strings.Contains(res.Header.Get("Vary"), "Accept-Encoding") || !strings.Contains(res.Header.Get("Content-Type"), "javascript") {
		t.Fatalf("script headers: vary %q, type %q", res.Header.Get("Vary"), res.Header.Get("Content-Type"))
	}
	if res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("the security headers are gone")
	}
	// The core is served as wasm, so the browser compiles it while it streams.
	res, body = get(t, b.URL+"/assets/core-abc123.wasm", "Accept-Encoding", "gzip")
	if res.Header.Get("Content-Type") != "application/wasm" || res.Header.Get("Content-Encoding") != "gzip" || len(body) > len(script)/5 {
		t.Fatalf("wasm: type %q, encoding %q, %d bytes", res.Header.Get("Content-Type"), res.Header.Get("Content-Encoding"), len(body))
	}
	// A client that does not take gzip, or wants a part of the file, gets the file as it is.
	for _, h := range [][]string{nil, {"Accept-Encoding", "identity"}, {"Accept-Encoding", "gzip;q=0"}} {
		res, body = get(t, b.URL+"/assets/index-abc123.js", h...)
		if res.Header.Get("Content-Encoding") != "" || !bytes.Equal(body, script) {
			t.Fatalf("plain request %v: encoding %q, %d bytes", h, res.Header.Get("Content-Encoding"), len(body))
		}
	}
	res, body = get(t, b.URL+"/assets/index-abc123.js", "Accept-Encoding", "gzip", "Range", "bytes=0-9")
	if res.StatusCode != http.StatusPartialContent || res.Header.Get("Content-Encoding") != "" || !bytes.Equal(body, script[:10]) {
		t.Fatalf("range: status %d, encoding %q, body %q", res.StatusCode, res.Header.Get("Content-Encoding"), body)
	}
	// A picture is compressed already: it goes as it is, still cached.
	res, body = get(t, b.URL+"/assets/mochi-abc123.png", "Accept-Encoding", "gzip")
	if res.Header.Get("Content-Encoding") != "" || !bytes.Equal(body, picture) || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("picture: encoding %q, cache %q, %d bytes", res.Header.Get("Content-Encoding"), res.Header.Get("Cache-Control"), len(body))
	}
	// The page, and any app path that falls back to it, is compressed and checked on every load.
	for _, path := range []string{"/", "/index.html", "/projects/p_1/threads/th_1"} {
		res, body = get(t, b.URL+path, "Accept-Encoding", "gzip")
		if res.StatusCode != http.StatusOK || res.Header.Get("Cache-Control") != "no-cache" || res.Header.Get("Content-Encoding") != "gzip" || !strings.Contains(res.Header.Get("Content-Type"), "text/html") {
			t.Fatalf("%s: status %d, cache %q, encoding %q, type %q", path, res.StatusCode, res.Header.Get("Cache-Control"), res.Header.Get("Content-Encoding"), res.Header.Get("Content-Type"))
		}
		zr, _ := gzip.NewReader(bytes.NewReader(body))
		if plain, _ := io.ReadAll(zr); !bytes.Equal(plain, page) {
			t.Fatalf("%s did not unpack to the page", path)
		}
		since := res.Header.Get("Last-Modified")
		if res, _ = get(t, b.URL+path, "Accept-Encoding", "gzip", "If-Modified-Since", since); res.StatusCode != http.StatusNotModified {
			t.Fatalf("%s: an unchanged page should answer 304, got %d", path, res.StatusCode)
		}
	}
	// A new build under the same name (the page) shows at once.
	fresh := []byte("<!doctype html><title>New</title>" + strings.Repeat("<!-- new -->", 200))
	write("index.html", fresh)
	_, body = get(t, b.URL+"/", "Accept-Encoding", "gzip")
	zr, _ = gzip.NewReader(bytes.NewReader(body))
	if plain, _ := io.ReadAll(zr); !bytes.Equal(plain, fresh) {
		t.Fatal("the old page is still served after a new build")
	}
}
