package fleet

import (
	"context"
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

func TestInstallScriptsNameThisBroker(t *testing.T) {
	t.Parallel()
	s := installs(InstallConfig{PublicURL: "https://app.example.com/", DaemonURL: "wss://daemon.example.com:8443//"})
	cases := []struct {
		name        string
		h           http.HandlerFunc
		contentType string
		want        []string
	}{
		{"sh", s.Script, "text/x-shellscript", []string{
			"#!/bin/sh\n",
			`curl -fsSL "https://app.example.com/v1/download/daemon-$os-$arch"`,
			`"$dir/daemon" pair "wss://daemon.example.com:8443" "$code"`,
		}},
		{"ps1", s.PowerShell, "text/plain; charset=utf-8", []string{
			`"https://app.example.com/v1/download/daemon-windows-$arch.exe"`,
			`& $exe pair "wss://daemon.example.com:8443" $env:SETUP_CODE`,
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
				t.Errorf("%s: the script lacks %q", c.name, want)
			}
		}
		if strings.Contains(body, "{{") || strings.Contains(body, ".com//v1") {
			t.Errorf("%s: a placeholder or a doubled slash is left in the script", c.name)
		}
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
	for name, body := range map[string]string{
		"daemon-linux-amd64":       "ELF",
		"daemon-windows-arm64.exe": "MZ",
		"release.json":             "{}",
		"release.json.sig":         "sig",
		"notes.txt":                "private",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "daemon-linux-arm64"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := installs(InstallConfig{DownloadDir: dir})

	for name, want := range map[string]string{"daemon-linux-amd64": "ELF", "daemon-windows-arm64.exe": "MZ"} {
		w := download(s, name)
		if w.Code != http.StatusOK || w.Body.String() != want || w.Header().Get("Content-Type") != "application/octet-stream" {
			t.Errorf("%s: %d %q %q", name, w.Code, w.Body.String(), w.Header().Get("Content-Type"))
		}
	}
	notFound := []string{
		"daemon-darwin-arm64", "release.json", "release.json.sig", "notes.txt", "", ".", "..",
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

// release writes a signed release into dir; an empty sig leaves the signature out.
func release(t *testing.T, dir, manifest, sig string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "release.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if sig != "" {
		if err := os.WriteFile(filepath.Join(dir, "release.json.sig"), []byte(sig), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOfferUpdateSendsTheSignedReleaseToADaemonOnAnotherVersion(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	release(t, dir, `{"version":"1.4.0","files":[]}`, "SIGNATURE")
	s := installs(InstallConfig{DownloadDir: dir})
	l := &link{}
	s.OfferUpdate(context.Background(), computers.NewMachine("m_1", "box", l), "1.3.9")
	got := l.pushed()
	if len(got) != 1 {
		t.Fatalf("%d events pushed, want 1", len(got))
	}
	u := got[0].GetDaemonUpdate()
	if string(u.GetManifest()) != `{"version":"1.4.0","files":[]}` || string(u.GetSignature()) != "SIGNATURE" {
		t.Fatalf("offered %q signed %q; the bytes must be the release tool's own", u.GetManifest(), u.GetSignature())
	}
}

func TestOfferUpdateOffersNothing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, manifest, sig, running string
		noDir                        bool
	}{
		{"the daemon runs the release", `{"version":"1.4.0"}`, "SIG", "1.4.0", false},
		{"the release has no signature", `{"version":"1.4.0"}`, "", "1.3.9", false},
		{"the manifest names no version", `{"files":[]}`, "SIG", "1.3.9", false},
		{"the manifest is not json", `{"version":"1.4`, "SIG", "1.3.9", false},
		{"the manifest is empty", ``, "SIG", "1.3.9", false},
		{"there is no downloads folder", `{"version":"1.4.0"}`, "SIG", "1.3.9", true},
	}
	for _, c := range cases {
		dir := t.TempDir()
		release(t, dir, c.manifest, c.sig)
		cfg := InstallConfig{DownloadDir: dir}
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
	installs(InstallConfig{DownloadDir: t.TempDir()}).OfferUpdate(context.Background(), computers.NewMachine("m_1", "box", l), "1.0.0")
	if n := len(l.pushed()); n != 0 {
		t.Errorf("no release at all: %d events pushed", n)
	}
}

func TestReleaseTickOffersNothingForTheReleaseItStartedWith(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	release(t, dir, `{"version":"1.4.0"}`, "SIG")
	online := computers.NewOnline()
	l := &link{}
	online.Add(computers.NewMachine("m_1", "box", l))
	s := NewInstalls(InstallConfig{DownloadDir: dir}, nil, online, quiet())
	s.ReleaseTick(context.Background())
	s.ReleaseTick(context.Background())
	if n := len(l.pushed()); n != 0 {
		t.Fatalf("%d events pushed for a release that was there at start", n)
	}
	if s.releaseAt.IsZero() {
		t.Fatal("the release was not noticed")
	}
}

func TestReleaseTickWithoutAReleaseDoesNothing(t *testing.T) {
	t.Parallel()
	s := installs(InstallConfig{DownloadDir: t.TempDir()})
	s.ReleaseTick(context.Background())
	if !s.releaseAt.IsZero() {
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
	mux.HandleFunc("GET /v1/download/{file}", installs(InstallConfig{DownloadDir: dir}).Download)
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
