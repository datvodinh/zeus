package github

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// call is one request the fake GitHub got.
type call struct {
	Method, Path, Auth string
	Header             http.Header
	Body               map[string]any
}

// fakeHub is a GitHub API on loopback: answers come from routes keyed "METHOD /path?query", in the order given
// when a key has several, the last one repeating.
type fakeHub struct {
	t   *testing.T
	srv *httptest.Server

	mu     sync.Mutex
	routes map[string][]answer
	calls  []call
}

type answer struct {
	status int
	body   string
}

func newHub(t *testing.T) *fakeHub {
	t.Helper()
	h := &fakeHub{t: t, routes: map[string][]answer{}}
	h.srv = httptest.NewServer(http.HandlerFunc(h.serve))
	t.Cleanup(h.srv.Close)
	return h
}

// on adds an answer for a route.
func (h *fakeHub) on(route string, status int, body string) *fakeHub {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.routes[route] = append(h.routes[route], answer{status, body})
	return h
}

func (h *fakeHub) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	c := call{Method: r.Method, Path: r.URL.RequestURI(), Auth: r.Header.Get("Authorization"), Header: r.Header.Clone()}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &c.Body)
	}
	key := r.Method + " " + r.URL.RequestURI()
	h.mu.Lock()
	h.calls = append(h.calls, c)
	as := h.routes[key]
	var a answer
	switch {
	case len(as) == 0:
		a = answer{http.StatusNotFound, `{"message":"Not Found"}`}
	case len(as) == 1:
		a = as[0]
	default:
		a = as[0]
		h.routes[key] = as[1:]
	}
	h.mu.Unlock()
	w.WriteHeader(a.status)
	_, _ = io.WriteString(w, a.body)
}

// seen are the requests so far as "METHOD /path".
func (h *fakeHub) seen() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, 0, len(h.calls))
	for _, c := range h.calls {
		out = append(out, c.Method+" "+c.Path)
	}
	return out
}

// count is how many requests went to a route.
func (h *fakeHub) count(route string) int {
	n := 0
	for _, s := range h.seen() {
		if s == route {
			n++
		}
	}
	return n
}

// last is the latest request to a route.
func (h *fakeHub) last(route string) call {
	h.t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range slices.Backward(h.calls) {
		if c.Method+" "+c.Path == route {
			return c
		}
	}
	h.t.Fatalf("no request to %s; got %v", route, h.calls)
	return call{}
}

func (h *fakeHub) repo() *Repo { return On(h.srv.URL+"/", "acme/api", "tok") }

var (
	keyOnce sync.Once
	keyPEM  []byte
)

// keyFile is an RSA private key in a file, as GitHub gives an App.
func keyFile(t *testing.T) string {
	t.Helper()
	keyOnce.Do(func() {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			panic(err)
		}
		keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
	})
	p := filepath.Join(t.TempDir(), "app.pem")
	if err := os.WriteFile(p, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// app is an App with a real key whose API is the fake.
func (h *fakeHub) app() *App {
	h.t.Helper()
	a, err := Load("4242", keyFile(h.t), h.srv.URL+"/", "https://git.example.com/")
	if err != nil {
		h.t.Fatal(err)
	}
	return a
}

func mustContain(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error is %v, want one saying %q", err, want)
	}
}
