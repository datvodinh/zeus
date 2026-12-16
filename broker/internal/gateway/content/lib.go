package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/common/artifact"
)

// Pinned are the files a page may load besides its own, by their path under /lib/, each with the SHA-256 its bytes
// must have (docs/product/artifacts.md, Pinned libraries). A file is fetched from the source once and kept only
// when its bytes match, so a page never reaches another host and a changed file on the source is never served.
var Pinned = map[string]string{
	"chart.js@4.6.3/dist/chart.umd.min.js":            "aa7281a46b2bee72d57d87f710ff7d4e085b6c44681b0eb79556dd2513c96ea8",
	"d3@7.9.2/dist/d3.min.js":                         "912111098ea99503a6f4967361d2bbdc9dbf58cf9c678c8e27e5b02d1a07f0c1",
	"three@0.187.0/build/three.module.min.js":         "49bfc58c4097915b4fcf08ed1ee245c0da687f02d35908f38266dbd3d5324ac2",
	"three@0.187.0/build/three.core.js":               "613e370f76638fdef83926642bf256dc9615684922de1ce1f63a8583e5d78578",
	"mermaid@12.4.1/dist/mermaid.min.js":              "9b5293fd4b93ee841010d1089147c585d2a29a7f9605070d2a0d8d3c32f90820",
	"marked@18.4.2/lib/marked.umd.js":                 "ea991c98719f156fce04f95081916679f274f1e5c54ae37f33df69daf162b70e",
	"papaparse@5.7.2/papaparse.min.js":                "d2009fd09efaec312e3174c4b6c91ea9b6bf7896cab171de79794d535cb1910a",
	"@tailwindcss/browser@4.3.5/dist/index.global.js": "2d0753619d37bb4452761b874ffc6ae6429e9e051eb26f44c5ac83c7362fc7b1",
}

// DefaultLibSource is where pinned files are fetched from: the npm registry's CDN, by package, version and path.
const DefaultLibSource = "https://cdn.jsdelivr.net/npm"

const libMax = 16 << 20

// Lib serves the pinned files from the broker's data folder, fetching each the first time a page asks for it.
type Lib struct {
	dir, source string
	pins        map[string]string
	client      *http.Client
	mu          sync.Mutex
	busy        map[string]*sync.Mutex
	checked     map[string]bool
}

func NewLib(dir, source string, pins map[string]string, client *http.Client) *Lib {
	if source == "" {
		source = DefaultLibSource
	}
	if client == nil {
		client = &http.Client{Timeout: time.Minute}
	}
	return &Lib{dir: dir, source: strings.TrimRight(source, "/"), pins: pins, client: client, busy: map[string]*sync.Mutex{}, checked: map[string]bool{}}
}

// ServeHTTP answers GET /lib/{path...}: a pinned file, kept by every cache for a year since its bytes never change,
// and open to a page's opaque origin; anything else is not found, and a file the broker cannot fetch is 503.
func (l *Lib) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.PathValue("path")
	sum, ok := l.pins[p]
	if !ok {
		http.NotFound(w, r)
		return
	}
	f, err := l.open(r.Context(), p, sum)
	if err != nil {
		http.Error(w, "the library could not be fetched: try again later", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = f.Close() }()
	h := w.Header()
	h.Set("Content-Type", artifact.Mime(p))
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	h.Set("ETag", `"`+sum+`"`)
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	h.Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", time.Time{}, f)
}

// open is the kept file, checked once a run of the broker, else fetched and checked first.
func (l *Lib) open(ctx context.Context, p, sum string) (*os.File, error) {
	l.mu.Lock()
	m := l.busy[p]
	if m == nil {
		m = &sync.Mutex{}
		l.busy[p] = m
	}
	l.mu.Unlock()
	m.Lock()
	defer m.Unlock()
	at := filepath.Join(l.dir, filepath.FromSlash(p))
	if l.isChecked(p) || sumOf(at) == sum {
		l.markChecked(p)
		return os.Open(at) //nolint:gosec // a path of the pinned list, under the broker's own data folder
	}
	if err := l.fetch(ctx, p, sum, at); err != nil {
		return nil, err
	}
	l.markChecked(p)
	return os.Open(at) //nolint:gosec // as above
}

func (l *Lib) isChecked(p string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.checked[p]
}

func (l *Lib) markChecked(p string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.checked[p] = true
}

func sumOf(path string) string {
	f, err := os.Open(path) //nolint:gosec // a path of the pinned list
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// fetch gets a pinned file from the source and keeps it only when its bytes have the pinned SHA-256.
func (l *Lib) fetch(ctx context.Context, p, sum, at string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.source+"/"+p, nil)
	if err != nil {
		return err
	}
	res, err := l.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", p, res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, libMax+1))
	if err != nil {
		return err
	}
	got := sha256.Sum256(b)
	if len(b) > libMax || hex.EncodeToString(got[:]) != sum {
		return errors.New(p + ": the source's bytes are not the pinned ones")
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(at), ".lib-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), at)
}
