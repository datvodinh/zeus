package fleet

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// releases serves one folder a version, as a GitHub release does: <url>/v<version>/<file>.
func releases(t *testing.T) (dir func(version string) string, url string) {
	t.Helper()
	root := t.TempDir()
	srv := httptest.NewServer(http.FileServer(http.Dir(root)))
	t.Cleanup(srv.Close)
	return func(version string) string {
		at := filepath.Join(root, "v"+version)
		if err := os.MkdirAll(at, 0o700); err != nil {
			t.Fatal(err)
		}
		return at
	}, srv.URL + "/v{version}"
}

// fetching is a broker of version 1.5.0.
func fetching(t *testing.T, url, downloads string) (*Fetch, *Installs) {
	t.Helper()
	data := t.TempDir()
	cfg := InstallConfig{DownloadDir: downloads, FetchedDir: FetchedDir(data, url, "1.5.0", releasePub), ReleaseKey: releasePub}
	return NewFetch(cfg, url, quiet()), installs(cfg)
}

func TestABrokerFetchesTheSignedDaemonsOfItsOwnVersion(t *testing.T) {
	t.Parallel()
	at, url := releases(t)
	own := t.TempDir()
	signFolder(t, own, releaseKey, "1.4.0", map[string]string{"daemon-linux-amd64": "old"})
	signFolder(t, at("1.5.0"), releaseKey, "1.5.0", map[string]string{"daemon-linux-amd64": "new", "daemon-darwin-arm64": "mac"})
	f, s := fetching(t, url, own)
	stale := filepath.Join(filepath.Dir(f.cfg.FetchedDir), "1.3.0")
	if err := os.MkdirAll(stale, 0o700); err != nil {
		t.Fatal(err)
	}
	if to := s.Behind("1.4.0"); to != "" {
		t.Fatalf("1.4.0 is behind %q before anything is fetched", to)
	}
	f.Run(context.Background())
	if to := s.Behind("1.4.0"); to != "1.5.0" {
		t.Fatalf("1.4.0 is behind %q, want 1.5.0", to)
	}
	if w := download(s, "daemon-linux-amd64"); w.Body.String() != "new" {
		t.Fatalf("serves %q", w.Body)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Fatal("what another version fetched is still there")
	}
}

func TestABrokerKeepsNothingOfAReleaseThatDoesNotCheck(t *testing.T) {
	t.Parallel()
	bins := map[string]string{"daemon-linux-amd64": "ELF"}
	for name, c := range map[string]struct {
		put  func(t *testing.T, dir string)
		want string
	}{
		"not signed yet": {func(*testing.T, string) {}, "404"},
		"another key":    {func(t *testing.T, dir string) { signFolder(t, dir, otherKey, "1.5.0", bins) }, "not signed by the release key"},
		"another version": {
			func(t *testing.T, dir string) { signFolder(t, dir, releaseKey, "1.4.0", bins) }, "the release there is 1.4.0",
		},
		"a changed binary": {func(t *testing.T, dir string) {
			signFolder(t, dir, releaseKey, "1.5.0", bins)
			appendTo(t, filepath.Join(dir, "daemon-linux-amd64"), "x")
		}, "does not match the signed release"},
		"a name that is a path": {
			func(t *testing.T, dir string) {
				signFolder(t, dir, releaseKey, "1.5.0", map[string]string{"daemon-linux-amd64": "ELF", "elsewhere": "x"})
			}, "not a daemon binary",
		},
	} {
		at, url := releases(t)
		c.put(t, at("1.5.0"))
		f, s := fetching(t, url, "")
		if err := f.once(context.Background()); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
		if s.release().usable() {
			t.Errorf("%s: it is served", name)
		}
		if left, _ := os.ReadDir(filepath.Dir(f.cfg.FetchedDir)); len(left) != 0 {
			t.Errorf("%s: it left %v", name, left)
		}
	}
}

func TestABrokerLooksAgainForAReleaseThatIsSignedLater(t *testing.T) {
	t.Parallel()
	at, url := releases(t)
	f, s := fetching(t, url, "")
	f.again = 5 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() { f.Run(ctx); close(done) }()
	time.Sleep(20 * time.Millisecond)
	signFolder(t, at("1.5.0"), releaseKey, "1.5.0", map[string]string{"daemon-linux-amd64": "new"})
	<-done
	if to := s.Behind("1.4.0"); to != "1.5.0" {
		t.Fatalf("1.4.0 is behind %q, want 1.5.0", to)
	}
}

func TestWhatABrokerFetchesNothingFor(t *testing.T) {
	t.Parallel()
	for name, dir := range map[string]string{
		"a build that is no release": FetchedDir("data", "https://x", "dev", releasePub),
		"no address":                 FetchedDir("data", "", "1.5.0", releasePub),
		"switched off":               FetchedDir("data", "off", "1.5.0", releasePub),
		"no key":                     FetchedDir("data", "https://x", "1.5.0", ed25519.PublicKey(nil)),
	} {
		if dir != "" {
			t.Errorf("%s: %q", name, dir)
		}
	}
	at, url := releases(t)
	signFolder(t, at("1.5.0"), releaseKey, "1.5.0", map[string]string{"daemon-linux-amd64": "fetched"})
	own := t.TempDir()
	signFolder(t, own, releaseKey, "1.6.0", map[string]string{"daemon-linux-amd64": "newer"})
	f, _ := fetching(t, url, own)
	f.Run(context.Background())
	if _, err := os.Stat(f.cfg.FetchedDir); err == nil {
		t.Error("it fetched its release though the downloads folder has a newer one")
	}
}

func TestBehindIsOlderThanTheSignedRelease(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	signFolder(t, dir, releaseKey, "1.4.0", map[string]string{"daemon-linux-amd64": "ELF"})
	s := installs(InstallConfig{DownloadDir: dir, ReleaseKey: releasePub})
	for running, want := range map[string]string{"1.3.9": "1.4.0", "1.4.0": "", "1.5.0": "", "dev": ""} {
		if got := s.Behind(running); got != want {
			t.Errorf("Behind(%q) = %q, want %q", running, got, want)
		}
	}
	unsigned := t.TempDir()
	if err := os.WriteFile(filepath.Join(unsigned, "daemon-linux-amd64"), []byte("ELF"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := installs(InstallConfig{DownloadDir: unsigned, ReleaseKey: releasePub, Unsigned: true}).Behind("1.0.0"); got != "" {
		t.Errorf("behind %q, which no daemon takes", got)
	}
}
