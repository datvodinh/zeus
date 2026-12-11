package fleet

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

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

func TestInstallScriptsNameThisBroker(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	signFolder(t, dir, releaseKey, "1.4.0", map[string]string{"daemon-linux-amd64": "ELF", "daemon-windows-amd64.exe": "MZ"})
	s := installs(InstallConfig{PublicURL: "https://app.example.com/", DaemonURL: "wss://daemon.example.com:8443//", DownloadDir: dir, ReleaseKey: releasePub})
	cases := []struct {
		name        string
		h           http.HandlerFunc
		contentType string
		want        []string
	}{
		{"sh", s.Script, "text/x-shellscript", []string{
			"#!/bin/sh\n",
			"  linux-amd64) sum=" + sum([]byte("ELF")) + " ;;\n",
			`curl -fsSL "https://app.example.com/v1/download/daemon-$os-$arch"`,
			`if [ "${got%% *}" != "$sum" ]; then`,
			mismatchSigned,
			`"$dir/daemon" pair "wss://daemon.example.com:8443" "$code"`,
			`DAEMON_SERVICE="$svc" "$dir/daemon" setup -install-url "https://app.example.com" || true`,
		}},
		{"ps1", s.PowerShell, "text/plain; charset=utf-8", []string{
			"$sums = @{ 'amd64' = '" + sum([]byte("MZ")) + "'; }",
			`"https://app.example.com/v1/download/daemon-windows-$arch.exe"`,
			"Get-FileHash -Algorithm SHA256",
			mismatchSigned,
			`& $exe pair "wss://daemon.example.com:8443" $env:SETUP_CODE`,
			`& $exe setup -install-url 'https://app.example.com'`,
		}},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		c.h(w, httptest.NewRequest(http.MethodGet, "/v1/install", nil))
		body := w.Body.String()
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != c.contentType {
			t.Errorf("%s: %d %q", c.name, w.Code, w.Header().Get("Content-Type"))
		}
		for _, want := range c.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: the script lacks %q:\n%s", c.name, want, body)
			}
		}
		if strings.Contains(body, "{{") || strings.Contains(body, ".com//v1") || strings.Contains(body, unsignedNote) {
			t.Errorf("%s: a placeholder, a doubled slash or the unsigned note is in the script", c.name)
		}
	}
	// The check comes before anything is made executable, moved or run.
	sh, ps1 := script(s.Script), script(s.PowerShell)
	if i, j := strings.Index(sh, mismatchSigned), strings.Index(sh, "chmod"); i < 0 || j < i {
		t.Errorf("sh checks after chmod:\n%s", sh)
	}
	if i, j := strings.Index(ps1, "Get-FileHash"), strings.Index(ps1, "Stop-Process"); i < 0 || j < i {
		t.Errorf("ps1 stops the running daemon before the check:\n%s", ps1)
	}
}

func TestPairCommandsCarryTheCode(t *testing.T) {
	t.Parallel()
	unix, win := installs(InstallConfig{PublicURL: "https://app.example.com/"}).PairCommands("K7QX-9MPA#abc")
	if unix != "curl -fsSL https://app.example.com/v1/install.sh | sh -s -- K7QX-9MPA#abc" {
		t.Errorf("unix: %s", unix)
	}
	if win != "$env:SETUP_CODE='K7QX-9MPA#abc'; irm https://app.example.com/v1/install.ps1 | iex" {
		t.Errorf("windows: %s", win)
	}
}

func download(s *Installs, file string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/v1/download/x", nil)
	r.SetPathValue("file", file)
	s.Download(w, r)
	return w
}

func TestDownloadServesOnlyDaemonBinariesFromItsFolder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dir := filepath.Join(root, "downloads")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := signFolder(t, dir, releaseKey, "1.4.0", map[string]string{"daemon-linux-amd64": "ELF", "daemon-windows-arm64.exe": "MZ"})
	for name, body := range map[string]string{"notes.txt": "private", "daemon-darwin-arm64": "not in the release"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "daemon-linux-arm64"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := installs(InstallConfig{DownloadDir: dir, ReleaseKey: releasePub})

	for name, want := range map[string]string{"daemon-linux-amd64": "ELF", "daemon-windows-arm64.exe": "MZ", "release.json": string(manifest)} {
		w := download(s, name)
		if w.Code != http.StatusOK || w.Body.String() != want || w.Header().Get("Content-Type") != "application/octet-stream" {
			t.Errorf("%s: %d %q %q", name, w.Code, w.Body.String(), w.Header().Get("Content-Type"))
		}
	}
	notFound := []string{
		"daemon-darwin-arm64", "notes.txt", "", ".", "..",
		"../daemon-linux-arm64", "daemon-linux-amd64/../notes.txt", "daemon-linux-amd64\x00.txt",
		"DAEMON-linux-amd64", "daemon-linux-amd64.sh", "daemon-linux", "daemon--amd64", "daemon-linux-amd64.exe.exe",
		"/etc/passwd", strings.Repeat("daemon-a-b", 10_000),
	}
	for _, name := range notFound {
		if w := download(s, name); w.Code != http.StatusNotFound {
			t.Errorf("%q: %d %q, want 404", name, w.Code, w.Body.String())
		}
	}
}

func TestDownloadWithoutAFolderIsNotFound(t *testing.T) {
	t.Parallel()
	if w := download(installs(InstallConfig{}), "daemon-linux-amd64"); w.Code != http.StatusNotFound {
		t.Fatalf("status %d", w.Code)
	}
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

func TestReleaseTickOffersNothingForTheReleaseItStartedWith(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	signFolder(t, dir, releaseKey, "1.4.0", map[string]string{"daemon-linux-amd64": "ELF"})
	online := computers.NewOnline()
	l := &link{}
	online.Add(computers.NewMachine("m_1", "box", l))
	s := NewInstalls(InstallConfig{DownloadDir: dir, ReleaseKey: releasePub}, nil, online, quiet())
	s.ReleaseTick(context.Background())
	s.ReleaseTick(context.Background())
	if n := len(l.pushed()); n != 0 {
		t.Fatalf("%d events pushed for a release that was there at start", n)
	}
	if s.offered == "" {
		t.Fatal("the release was not noticed")
	}
}

func TestReleaseTickWithoutAReleaseDoesNothing(t *testing.T) {
	t.Parallel()
	s := installs(InstallConfig{DownloadDir: t.TempDir(), ReleaseKey: releasePub, Unsigned: true})
	s.ReleaseTick(context.Background())
	if s.offered != "" {
		t.Fatal("a release was noticed where there is none")
	}
}

func TestDownloadedBytesAreTheFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	body := strings.Repeat("\x00\xffbinary", 4096)
	if err := os.WriteFile(filepath.Join(dir, "daemon-linux-arm64"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/download/{file}", installs(InstallConfig{DownloadDir: dir, Unsigned: true}).Download)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/download/daemon-linux-arm64", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	got, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || string(got) != body {
		t.Fatalf("status %d, %d bytes, want %d", res.StatusCode, len(got), len(body))
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/download/..%2Fsecret", nil)
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res2.Body.Close() }()
	if res2.StatusCode != http.StatusNotFound {
		t.Fatalf("a path out of the folder answered %d", res2.StatusCode)
	}
}
