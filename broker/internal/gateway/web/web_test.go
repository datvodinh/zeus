package web

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// build writes a web build into a temp dir: name to content.
func build(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func get(t *testing.T, a *App, target string, header map[string]string) *http.Response {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	r.URL.Path = target
	for k, v := range header {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	res := w.Result()
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func body(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func gunzip(t *testing.T, s string) string {
	t.Helper()
	zr, err := gzip.NewReader(strings.NewReader(s))
	if err != nil {
		t.Fatalf("the body is not gzip: %v", err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var big = strings.Repeat("console.log('hello');\n", 200)

func TestServesAFileWithItsTypeAndRevalidation(t *testing.T) {
	t.Parallel()
	a := New(build(t, map[string]string{"index.html": "<html>home</html>", "site.css": "body{}"}))
	res := get(t, a, "/site.css", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if got := body(t, res); got != "body{}" {
		t.Errorf("body = %q", got)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Errorf("Content-Type = %q, want text/css", ct)
	}
	if cc := res.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", cc)
	}
}

func TestHashedAssetsAreCachedForGood(t *testing.T) {
	t.Parallel()
	a := New(build(t, map[string]string{"index.html": "home", "assets/app-abc123.js": "let a=1"}))
	res := get(t, a, "/assets/app-abc123.js", nil)
	if cc := res.Header.Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if got := body(t, res); got != "let a=1" {
		t.Errorf("body = %q", got)
	}
}

func TestUnknownPathsGetTheIndexPage(t *testing.T) {
	t.Parallel()
	a := New(build(t, map[string]string{"index.html": "<html>home</html>", "assets/x.js": "x", "secret/inner.txt": "in"}))
	for _, target := range []string{"/", "/projects/p_1/threads", "/assets", "/assets/missing.js", "/secret/", "/../../etc/passwd", "/..", "//"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			res := get(t, a, target, nil)
			if res.StatusCode != http.StatusOK {
				t.Fatalf("status = %d", res.StatusCode)
			}
			if got := body(t, res); got != "<html>home</html>" {
				t.Errorf("body = %q, want the index page", got)
			}
			if cc := res.Header.Get("Cache-Control"); cc != "no-cache" {
				t.Errorf("Cache-Control = %q: the index page is checked on each load", cc)
			}
			if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
				t.Errorf("Content-Type = %q", ct)
			}
		})
	}
}

func TestAPathNeverLeavesTheFolder(t *testing.T) {
	t.Parallel()
	root := build(t, map[string]string{"outside.txt": "private", "site/index.html": "home"})
	a := New(filepath.Join(root, "site"))
	for _, target := range []string{"/../outside.txt", "/a/../../outside.txt", "../outside.txt"} {
		res := get(t, a, target, nil)
		if got := body(t, res); got != "home" {
			t.Errorf("%s: body = %q, want the index page", target, got)
		}
	}
}

func TestNoBuildIsNotFound(t *testing.T) {
	t.Parallel()
	a := New(t.TempDir())
	for _, target := range []string{"/", "/anything.js"} {
		if res := get(t, a, target, nil); res.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", target, res.StatusCode)
		}
	}
	missing := New(filepath.Join(t.TempDir(), "never-made"))
	if res := get(t, missing, "/", nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404 for a folder that is not there", res.StatusCode)
	}
}

func TestLargeTextIsCompressedForAClientThatTakesGzip(t *testing.T) {
	t.Parallel()
	a := New(build(t, map[string]string{"index.html": "home", "assets/app.js": big}))
	res := get(t, a, "/assets/app.js", map[string]string{"Accept-Encoding": "br, gzip"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if ce := res.Header.Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", ce)
	}
	if v := res.Header.Get("Vary"); v != "Accept-Encoding" {
		t.Errorf("Vary = %q", v)
	}
	raw := body(t, res)
	if len(raw) >= len(big) {
		t.Errorf("compressed body is %d bytes, the file is %d", len(raw), len(big))
	}
	if got := gunzip(t, raw); got != big {
		t.Error("the compressed body does not unpack to the file")
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestCompressionIsLeftOutWhenItDoesNotApply(t *testing.T) {
	t.Parallel()
	noise := make([]byte, 4096)
	_, _ = rand.Read(noise)
	a := New(build(t, map[string]string{
		"index.html": "home", "big.js": big, "small.js": "let a=1", "photo.png": big, "noise.js": string(noise),
	}))
	gz := map[string]string{"Accept-Encoding": "gzip"}
	cases := []struct {
		name, target string
		header       map[string]string
		want         string
		vary         bool
		status       int
	}{
		{"the client takes no encoding", "/big.js", nil, big, true, http.StatusOK},
		{"the client refuses gzip", "/big.js", map[string]string{"Accept-Encoding": "gzip;q=0, identity"}, big, true, http.StatusOK},
		{"the client takes only another encoding", "/big.js", map[string]string{"Accept-Encoding": "br"}, big, true, http.StatusOK},
		{"a file under the smallest size", "/small.js", gz, "let a=1", false, http.StatusOK},
		{"a format that is compressed already", "/photo.png", gz, big, false, http.StatusOK},
		{"a file gzip does not make smaller", "/noise.js", gz, string(noise), true, http.StatusOK},
		{"a range of the file", "/big.js", map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-9"}, big[:10], true, http.StatusPartialContent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res := get(t, a, c.target, c.header)
			if res.StatusCode != c.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, c.status)
			}
			if ce := res.Header.Get("Content-Encoding"); ce != "" {
				t.Errorf("Content-Encoding = %q, want none", ce)
			}
			if got := body(t, res); got != c.want {
				t.Errorf("body is %d bytes, want the %d of the file", len(got), len(c.want))
			}
			if got := res.Header.Get("Vary") != ""; got != c.vary {
				t.Errorf("Vary set = %v, want %v", got, c.vary)
			}
		})
	}
}

func TestACompressedFileFollowsTheFileOnDisk(t *testing.T) {
	t.Parallel()
	dir := build(t, map[string]string{"index.html": "home", "app.js": big})
	a := New(dir)
	gz := map[string]string{"Accept-Encoding": "gzip"}
	if got := gunzip(t, body(t, get(t, a, "/app.js", gz))); got != big {
		t.Fatal("first answer is not the file")
	}
	next := strings.Repeat("export const v = 2;\n", 300)
	p := filepath.Join(dir, "app.js")
	if err := os.WriteFile(p, []byte(next), 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(p, later, later); err != nil {
		t.Fatal(err)
	}
	if got := gunzip(t, body(t, get(t, a, "/app.js", gz))); got != next {
		t.Error("the answer is still the old file after it changed on disk")
	}
}

func TestAnUnchangedFileIsNotSentAgain(t *testing.T) {
	t.Parallel()
	a := New(build(t, map[string]string{"index.html": "home", "app.js": big}))
	first := get(t, a, "/app.js", nil)
	lm := first.Header.Get("Last-Modified")
	if lm == "" {
		t.Fatal("no Last-Modified")
	}
	for _, h := range []map[string]string{{"If-Modified-Since": lm}, {"If-Modified-Since": lm, "Accept-Encoding": "gzip"}} {
		res := get(t, a, "/app.js", h)
		if res.StatusCode != http.StatusNotModified {
			t.Errorf("status = %d, want 304", res.StatusCode)
		}
		if b := body(t, res); b != "" {
			t.Errorf("a 304 carried %d bytes", len(b))
		}
	}
}

func TestHeadCarriesNoBody(t *testing.T) {
	t.Parallel()
	a := New(build(t, map[string]string{"index.html": "<html>home</html>"}))
	r := httptest.NewRequest(http.MethodHead, "/", http.NoBody)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != http.StatusOK || w.Body.Len() != 0 {
		t.Errorf("status = %d with %d bytes, want 200 and none", w.Code, w.Body.Len())
	}
	if cl := w.Header().Get("Content-Length"); cl != "17" {
		t.Errorf("Content-Length = %q, want 17", cl)
	}
}

func TestAcceptsGzip(t *testing.T) {
	t.Parallel()
	cases := []struct {
		accept, rng string
		want        bool
	}{
		{"gzip", "", true},
		{"GZIP", "", true},
		{"deflate, gzip;q=0.5", "", true},
		{" br ,  gzip ", "", true},
		{"gzip; q=0", "", false},
		{"gzip;q=0", "", false},
		{"", "", false},
		{"br, deflate", "", false},
		{"x-gzip", "", false},
		{"gzip", "bytes=0-1", false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		if c.accept != "" {
			r.Header.Set("Accept-Encoding", c.accept)
		}
		if c.rng != "" {
			r.Header.Set("Range", c.rng)
		}
		if got := acceptsGzip(r); got != c.want {
			t.Errorf("acceptsGzip(%q, range %q) = %v, want %v", c.accept, c.rng, got, c.want)
		}
	}
}

func TestPackAnswersFromMemoryUntilTheFileChanges(t *testing.T) {
	t.Parallel()
	dir := build(t, map[string]string{"app.js": big})
	p := filepath.Join(dir, "app.js")
	a := New(dir)
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	first, ok := a.pack(p, st)
	if !ok {
		t.Fatal("a repetitive file did not compress")
	}
	// Gone from disk: the same stat still answers, from memory.
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	again, ok := a.pack(p, st)
	if !ok || !bytes.Equal(first, again) {
		t.Error("the second answer did not come from memory")
	}
	if _, ok := a.pack(filepath.Join(dir, "never.js"), st); ok {
		t.Error("a file that cannot be read was packed")
	}
}
