package fleet

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common"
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
	if to := s.Behind("1.4.0", "linux", "amd64"); to != "" {
		t.Fatalf("1.4.0 is behind %q before anything is fetched", to)
	}
	f.Run(context.Background())
	if to := s.Behind("1.4.0", "linux", "amd64"); to != "1.5.0" {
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

// counted serves dir and counts what is asked for by name; broken names answer 502.
func counted(t *testing.T, dir string, broken *sync.Map) (url string, asked func(name string) int) {
	t.Helper()
	var mu sync.Mutex
	n := map[string]int{}
	files := http.FileServer(http.Dir(dir))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		mu.Lock()
		n[name]++
		mu.Unlock()
		if _, is := broken.Load(name); is {
			http.Error(w, "away", http.StatusBadGateway)
			return
		}
		files.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, func(name string) int { mu.Lock(); defer mu.Unlock(); return n[name] }
}

func TestAFetchThatBrokeOffGoesOnWithWhatItHas(t *testing.T) {
	t.Parallel()
	dir, broken := t.TempDir(), &sync.Map{}
	signFolder(t, dir, releaseKey, "1.5.0", map[string]string{"daemon-darwin-arm64": "mac", "daemon-linux-amd64": "ELF"})
	url, asked := counted(t, dir, broken)
	f, s := fetching(t, url, "")
	broken.Store("daemon-linux-amd64", true)
	if err := f.once(context.Background()); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("once = %v", err)
	}
	if s.release().usable() {
		t.Fatal("half a release is served")
	}
	broken.Delete("daemon-linux-amd64")
	if err := f.once(context.Background()); err != nil {
		t.Fatal(err)
	}
	if asked("daemon-darwin-arm64") != 1 || asked("daemon-linux-amd64") != 2 {
		t.Errorf("asked %d and %d times", asked("daemon-darwin-arm64"), asked("daemon-linux-amd64"))
	}
	if w := download(s, "daemon-darwin-arm64"); w.Body.String() != "mac" {
		t.Errorf("serves %q", w.Body)
	}
}

func TestDaemonsThatAreNotTheSignedOnesAreFetchedOnceUntilTheyAreSignedAgain(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	name := "daemon-linux-amd64"
	signFolder(t, dir, releaseKey, "1.5.0", map[string]string{name: "ELF"})
	appendTo(t, filepath.Join(dir, name), "built again")
	url, asked := counted(t, dir, &sync.Map{})
	f, s := fetching(t, url, "")
	for range 3 {
		if err := f.once(context.Background()); err == nil || !strings.Contains(err.Error(), "match the signed release") {
			t.Fatalf("once = %v", err)
		}
	}
	if asked(name) != 1 {
		t.Fatalf("downloaded %d times", asked(name))
	}
	f.wrongAt = time.Now().Add(-wrongAgain)
	if err := f.once(context.Background()); err == nil || asked(name) != 2 {
		t.Fatalf("an hour later: %v, downloaded %d times", err, asked(name))
	}
	signFolder(t, dir, releaseKey, "1.5.0", map[string]string{name: "ELF built again"})
	if err := f.once(context.Background()); err != nil {
		t.Fatal(err)
	}
	if to := s.Behind("1.4.0", "linux", "amd64"); to != "1.5.0" {
		t.Fatalf("1.4.0 is behind %q", to)
	}
}

func TestABrokerWithAKeyOfItsOwnHasNoUseForTheAddressBuiltIn(t *testing.T) {
	key, url := common.ReleaseKey, common.ReleaseURL
	t.Cleanup(func() { common.ReleaseKey, common.ReleaseURL = key, url })
	common.ReleaseKey, common.ReleaseURL = "built-in", "https://releases/v{version}"
	for _, c := range []struct{ given, key, want string }{
		{"", "built-in", "https://releases/v{version}"},
		{"", "own", ""},
		{"https://mine", "own", "https://mine"},
		{"off", "built-in", "off"},
	} {
		if got := ReleaseURL(c.given, c.key); got != c.want {
			t.Errorf("ReleaseURL(%q, %q) = %q, want %q", c.given, c.key, got, c.want)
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
	if to := s.Behind("1.4.0", "linux", "amd64"); to != "1.5.0" {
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
		if got := s.Behind(running, "linux", "amd64"); got != want {
			t.Errorf("Behind(%q) = %q, want %q", running, got, want)
		}
	}
	for _, c := range [][2]string{{"linux", "arm64"}, {"macos", "arm64"}, {"windows", "amd64"}, {"", ""}} {
		if got := s.Behind("1.3.9", c[0], c[1]); got != "" {
			t.Errorf("%s on %s is behind %q, which has no daemon for it", c[0], c[1], got)
		}
	}
	every := t.TempDir()
	signFolder(t, every, releaseKey, "1.4.0", map[string]string{"daemon-darwin-arm64": "mac", "daemon-windows-amd64.exe": "win"})
	s = installs(InstallConfig{DownloadDir: every, ReleaseKey: releasePub})
	if s.Behind("1.3.9", "macos", "arm64") != "1.4.0" || s.Behind("1.3.9", "windows", "amd64") != "1.4.0" {
		t.Error("a Mac or a Windows computer is not behind a release that has its daemon")
	}
	unsigned := t.TempDir()
	if err := os.WriteFile(filepath.Join(unsigned, "daemon-linux-amd64"), []byte("ELF"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := installs(InstallConfig{DownloadDir: unsigned, ReleaseKey: releasePub, Unsigned: true}).Behind("1.0.0", "linux", "amd64"); got != "" {
		t.Errorf("behind %q, which no daemon takes", got)
	}
}
