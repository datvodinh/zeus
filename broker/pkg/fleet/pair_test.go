package fleet

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/app/broker/pkg/pairing"
)

func newCA(t *testing.T) *pairing.CA {
	t.Helper()
	ca, err := pairing.OpenCA(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	return ca
}

func parsePEM(t *testing.T, b []byte) *x509.Certificate {
	t.Helper()
	blk, _ := pem.Decode(b)
	if blk == nil {
		t.Fatal("no PEM block")
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// clientCert is a machine certificate from ca for a new key.
func clientCert(t *testing.T, ca *pairing.CA, id string) (*x509.Certificate, ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ca.ClientCert(id, pub)
	if err != nil {
		t.Fatal(err)
	}
	return parsePEM(t, b), pub, key
}

// withCert is a request that came in with these client certificates.
func withCert(certs ...*x509.Certificate) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/v1/daemon", nil)
	r.TLS = &tls.ConnectionState{PeerCertificates: certs}
	return r
}

func TestCertMachineRefusesARequestWithoutACertificateOfThisBroker(t *testing.T) {
	t.Parallel()
	ca, other := newCA(t), newCA(t)
	s := NewPairing(nil, ca, "wss://daemon.example.com", nil)
	foreign, _, _ := clientCert(t, other, "m_1")
	serverPEM, _, err := ca.ServerCert([]string{"daemon.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	plain := httptest.NewRequest(http.MethodGet, "/v1/daemon", nil)
	cases := []struct {
		name string
		r    *http.Request
		why  string
	}{
		{"no TLS", plain, "client certificate required"},
		{"TLS without a client certificate", withCert(), "client certificate required"},
		{"a certificate from another broker", withCert(foreign), "certificate not from this broker"},
		{"this broker's server certificate", withCert(parsePEM(t, serverPEM)), "certificate not from this broker"},
	}
	for _, c := range cases {
		m, pub, status, why := s.CertMachine(c.r)
		if status != http.StatusUnauthorized || why != c.why || m.ID != "" || pub != nil {
			t.Errorf("%s: %d %q (machine %q), want 401 %q", c.name, status, why, m.ID, c.why)
		}
	}
}

func TestADecisionForAComputerNobodyWaitsOnIsDropped(t *testing.T) {
	t.Parallel()
	s := NewPairing(nil, newCA(t), "", nil)
	s.Approved("m_none")
	s.Denied("m_none")
}

func TestOnlyTheFirstDecisionReachesAWaitingPairing(t *testing.T) {
	t.Parallel()
	s := NewPairing(nil, newCA(t), "", nil)
	ch := make(chan bool, 1)
	s.waiters.Store("m_1", ch)
	s.Denied("m_1")
	s.Approved("m_1")
	if ok := <-ch; ok {
		t.Fatal("a later approval replaced the denial")
	}
	select {
	case v := <-ch:
		t.Fatalf("a second decision was queued: %v", v)
	default:
	}
}
