package certmanager

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/crypto/acme"
)

func manager(t *testing.T, hosts ...string) *Manager {
	t.Helper()
	m, err := New(Config{CacheDir: filepath.Join(t.TempDir(), "certs"), Hosts: hosts})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return m
}

func TestHostsOfAreTheHostNamesOfTheOriginsThatHaveOne(t *testing.T) {
	t.Parallel()
	got := HostsOf("https://agents.example.com", "", "https://editor.example.com:8443/path", "not a url", "://bad", "https://[::1]:443")
	if want := []string{"agents.example.com", "editor.example.com", "::1"}; !slices.Equal(got, want) {
		t.Fatalf("HostsOf = %v, want %v", got, want)
	}
	if got := HostsOf("", ""); got != nil {
		t.Fatalf("HostsOf of nothing = %v", got)
	}
}

func TestNewRefusesNoHostNamesAndMakesTheCacheFolderPrivate(t *testing.T) {
	t.Parallel()
	if _, err := New(Config{CacheDir: t.TempDir()}); err == nil {
		t.Fatal("a manager with no host name was made: it would ask for a certificate for any name")
	}
	dir := filepath.Join(t.TempDir(), "data", "certs")
	if _, err := New(Config{CacheDir: dir, Hosts: []string{"agents.example.com"}}); err != nil {
		t.Fatalf("New: %v", err)
	}
	st, err := os.Stat(dir)
	if err != nil || st.Mode().Perm() != 0o700 {
		t.Fatalf("cache folder: %v, mode %v; want 0700", err, st.Mode().Perm())
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(Config{CacheDir: filepath.Join(file, "certs"), Hosts: []string{"agents.example.com"}}); err == nil {
		t.Fatal("New succeeded with a cache folder it cannot make")
	}
}

func TestNewRefusesACAFileThatIsMissingOrHoldsNoCertificate(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.pem")
	if err := os.WriteFile(empty, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]string{"a missing file": filepath.Join(dir, "none.pem"), "a file with no certificate": empty} {
		if _, err := New(Config{CacheDir: dir, Hosts: []string{"agents.example.com"}, CAFile: file}); err == nil {
			t.Errorf("%s was accepted as the ACME server's CA", name)
		}
	}
	if _, err := New(Config{CacheDir: dir, Hosts: []string{"agents.example.com"}, Directory: "https://acme.example.test/dir"}); err != nil {
		t.Fatalf("a private directory with the system's CAs: %v", err)
	}
}

func TestTLSConfigOffersTheACMEChallengeProtocolAndNoOldTLS(t *testing.T) {
	t.Parallel()
	c := manager(t, "agents.example.com").TLSConfig()
	if c.MinVersion != tls.VersionTLS12 || c.GetCertificate == nil {
		t.Fatalf("config = %+v", c)
	}
	if !slices.Contains(c.NextProtos, acme.ALPNProto) || !slices.Contains(c.NextProtos, "h2") {
		t.Fatalf("protocols = %v", c.NextProtos)
	}
}

func TestTheCertificateOfANameThatIsNotOursIsNeverAskedFor(t *testing.T) {
	t.Parallel()
	c := manager(t, "agents.example.com").TLSConfig()
	if _, err := c.GetCertificate(&tls.ClientHelloInfo{ServerName: "evil.example.net"}); err == nil {
		t.Fatal("a certificate was offered for a host name the broker is not reached at")
	}
	if _, err := c.GetCertificate(&tls.ClientHelloInfo{}); err == nil {
		t.Fatal("a certificate was offered for no name")
	}
}

func TestPort80RedirectsOurHostsToHTTPSAndKnowsNoOther(t *testing.T) {
	t.Parallel()
	m := manager(t, "agents.example.com", "Editor.Example.com")
	for name, c := range map[string]struct {
		public, host, path string
		status             int
		location           string
	}{
		"our host":                 {"https://agents.example.com", "agents.example.com", "/a/b?c=d", http.StatusPermanentRedirect, "https://agents.example.com/a/b?c=d"},
		"our host, any case":       {"https://agents.example.com", "AGENTS.example.com:80", "/", http.StatusPermanentRedirect, "https://AGENTS.example.com/"},
		"the editor's host":        {"https://agents.example.com", "editor.example.com", "/", http.StatusPermanentRedirect, "https://editor.example.com/"},
		"HTTPS on another port":    {"https://agents.example.com:8443", "agents.example.com:80", "/x", http.StatusPermanentRedirect, "https://agents.example.com:8443/x"},
		"another host":             {"https://agents.example.com", "evil.example.net", "/", http.StatusNotFound, ""},
		"another host with a port": {"https://agents.example.com", "evil.example.net:80", "/", http.StatusNotFound, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequest(http.MethodGet, "http://"+c.host+c.path, http.NoBody)
			w := httptest.NewRecorder()
			m.HTTPHandler(c.public).ServeHTTP(w, r)
			if w.Code != c.status || w.Header().Get("Location") != c.location {
				t.Fatalf("status %d to %q, want %d to %q", w.Code, w.Header().Get("Location"), c.status, c.location)
			}
		})
	}
}

func TestPort80AnswersNoChallengeItWasNotGiven(t *testing.T) {
	t.Parallel()
	m := manager(t, "agents.example.com")
	r := httptest.NewRequest(http.MethodGet, "http://agents.example.com/.well-known/acme-challenge/unknown-token", http.NoBody)
	w := httptest.NewRecorder()
	m.HTTPHandler("https://agents.example.com").ServeHTTP(w, r)
	if w.Code == http.StatusOK || strings.HasPrefix(w.Header().Get("Location"), "https://") {
		t.Fatalf("an unknown challenge was answered or redirected: %d %q", w.Code, w.Header().Get("Location"))
	}
}
