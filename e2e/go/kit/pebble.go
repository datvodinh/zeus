package kit

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"example.com/app/e2e/stack"
)

// Pebble is the e2e stack's test ACME server.
type Pebble struct {
	// Directory is its ACME directory URL, and CAFile the CA its own HTTPS listener has.
	Directory string
	CAFile    string
	// Roots are the CAs the certificates it issues chain to.
	Roots *x509.CertPool
}

// StartPebble starts Pebble and reads the CAs a test needs to trust it and what it issues.
func StartPebble(t testing.TB) *Pebble {
	t.Helper()
	devStack(t, []string{"pebble"}, nil)
	ca := filepath.Join(t.TempDir(), "pebble-ca.pem")
	file := filepath.Join(stack.Root, "e2e", "compose.yaml")
	if out, err := exec.Command("docker", "compose", "-f", file, "cp", "pebble:/test/certs/pebble.minica.pem", ca).CombinedOutput(); err != nil {
		t.Fatalf("copy Pebble's CA: %v\n%s", err, out)
	}
	p := &Pebble{Directory: "https://localhost:14000/dir", CAFile: ca}
	pem, err := os.ReadFile(ca)
	if err != nil {
		t.Fatal(err)
	}
	own := pool(t, pem)
	c := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: own, MinVersion: tls.VersionTLS12}}}
	stack.Eventually(t, 30*time.Second, "Pebble's roots", func() bool {
		r, err := c.Get("https://localhost:15000/roots/0")
		if err != nil {
			return false
		}
		defer func() { _ = r.Body.Close() }()
		pem, err := io.ReadAll(r.Body)
		if err != nil || r.StatusCode != http.StatusOK {
			return false
		}
		p.Roots = pool(t, pem)
		return true
	})
	return p
}

func pool(t testing.TB, pem []byte) *x509.CertPool {
	t.Helper()
	p := x509.NewCertPool()
	if !p.AppendCertsFromPEM(pem) {
		t.Fatal("no certificate in the PEM")
	}
	return p
}
