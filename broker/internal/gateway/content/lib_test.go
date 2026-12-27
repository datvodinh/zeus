package content

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"example.com/app/shared/common/artifact"
)

func pin(b string) string { s := sha256.Sum256([]byte(b)); return hex.EncodeToString(s[:]) }

// source is the CDN: it answers each path with its body, counting the fetches.
func source(t *testing.T, bodies map[string]string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		b, ok := bodies[r.URL.Path[1:]]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(b))
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func libGet(l *Lib, p string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "/lib/"+p, nil)
	r.SetPathValue("path", p)
	rec := httptest.NewRecorder()
	l.ServeHTTP(rec, r)
	return rec
}

// T2.7: a pinned file is fetched once, kept, and served to any page's origin for a year.
func TestLibServesAPinnedFileFetchedOnce(t *testing.T) {
	t.Parallel()
	srv, fetches := source(t, map[string]string{"x@1/x.js": "window.x=1"})
	dir := t.TempDir()
	l := NewLib(dir, srv.URL, map[string]string{"x@1/x.js": pin("window.x=1")}, srv.Client())
	for range 2 {
		rec := libGet(l, "x@1/x.js")
		if rec.Code != http.StatusOK || rec.Body.String() != "window.x=1" {
			t.Fatalf("%d %q", rec.Code, rec.Body)
		}
		h := rec.Header()
		if h.Get("Content-Type") != "text/javascript; charset=utf-8" || h.Get("Access-Control-Allow-Origin") != "*" ||
			h.Get("Cache-Control") != "public, max-age=31536000, immutable" || h.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("headers %v", h)
		}
	}
	if fetches.Load() != 1 {
		t.Fatalf("fetched %d times", fetches.Load())
	}
	again := NewLib(dir, srv.URL, map[string]string{"x@1/x.js": pin("window.x=1")}, srv.Client())
	if rec := libGet(again, "x@1/x.js"); rec.Code != http.StatusOK || fetches.Load() != 1 {
		t.Fatalf("a broker that restarted fetched it again: %d, %d", rec.Code, fetches.Load())
	}
}

// T2.7: bytes that are not the pinned ones are never kept or served, and only pinned paths are answered.
func TestLibRefusesWhatIsNotPinned(t *testing.T) {
	t.Parallel()
	srv, _ := source(t, map[string]string{"x@1/x.js": "changed upstream", "y@1/y.js": "y"})
	dir := t.TempDir()
	l := NewLib(dir, srv.URL, map[string]string{"x@1/x.js": pin("window.x=1")}, srv.Client())
	if rec := libGet(l, "x@1/x.js"); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("served bytes that are not the pinned ones: %d %q", rec.Code, rec.Body)
	}
	if _, err := os.Stat(filepath.Join(dir, "x@1", "x.js")); err == nil {
		t.Fatal("kept bytes that are not the pinned ones")
	}
	for _, p := range []string{"y@1/y.js", "x@1/../x@1/x.js", "x@1/x.js.map", ""} {
		if rec := libGet(l, p); rec.Code != http.StatusNotFound {
			t.Errorf("%q: %d", p, rec.Code)
		}
	}
	srv.Close()
	if rec := libGet(l, "x@1/x.js"); rec.Code != http.StatusServiceUnavailable || strings.Contains(rec.Body.String(), srv.URL) || strings.Contains(rec.Body.String(), "dial") {
		t.Fatalf("a source that does not answer, told to anyone: %d %q", rec.Code, rec.Body)
	}
}

// Every pinned path names a package, a version and a file, and every hash is a SHA-256.
func TestThePinnedListIsWellFormed(t *testing.T) {
	t.Parallel()
	for p, sum := range artifact.Libraries {
		if b, err := hex.DecodeString(sum); err != nil || len(b) != sha256.Size {
			t.Errorf("%s: %q is not a SHA-256", p, sum)
		}
		if filepath.Clean(p) != p || filepath.IsAbs(p) || len(filepath.SplitList(p)) != 1 {
			t.Errorf("%s is not a clean path", p)
		}
	}
}
