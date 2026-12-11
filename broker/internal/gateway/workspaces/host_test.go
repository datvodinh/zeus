package workspaces

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestReadOrCreateKeepsTheFirstTokenWritten(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "owner-setup-token")
	got, err := readOrCreate(path, "first-token")
	if err != nil || got != "first-token" {
		t.Fatalf("first call = %q, %v", got, err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "first-token\n" {
		t.Fatalf("file = %q, %v", raw, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, %v: only the broker's user may read the setup token", info.Mode().Perm(), err)
	}
	if got, err := readOrCreate(path, "second-token"); err != nil || got != "first-token" {
		t.Fatalf("second call = %q, %v; want the token already there", got, err)
	}
}

func TestReadOrCreateTrimsWhatAnEditorLeftAroundTheToken(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte("  by-hand \r\n\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got, err := readOrCreate(path, "fresh"); err != nil || got != "by-hand" {
		t.Fatalf("token = %q, %v", got, err)
	}
}

func TestReadOrCreateFailsWhereItCannotWrite(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "no-such-folder", "token")
	if got, err := readOrCreate(path, "fresh"); err == nil {
		t.Fatalf("token = %q with nowhere to keep it, want an error", got)
	}
}

func TestSetupHashIsTheSHA256OfTheToken(t *testing.T) {
	t.Parallel()
	want := sha256.Sum256([]byte("tok"))
	if got := setupHash("tok"); !bytes.Equal(got, want[:]) {
		t.Fatalf("hash = %x, want %x", got, want)
	}
	if bytes.Equal(setupHash("tok"), setupHash("tok ")) {
		t.Fatal("two tokens share a hash")
	}
}

func TestSetupLinkPutsTheTokenInTheFragment(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"https://app.example":       "https://app.example/#setup=tok",
		"https://app.example/":      "https://app.example/#setup=tok",
		"https://app.example///":    "https://app.example/#setup=tok",
		"http://localhost:8080/sub": "http://localhost:8080/sub/#setup=tok",
	} {
		if got := setupLink(in, "tok"); got != want {
			t.Errorf("setupLink(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSecurityHeadersAreOnEveryAnswer(t *testing.T) {
	t.Parallel()
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	rec := httptest.NewRecorder()
	securityHeaders(inner).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", http.NoBody))
	if rec.Code != http.StatusTeapot {
		t.Fatalf("status = %d, want the handler's own", rec.Code)
	}
	for k, want := range map[string]string{"X-Content-Type-Options": "nosniff", "Referrer-Policy": "same-origin", "X-Frame-Options": "DENY"} {
		if got := rec.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestServeTreatsAClosedServerAsACleanEnd(t *testing.T) {
	t.Parallel()
	broken := errors.New("address already in use")
	if err := serve(nil, func() error { return nil }); err != nil {
		t.Fatalf("nil became %v", err)
	}
	if err := serve(nil, func() error { return http.ErrServerClosed }); err != nil {
		t.Fatalf("a closed server became %v", err)
	}
	if err := serve(nil, func() error { return broken }); !errors.Is(err, broken) {
		t.Fatalf("err = %v, want the listener's own", err)
	}
}

func TestMetricsAreOffByDefault(t *testing.T) {
	t.Parallel()
	if srv := (&Host{}).metricsServer(); srv != nil {
		t.Fatalf("a metrics listener on %q with no -metrics", srv.Addr)
	}
	h := &Host{}
	h.cfg.MetricsAddr = "127.0.0.1:9090"
	if srv := h.metricsServer(); srv == nil || srv.Addr != "127.0.0.1:9090" {
		t.Fatal("no metrics listener with -metrics")
	}
}
