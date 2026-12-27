package content

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/common/artifact"
)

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
	if "/lib/"+p == artifact.BridgePath {
		serveBridge(w, r)
		return
	}
	sum, ok := l.pins[p]
	if !ok {
		http.NotFound(w, r)
		return
	}
	f, err := l.open(r.Context(), p, sum)
	if err != nil {
		// Anyone may ask for a library, so why it failed (a path, an address of this network) is only in the log.
		slog.WarnContext(r.Context(), "a library could not be fetched", "library", p, "err", err)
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
		return os.Open(at)
	}
	if err := l.fetch(ctx, p, sum, at); err != nil {
		return nil, err
	}
	l.markChecked(p)
	return os.Open(at)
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
	f, err := os.Open(path)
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

// serveBridge answers the bridge, which is the broker's own: checked again at every load, since a new broker may
// change it.
func serveBridge(w http.ResponseWriter, r *http.Request) {
	sum := sha256.Sum256(artifact.BridgeJS)
	h := w.Header()
	h.Set("Content-Type", "text/javascript; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("ETag", `"`+hex.EncodeToString(sum[:])+`"`)
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	h.Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(artifact.BridgeJS))
}
