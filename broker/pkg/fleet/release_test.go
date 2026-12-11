package fleet

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/computers"
)

// releaseKey and otherKey are fixed so a failing case can be read again.
var (
	releaseKey = ed25519.NewKeyFromSeed([]byte("release-key-for-the-fleet-tests!"))
	otherKey   = ed25519.NewKeyFromSeed([]byte("another-key-nobody-should-trust!"))
	releasePub = releaseKey.Public().(ed25519.PublicKey)
)

// fataler is what the helpers need of a test, so a rapid check can use them too.
type fataler interface {
	Helper()
	Fatal(args ...any)
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// signFolder writes bins into dir and a release.json over them signed with key, as the release tool does.
func signFolder(t fataler, dir string, key ed25519.PrivateKey, version string, bins map[string]string) []byte {
	t.Helper()
	files := map[string]string{}
	for name, body := range bins {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		files[name] = sum([]byte(body))
	}
	manifest, _ := json.MarshalIndent(map[string]any{"version": version, "files": files}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "release.json"), manifest, 0o600); err != nil {
		t.Fatal(err)
	}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, manifest)) + "\n"
	if err := os.WriteFile(filepath.Join(dir, "release.json.sig"), []byte(sig), 0o600); err != nil {
		t.Fatal(err)
	}
	return manifest
}

func appendTo(t fataler, p, s string) {
	t.Helper()
	f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(s)
	_ = f.Close()
}

// The broker checks the release in its downloads folder against the release key and every binary against the
// manifest before it serves or offers anything; a folder with no signed release is served only when the operator
// allows it, with the sha256 the broker computed (D4).
func TestReleaseIsCheckedBeforeItIsServed(t *testing.T) {
	t.Parallel()
	bins := map[string]string{"daemon-linux-amd64": "ELF-amd64", "daemon-darwin-arm64": "MACHO", "daemon-windows-amd64.exe": "MZ"}
	cases := []struct {
		name     string
		key      ed25519.PublicKey
		unsigned bool
		setup    func(t *testing.T, dir string)
		// served: the binaries go out; signed: and the manifest, with an update offer.
		served, signed bool
	}{
		{"signed by the release key", releasePub, false, func(t *testing.T, dir string) { signFolder(t, dir, releaseKey, "1.4.0", bins) }, true, true},
		{"signed by another key", releasePub, false, func(t *testing.T, dir string) { signFolder(t, dir, otherKey, "1.4.0", bins) }, false, false},
		{"signed by another key, unsigned allowed", releasePub, true, func(t *testing.T, dir string) { signFolder(t, dir, otherKey, "1.4.0", bins) }, false, false},
		{"a binary swapped after signing", releasePub, true, func(t *testing.T, dir string) {
			signFolder(t, dir, releaseKey, "1.4.0", bins)
			appendTo(t, filepath.Join(dir, "daemon-linux-amd64"), "evil")
		}, false, false},
		{"a binary the manifest names is missing", releasePub, false, func(t *testing.T, dir string) {
			signFolder(t, dir, releaseKey, "1.4.0", bins)
			_ = os.Remove(filepath.Join(dir, "daemon-darwin-arm64"))
		}, false, false},
		{"the signature is not base64", releasePub, false, func(t *testing.T, dir string) {
			signFolder(t, dir, releaseKey, "1.4.0", bins)
			_ = os.WriteFile(filepath.Join(dir, "release.json.sig"), []byte("not a signature"), 0o600)
		}, false, false},
		{"the manifest is edited after signing", releasePub, false, func(t *testing.T, dir string) {
			signFolder(t, dir, releaseKey, "1.4.0", bins)
			appendTo(t, filepath.Join(dir, "release.json"), " ")
		}, false, false},
		{"no signed release", releasePub, false, func(t *testing.T, dir string) { writeBins(t, dir, bins) }, false, false},
		{"no signed release, unsigned allowed", releasePub, true, func(t *testing.T, dir string) { writeBins(t, dir, bins) }, true, false},
		{"a broker with no release key", nil, false, func(t *testing.T, dir string) { signFolder(t, dir, releaseKey, "1.4.0", bins) }, false, false},
		{"a broker with no release key, unsigned allowed", nil, true, func(t *testing.T, dir string) { signFolder(t, dir, releaseKey, "1.4.0", bins) }, true, false},
		{"unsigned allowed, but no binaries", releasePub, true, func(*testing.T, string) {}, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			c.setup(t, dir)
			s := installs(InstallConfig{PublicURL: "https://app.example.com", DaemonURL: "wss://d.example.com", DownloadDir: dir, ReleaseKey: c.key, Unsigned: c.unsigned})
			for name := range bins {
				_, err := os.Stat(filepath.Join(dir, name))
				want := http.StatusNotFound
				if c.served && err == nil {
					want = http.StatusOK
				}
				if w := download(s, name); w.Code != want {
					t.Errorf("%s: %d, want %d", name, w.Code, want)
				}
			}
			for _, name := range []string{"release.json", "release.json.sig"} {
				want := http.StatusNotFound
				if c.signed {
					want = http.StatusOK
				}
				if w := download(s, name); w.Code != want {
					t.Errorf("%s: %d, want %d", name, w.Code, want)
				}
			}
			sh, ps1 := script(s.Script), script(s.PowerShell)
			if refused := strings.Contains(sh, NoSignedRelease) && strings.Contains(ps1, NoSignedRelease); refused == c.served {
				t.Errorf("scripts refuse: %v, want %v\n%s", refused, !c.served, sh)
			}
			if (s.Refusal() == "") != c.served {
				t.Errorf("pairing screen refusal %q", s.Refusal())
			}
			if c.served {
				if !strings.Contains(sh, "  linux-amd64) sum="+sum([]byte(bins["daemon-linux-amd64"]))+" ;;") ||
					!strings.Contains(ps1, "'amd64' = '"+sum([]byte(bins["daemon-windows-amd64.exe"]))+"'") {
					t.Errorf("the scripts lack the sums:\n%s\n%s", sh, ps1)
				}
				if strings.Contains(sh, unsignedNote) == c.signed || strings.Contains(ps1, unsignedNote) == c.signed {
					t.Errorf("the unsigned note is wrong for signed=%v", c.signed)
				}
			}
			l := &link{}
			s.OfferUpdate(context.Background(), computers.NewMachine("m_1", "box", l), "1.3.0")
			if offered := len(l.pushed()) == 1; offered != c.signed {
				t.Errorf("offered an update: %v, want %v", offered, c.signed)
			}
		})
	}
}

// The check is made again once a file in the folder changes: a binary swapped after the broker checked the release
// is no longer served.
func TestTheCheckFollowsTheFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	signFolder(t, dir, releaseKey, "1.4.0", map[string]string{"daemon-linux-amd64": "ELF"})
	s := installs(InstallConfig{DownloadDir: dir, ReleaseKey: releasePub})
	if w := download(s, "daemon-linux-amd64"); w.Code != http.StatusOK || w.Body.String() != "ELF" {
		t.Fatalf("checked release: %d %q", w.Code, w.Body.String())
	}
	p := filepath.Join(dir, "daemon-linux-amd64")
	appendTo(t, p, "evil")
	later := time.Now().Add(time.Hour)
	_ = os.Chtimes(p, later, later)
	if w := download(s, "daemon-linux-amd64"); w.Code != http.StatusNotFound {
		t.Fatalf("a swapped binary was served: %d %q", w.Code, w.Body.String())
	}
}

func TestCheckDownloadsTellsTheOperator(t *testing.T) {
	t.Parallel()
	if c := CheckDownloads("", releasePub, true); c.Served || !strings.Contains(c.Why, "-downloads") {
		t.Fatalf("no folder: %+v", c)
	}
	dir := t.TempDir()
	signFolder(t, dir, otherKey, "1.0.0", map[string]string{"daemon-linux-amd64": "ELF"})
	if c := CheckDownloads(dir, releasePub, false); c.Served || c.Why != "release.json is not signed by the release key" {
		t.Fatalf("other key: %+v", c)
	}
	signFolder(t, dir, releaseKey, "1.0.0", map[string]string{"daemon-linux-amd64": "ELF"})
	if c := CheckDownloads(dir, releasePub, false); !c.Served || !c.Signed {
		t.Fatalf("signed: %+v", c)
	}
}

func writeBins(t fataler, dir string, bins map[string]string) {
	t.Helper()
	for name, body := range bins {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
