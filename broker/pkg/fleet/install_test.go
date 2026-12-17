package fleet

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

func installs(cfg InstallConfig) *Installs {
	return NewInstalls(cfg, nil, computers.NewOnline(), quiet())
}

// link records what was pushed to a computer and whether it was closed.
type link struct {
	mu     sync.Mutex
	events []*pb.Event
	closed string
}

func (l *link) Push(_ context.Context, ev *pb.Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, ev)
	return nil
}

func (l *link) Close(reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = reason
}

func (l *link) pushed() []*pb.Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]*pb.Event(nil), l.events...)
}

func script(h http.HandlerFunc) string {
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodGet, "/v1/install", nil))
	return w.Body.String()
}

func download(s *Installs, file string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/v1/download/x", nil)
	r.SetPathValue("file", file)
	s.Download(w, r)
	return w
}

func TestOfferUpdateSendsTheSignedReleaseToADaemonOnAnotherVersion(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	manifest := signFolder(t, dir, releaseKey, "1.4.0", map[string]string{"daemon-linux-amd64": "ELF"})
	sig, _ := os.ReadFile(filepath.Join(dir, "release.json.sig"))
	s := installs(InstallConfig{DownloadDir: dir, ReleaseKey: releasePub})
	l := &link{}
	s.OfferUpdate(context.Background(), computers.NewMachine("m_1", "box", l), "1.3.9")
	got := l.pushed()
	if len(got) != 1 {
		t.Fatalf("%d events pushed, want 1", len(got))
	}
	u := got[0].GetDaemonUpdate()
	if !bytes.Equal(u.GetManifest(), manifest) || !bytes.Equal(u.GetSignature(), sig) {
		t.Fatalf("offered %q signed %q; the bytes must be the release tool's own", u.GetManifest(), u.GetSignature())
	}
}

func TestOfferUpdateOffersNothing(t *testing.T) {
	t.Parallel()
	bins := map[string]string{"daemon-linux-amd64": "ELF"}
	cases := []struct {
		name, running string
		setup         func(t *testing.T, dir string)
		noDir         bool
	}{
		{"the daemon runs the release", "1.4.0", func(t *testing.T, dir string) { signFolder(t, dir, releaseKey, "1.4.0", bins) }, false},
		{"the release has no signature", "1.3.9", func(t *testing.T, dir string) {
			signFolder(t, dir, releaseKey, "1.4.0", bins)
			_ = os.Remove(filepath.Join(dir, "release.json.sig"))
		}, false},
		{"the manifest names no version", "1.3.9", func(t *testing.T, dir string) { signFolder(t, dir, releaseKey, "", bins) }, false},
		{"the manifest is not json", "1.3.9", func(_ *testing.T, dir string) {
			_ = os.WriteFile(filepath.Join(dir, "release.json"), []byte(`{"version":"1.4`), 0o600)
			_ = os.WriteFile(filepath.Join(dir, "release.json.sig"), []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(releaseKey, []byte(`{"version":"1.4`)))), 0o600)
		}, false},
		{"another key signed it", "1.3.9", func(t *testing.T, dir string) { signFolder(t, dir, otherKey, "1.4.0", bins) }, false},
		{"there is no downloads folder", "1.3.9", func(t *testing.T, dir string) { signFolder(t, dir, releaseKey, "1.4.0", bins) }, true},
	}
	for _, c := range cases {
		dir := t.TempDir()
		c.setup(t, dir)
		cfg := InstallConfig{DownloadDir: dir, ReleaseKey: releasePub, Unsigned: true}
		if c.noDir {
			cfg.DownloadDir = ""
		}
		l := &link{}
		installs(cfg).OfferUpdate(context.Background(), computers.NewMachine("m_1", "box", l), c.running)
		if n := len(l.pushed()); n != 0 {
			t.Errorf("%s: %d events pushed", c.name, n)
		}
	}
	l := &link{}
	installs(InstallConfig{DownloadDir: t.TempDir(), ReleaseKey: releasePub}).OfferUpdate(context.Background(), computers.NewMachine("m_1", "box", l), "1.0.0")
	if n := len(l.pushed()); n != 0 {
		t.Errorf("no release at all: %d events pushed", n)
	}
}
