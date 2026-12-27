package settings

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/editor/vscode"
)

// microsoft is an update service that answers with this status once let go, and counts the installs that began.
func microsoft(t *testing.T, status *atomic.Int32, begun *atomic.Int32, letGo <-chan struct{}) string {
	t.Helper()
	var b bytes.Buffer
	if runtime.GOOS == "linux" {
		gz := gzip.NewWriter(&b)
		w := tar.NewWriter(gz)
		_ = w.WriteHeader(&tar.Header{Name: "code", Mode: 0o755, Size: 1, Typeflag: tar.TypeReg})
		_, _ = w.Write([]byte("x"))
		_, _ = w.Close(), gz.Close()
	} else {
		w := zip.NewWriter(&b)
		for _, n := range []string{"code", "code.exe"} {
			f, _ := w.Create(n)
			_, _ = f.Write([]byte("x"))
		}
		_ = w.Close()
	}
	sum := sha256.Sum256(b.Bytes())
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/archive" {
			_, _ = w.Write(b.Bytes())
			return
		}
		begun.Add(1)
		<-letGo
		w.WriteHeader(int(status.Load()))
		_ = json.NewEncoder(w).Encode(map[string]string{"url": srv.URL + "/archive", "sha256hash": hex.EncodeToString(sum[:])})
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// VS Code chosen where it is missing is installed once, is on its way without an error meanwhile, says why when it
// failed, and is tried again by choosing it anew but not by every connection.
func TestVSCodeChosenWhereItIsMissingIsInstalled(t *testing.T) {
	t.Parallel()
	var status, begun atomic.Int32
	status.Store(http.StatusServiceUnavailable)
	letGo := make(chan struct{})
	dir, told := t.TempDir(), make(chan *pb.MachineSettingsState, 20)
	own := &vscode.CLI{Dir: filepath.Join(dir, "bin"), From: microsoft(t, &status, &begun, letGo)}
	s := New(Config{
		File: filepath.Join(dir, "settings.json"), Log: slog.New(slog.DiscardHandler), VSCode: own, EditorOff: func() {},
		Has: func(string) bool { return false }, Engine: func() bool { return false },
		Report: func(_ context.Context, st *pb.MachineSettingsState) { told <- st },
	})
	hears := func(what string, is func(*pb.MachineSettingsState) bool) {
		t.Helper()
		for {
			select {
			case st := <-told:
				if is(st) {
					return
				}
			case <-time.After(10 * time.Second):
				t.Fatalf("the broker never heard %s; now %v", what, s.State())
			}
		}
	}
	if st := s.State(); !slices.Equal(st.Installs, []string{"vscode"}) || len(st.Editors) != 0 {
		t.Fatalf("before a choice: %v", st)
	}
	s.Take(t.Context(), want("code-server", 5))
	s.Take(t.Context(), want("vscode", 5))
	s.Take(t.Context(), want("vscode", 5))
	if st := s.State(); st.Applied.GetEditor() != "off" || st.Errors["editor"] != "" {
		t.Fatalf("on its way: %v", st)
	}
	close(letGo)
	hears("why it failed", func(st *pb.MachineSettingsState) bool {
		return strings.Contains(st.Errors["editor"], "could not be installed")
	})
	status.Store(http.StatusOK)
	s.Take(t.Context(), want("vscode", 5))
	if n := begun.Load(); n != 1 {
		t.Fatalf("the same choice began %d installs", n)
	}
	s.Take(t.Context(), want("off", 5))
	s.Take(t.Context(), want("vscode", 5))
	hears("that it holds", func(st *pb.MachineSettingsState) bool { return st.Applied.GetEditor() == "vscode" })
	if st := s.State(); !slices.Equal(s.Editor(), []string{own.Path(), "serve-web", "--accept-server-license-terms"}) || len(st.Installs) != 0 || st.Errors["editor"] != "" {
		t.Fatalf("runs %v, says %v", s.Editor(), st)
	}
}

// Nothing is installed that was not asked for, or where this computer's own flags say no.
func TestNothingIsInstalledUnasked(t *testing.T) {
	t.Parallel()
	var status, begun atomic.Int32
	status.Store(http.StatusOK)
	letGo := make(chan struct{})
	close(letGo)
	from := microsoft(t, &status, &begun, letGo)
	for _, c := range []struct {
		name   string
		local  Local
		off    bool
		choice string
	}{
		{"nothing chosen", Local{}, false, ""},
		{"off", Local{}, false, "off"},
		{"one it cannot install", Local{}, false, "openvscode-server"},
		{"locked", Local{Lock: true}, false, "vscode"},
		{"an empty editor flag", Local{EditorSet: true}, false, "vscode"},
		{"installs turned off", Local{}, true, "vscode"},
	} {
		dir := t.TempDir()
		cfg := Config{
			Local: c.local, File: filepath.Join(dir, "settings.json"), Log: slog.New(slog.DiscardHandler), EditorOff: func() {},
			Has: func(string) bool { return false }, Engine: func() bool { return false }, Report: func(context.Context, *pb.MachineSettingsState) {},
		}
		if !c.off {
			cfg.VSCode = &vscode.CLI{Dir: filepath.Join(dir, "bin"), From: from}
		}
		s := New(cfg)
		s.Take(t.Context(), want(c.choice, 5))
		s.mu.Lock()
		busy := s.installing
		s.mu.Unlock()
		if busy || begun.Load() != 0 {
			t.Errorf("%s: an install began", c.name)
		}
	}
}
