package egress

import (
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"
)

func caPool(t *testing.T, ca *runCA) *x509.CertPool {
	t.Helper()
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca.pem()) {
		t.Fatal("the CA's PEM holds no certificate")
	}
	return pool
}

func TestRunCAIsACertificateAuthorityThatCannotSignOtherAuthorities(t *testing.T) {
	t.Parallel()
	ca, err := newRunCA()
	if err != nil {
		t.Fatal(err)
	}
	block, rest := pem.Decode(ca.pem())
	if block == nil || block.Type != "CERTIFICATE" || len(rest) != 0 {
		t.Fatalf("pem() is not one certificate block")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if !cert.IsCA || !cert.MaxPathLenZero || cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		t.Fatalf("CA flags: isCA=%v maxPathLenZero=%v usage=%v", cert.IsCA, cert.MaxPathLenZero, cert.KeyUsage)
	}
	now := time.Now()
	if now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
		t.Fatalf("CA is not valid now: %v to %v", cert.NotBefore, cert.NotAfter)
	}
}

func TestLeafVerifiesAgainstTheRunCAForItsHostOnly(t *testing.T) {
	t.Parallel()
	ca, err := newRunCA()
	if err != nil {
		t.Fatal(err)
	}
	pool := caPool(t, ca)
	for _, host := range []string{"api.example.com", "127.0.0.1", "::1"} {
		l, err := ca.leaf(host)
		if err != nil {
			t.Fatalf("%s: %v", host, err)
		}
		cert, err := x509.ParseCertificate(l.Certificate[0])
		if err != nil {
			t.Fatal(err)
		}
		opts := x509.VerifyOptions{Roots: pool, DNSName: host, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
		if _, err := cert.Verify(opts); err != nil {
			t.Errorf("%s: leaf does not verify: %v", host, err)
		}
		opts.DNSName = "other.example.com"
		if _, err := cert.Verify(opts); err == nil {
			t.Errorf("%s: leaf verifies for another host", host)
		}
		if cert.IsCA {
			t.Errorf("%s: leaf is a CA", host)
		}
	}
}

func TestLeafIsMadeOnceAHostAndNotTrustedByAnotherRunsCA(t *testing.T) {
	t.Parallel()
	ca, err := newRunCA()
	if err != nil {
		t.Fatal(err)
	}
	a, err := ca.leaf("api.example.com")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := ca.leaf("api.example.com")
	if a != b {
		t.Error("a second leaf was made for the same host")
	}
	c, _ := ca.leaf("other.example.com")
	if c == a {
		t.Error("two hosts share a leaf")
	}
	other, err := newRunCA()
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(a.Certificate[0])
	if _, err := cert.Verify(x509.VerifyOptions{Roots: caPool(t, other), DNSName: "api.example.com"}); err == nil {
		t.Error("another run's CA trusts this run's leaf")
	}
}
