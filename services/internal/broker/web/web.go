// Package web serves the built web app: compressed once and kept in memory, with the hashed build files cached by
// the browser for good and everything else checked on each load.
package web

import (
	"bytes"
	"compress/gzip"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// compressible are the text formats of a web build. Pictures, video and fonts are compressed already.
var compressible = map[string]bool{
	".html": true, ".js": true, ".mjs": true, ".css": true, ".wasm": true, ".json": true, ".svg": true,
	".map": true, ".txt": true, ".webmanifest": true, ".xml": true, ".ico": true,
}

// smallest is the size under which compressing saves nothing worth a header.
const smallest = 1024

// App serves one folder as a single-page app.
type App struct {
	dir string
	mu  sync.Mutex
	gz  map[string]packed
}

// packed is one file compressed, valid while the file on disk is the one it was made from.
type packed struct {
	mod  time.Time
	size int64
	body []byte
}

// New serves the web build in dir.
func New(dir string) *App { return &App{dir: dir, gz: map[string]packed{}} }

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rel := path.Clean("/" + r.URL.Path)
	file := filepath.Join(a.dir, filepath.FromSlash(rel))
	st, err := os.Stat(file)
	if err != nil || st.IsDir() {
		// Single-page app: unknown paths get index.html.
		rel = "/index.html"
		file = filepath.Join(a.dir, "index.html")
		if st, err = os.Stat(file); err != nil {
			http.NotFound(w, r)
			return
		}
	}
	h := w.Header()
	if strings.HasPrefix(rel, "/assets/") {
		// The build names these files by their content hash, so a name never changes what it holds.
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "no-cache")
	}
	ext := strings.ToLower(filepath.Ext(file))
	if ct := mime.TypeByExtension(ext); ct != "" {
		h.Set("Content-Type", ct)
	}
	if compressible[ext] && st.Size() >= smallest {
		h.Add("Vary", "Accept-Encoding")
		if acceptsGzip(r) {
			if body, ok := a.pack(file, st); ok {
				h.Set("Content-Encoding", "gzip")
				http.ServeContent(w, r, "", st.ModTime(), bytes.NewReader(body))
				return
			}
		}
	}
	f, err := os.Open(file)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	http.ServeContent(w, r, "", st.ModTime(), f)
}

func acceptsGzip(r *http.Request) bool {
	if r.Header.Get("Range") != "" {
		return false
	}
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, q, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(name), "gzip") && strings.TrimSpace(q) != "q=0" {
			return true
		}
	}
	return false
}

// pack returns the file compressed, from memory when the file has not changed since. False when compressing does
// not make it smaller.
func (a *App) pack(file string, st os.FileInfo) ([]byte, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if p, ok := a.gz[file]; ok && p.mod.Equal(st.ModTime()) && p.size == st.Size() {
		return p.body, p.body != nil
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, false
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	_, _ = zw.Write(raw)
	_ = zw.Close()
	p := packed{mod: st.ModTime(), size: st.Size()}
	if buf.Len() < len(raw) {
		p.body = buf.Bytes()
	}
	a.gz[file] = p
	return p.body, p.body != nil
}
