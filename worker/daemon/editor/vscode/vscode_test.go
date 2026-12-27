package vscode

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func zipped(t *testing.T, name, body string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, err := w.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte(body))
	_ = w.Close()
	return b.Bytes()
}

func tarred(t *testing.T, name, body string) []byte {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	w := tar.NewWriter(gz)
	if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte(body))
	_ = w.Close()
	_ = gz.Close()
	return b.Bytes()
}

// Only a download that is whole, checked and holds the program is installed; anything else leaves nothing behind.
func TestOnlyACheckedDownloadIsInstalled(t *testing.T) {
	t.Parallel()
	good := zipped(t, program(), "the program")
	sum := func(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
	for _, c := range []struct {
		name    string
		archive []byte
		sum     string
		status  int
		ok      bool
	}{
		{"a zip", good, sum(good), http.StatusOK, true},
		{"a tar", tarred(t, "./"+program(), "the program"), sum(tarred(t, "./"+program(), "the program")), http.StatusOK, true},
		{"another file's sum", good, sum([]byte("other")), http.StatusOK, false},
		{"no sum", good, "", http.StatusOK, false},
		{"an archive without it", zipped(t, "../"+program(), "x"), sum(zipped(t, "../"+program(), "x")), http.StatusOK, false},
		{"no archive", []byte("<html>"), sum([]byte("<html>")), http.StatusOK, false},
		{"a refusal", good, sum(good), http.StatusForbidden, false},
	} {
		mux := http.NewServeMux()
		srv := httptest.NewServer(mux)
		mux.HandleFunc("GET /api/update/"+builds[runtime.GOOS+"/"+runtime.GOARCH]+"/stable/latest", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]string{"url": srv.URL + "/archive", "sha256hash": c.sum})
		})
		mux.HandleFunc("GET /archive", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(c.status)
			_, _ = w.Write(c.archive)
		})
		cli := &CLI{Dir: filepath.Join(t.TempDir(), "bin"), From: srv.URL}
		err := cli.Install(t.Context())
		srv.Close()
		if (err == nil) != c.ok || cli.Installed() != c.ok {
			t.Errorf("%s: %v, installed %v", c.name, err, cli.Installed())
			continue
		}
		left, _ := os.ReadDir(cli.Dir)
		if b, _ := os.ReadFile(cli.Path()); c.ok && (string(b) != "the program" || len(left) != 1) || !c.ok && len(left) != 0 {
			t.Errorf("%s: installed %q, left %v", c.name, b, left)
		}
	}
}

func TestADownloadOutsideHTTPSIsRefused(t *testing.T) {
	t.Parallel()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"url": "http://example.com/archive", "sha256hash": "00"})
	}))
	defer srv.Close()
	c := &CLI{Dir: t.TempDir(), From: srv.URL}
	if err := c.Install(t.Context()); err == nil || c.Installed() {
		t.Fatalf("installed: %v", err)
	}
}
