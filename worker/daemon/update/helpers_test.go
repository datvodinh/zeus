package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/shared/common"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link"
)

const (
	roleVar = "UPDATE_TEST_ROLE"
	dirVar  = "UPDATE_TEST_DIR"
)

// TestMain gives this daemon a release version, and lets the test binary stand in for a new daemon on trial.
func TestMain(m *testing.M) {
	common.Version = "1.2.0"
	switch os.Getenv(roleVar) {
	case "healthy":
		dir := os.Getenv(dirVar)
		_ = os.WriteFile(filepath.Join(dir, "pid"), []byte(strconv.Itoa(os.Getpid())), 0o600)
		_ = os.WriteFile(filepath.Join(dir, "update-healthy"), []byte(os.Getenv(trialEnv)+"\n"), 0o600)
		waitForStop(dir)
		os.Exit(0)
	case "hang":
		waitForStop(os.Getenv(dirVar))
		os.Exit(0)
	case "exit":
		os.Exit(3)
	case "keys-healthy", "keys-hang":
		os.Exit(standInWithKeys(os.Getenv(roleVar) == "keys-healthy"))
	}
	os.Exit(m.Run())
}

// waitForStop keeps a stand-in daemon alive until its test is over: the stop file is there, or the test's folder
// is already gone.
func waitForStop(dir string) {
	for end := time.Now().Add(time.Minute); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(dir, "stop")); err == nil {
			return
		}
		if _, err := os.Stat(dir); err != nil {
			return
		}
	}
}

// downloads is a broker's downloads route serving one binary, counting the requests.
type downloads struct {
	srv    *httptest.Server
	hits   atomic.Int32
	body   []byte
	status int
	// asked is what a request for release.json is answered with, by which a trial knows that the broker is there.
	asked int
}

func newDownloads(t *testing.T, body []byte) *downloads {
	t.Helper()
	d := &downloads{body: body, status: http.StatusOK, asked: http.StatusOK}
	d.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/download/release.json" {
			w.WriteHeader(d.asked)
			return
		}
		d.hits.Add(1)
		if r.URL.Path != "/v1/download/"+binaryName() {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(d.status)
		_, _ = w.Write(d.body)
	}))
	t.Cleanup(d.srv.Close)
	return d
}

// fixture is an updater with a pinned key, a current binary on disk and a downloads server.
type fixture struct {
	u    *Updater
	dir  string
	self string
	priv ed25519.PrivateKey
	dl   *downloads
}

func newFixture(t *testing.T, binary []byte) *fixture {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{dir: t.TempDir(), priv: priv, dl: newDownloads(t, binary)}
	if err := PinReleaseKey(f.dir, base64.StdEncoding.EncodeToString(pub)); err != nil {
		t.Fatal(err)
	}
	f.self = filepath.Join(t.TempDir(), "daemon")
	if err := os.WriteFile(f.self, []byte("the current daemon"), 0o700); err != nil {
		t.Fatal(err)
	}
	l := link.New(f.dl.srv.URL, func() (*tls.Config, error) { return nil, nil })
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f.u = New(f.dir, f.self, 30*time.Second, log, l)
	return f
}

func sumOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// offer is a signed offer of version with files (binary name to sha256).
func (f *fixture) offer(t *testing.T, version string, files map[string]string) *pb.DaemonUpdate {
	t.Helper()
	manifest, err := json.Marshal(map[string]any{"version": version, "files": files})
	if err != nil {
		t.Fatal(err)
	}
	return f.sign(manifest)
}

func (f *fixture) sign(manifest []byte) *pb.DaemonUpdate {
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(f.priv, manifest))
	return &pb.DaemonUpdate{Manifest: manifest, Signature: []byte(sig + "\n")}
}

// taken reports whether the offer was accepted: a checked binary is ready to try.
func (f *fixture) taken() bool {
	select {
	case <-f.u.Ready():
		return true
	default:
		return false
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func ctx(t *testing.T) context.Context {
	t.Helper()
	c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return c
}
