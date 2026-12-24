package link

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestHTTPClientFailsWhenTheMachineCertificateCannotBeLoaded(t *testing.T) {
	t.Parallel()
	want := errors.New("no certificate")
	c, base, err := New("https://broker.example", func() (*tls.Config, error) { return nil, want }).HTTPClient()
	if !errors.Is(err, want) || c != nil || base != "" {
		t.Fatalf("HTTPClient = %v, %q, %v", c, base, err)
	}
}

// Requests share a connection for as long as the computer is known by the same certificate and nothing says that the
// connection may lead nowhere.
func TestAConnectionIsKeptWhileItIsGood(t *testing.T) {
	t.Parallel()
	var made atomic.Int64
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("From", r.TLS.PeerCertificates[0].Subject.CommonName)
	}))
	srv.EnableHTTP2 = true
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS13, ClientAuth: tls.RequestClientCert}
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			made.Add(1)
		}
	}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	cert := certificate(t, "first")
	l := New(srv.URL, func() (*tls.Config, error) {
		return &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: pool, ServerName: "example.com", Certificates: []tls.Certificate{cert}}, nil
	})
	for _, step := range []struct {
		what, from string
		do         func()
		made       int64
	}{
		{"the first request", "first", func() {}, 1},
		{"the next one", "first", func() {}, 1},
		{"after a new connection of the link", "first", func() { l.Connected(nil) }, 2},
		{"with a renewed certificate", "second", func() { cert = certificate(t, "second") }, 3},
		{"the one after that", "second", func() {}, 3},
	} {
		step.do()
		c, base, err := l.HTTPClient()
		if err != nil {
			t.Fatal(err)
		}
		res, err := c.Get(base)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if from := res.Header.Get("From"); from != step.from || made.Load() != step.made {
			t.Errorf("%s: from %s, on connection %d; want %s on %d", step.what, from, made.Load(), step.from, step.made)
		}
	}
}

func certificate(t *testing.T, name string) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	of := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: name}, NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, of, of, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}
