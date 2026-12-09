// Package https drives the broker's own HTTPS (-tls): a certificate from an ACME server for the public host
// name, kept across a restart, and port 80 sending people to HTTPS.
package https

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
)

const host = "broker.test"

// client reaches the broker's HTTPS port by the public host name, trusting what Pebble issues.
func client(p *kit.Pebble, addr string) *http.Client {
	dial := func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{DialContext: dial, TLSClientConfig: &tls.Config{RootCAs: p.Roots, MinVersion: tls.VersionTLS12}},
		// The redirect is what a test looks at, not where it leads.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func get(t *testing.T, c *http.Client, url string) (int, string, string) {
	t.Helper()
	r, err := c.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = r.Body.Close() }()
	body, _ := io.ReadAll(r.Body)
	return r.StatusCode, string(body), r.Header.Get("Location")
}

func TestBrokerServesHTTPSWithACertificateFromACME(t *testing.T) {
	p := kit.StartPebble(t)
	httpsPort, acmePort := stack.FreePort(t), stack.FreePort(t)
	public := "https://" + net.JoinHostPort(host, strconv.Itoa(httpsPort))
	b := stack.StartBroker(t, stack.Options{Args: []string{
		"-tls", "-public-url", public,
		"-https", fmt.Sprintf("127.0.0.1:%d", httpsPort), "-acme-http", fmt.Sprintf("127.0.0.1:%d", acmePort),
		"-acme-directory", p.Directory, "-acme-ca", p.CAFile,
	}})
	c := client(p, fmt.Sprintf("127.0.0.1:%d", httpsPort))

	// The first handshake gets the certificate; it chains to Pebble's root for the public host name.
	if code, body, _ := get(t, c, public+"/v1/health"); code != http.StatusOK || body != "ok" {
		t.Fatalf("health over HTTPS: %d %q", code, body)
	}

	// A name the broker is not is refused at the handshake: no certificate is asked for it.
	other := &tls.Config{ServerName: "other.test", RootCAs: p.Roots, MinVersion: tls.VersionTLS12}
	if conn, err := tls.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", httpsPort), other); err == nil {
		_ = conn.Close()
		t.Fatal("a handshake for another host name succeeded")
	}

	// Port 80 sends the broker's own host name to HTTPS, path and port kept, and nothing else anywhere.
	plain := client(p, fmt.Sprintf("127.0.0.1:%d", acmePort))
	code, _, to := get(t, plain, fmt.Sprintf("http://%s/threads?x=1", host))
	if code != http.StatusPermanentRedirect || to != public+"/threads?x=1" {
		t.Fatalf("port 80: %d to %q, want 308 to %s/threads?x=1", code, to, public)
	}
	if code, _, _ := get(t, plain, "http://other.test/"); code != http.StatusNotFound {
		t.Fatalf("port 80 for another host name: %d, want 404", code)
	}

	// The certificate is kept in the data folder: restarted with no ACME server to ask, the broker still serves it.
	b.RestartWith("-acme-directory", "https://localhost:1/dir")
	if code, body, _ := get(t, client(p, fmt.Sprintf("127.0.0.1:%d", httpsPort)), public+"/v1/health"); code != http.StatusOK || body != "ok" {
		t.Fatalf("health over HTTPS after a restart: %d %q", code, body)
	}
}
