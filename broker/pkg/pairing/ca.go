// Package pairing runs the broker's certificate authority, issues setup codes and verifies machine keys.
// A machine pairs once: setup code + Ed25519 key + signed nonce + your approval. Its client certificate
// (24 h, renewed on every hello) carries the same key, so the daemon socket is mutual TLS.
package pairing

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base32"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/app/shared/common/relaytoken"
)

// CA signs the broker's daemon-listener certificate and every machine's client certificate.
type CA struct {
	Cert    *x509.Certificate
	CertPEM []byte
	// KeyFileRemoved says this start deleted ca.key: OpenBao signs with the same key, so the file was a copy.
	KeyFileRemoved bool
	// key signs with the CA key: the key itself when it is a file, or a call to OpenBao when it is kept there.
	key crypto.Signer
}

// OpenCA opens the CA of the workspace whose data folder is dir, making it the first time (10 years). With bao
// nil the key is the file ca.key beside ca.pem. With bao set the key is in OpenBao's Transit engine and never
// leaves it: a new CA's key is made there, and a CA whose key was a file has it taken in once, so the computers
// that pinned it stay paired.
func OpenCA(ctx context.Context, dir string, bao *Transit) (*CA, error) {
	certPath, keyPath := filepath.Join(dir, "ca.pem"), filepath.Join(dir, "ca.key")
	var cert *x509.Certificate
	cb, err := os.ReadFile(certPath)
	switch {
	case err == nil:
		if cert, err = parseCert(cb); err != nil {
			return nil, err
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}
	var key crypto.Signer
	switch {
	case bao != nil:
		if key, err = bao.signer(ctx, cert, keyPath); err != nil {
			return nil, err
		}
	case cert != nil:
		if key, err = readKey(keyPath); err != nil {
			return nil, err
		}
	default:
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		kder, _ := x509.MarshalPKCS8PrivateKey(priv)
		if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kder}), 0o600); err != nil {
			return nil, err
		}
		key = priv
	}
	ca := &CA{Cert: cert, CertPEM: cb, key: key}
	if cert == nil {
		if ca.Cert, ca.CertPEM, err = selfSigned(key); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(certPath, ca.CertPEM, 0o644); err != nil { //nolint:gosec // G306: a public certificate
			return nil, err
		}
	}
	if bao != nil {
		// The signer signed a probe with the key the certificate names, so OpenBao holds it and the file can go.
		if err := os.Remove(keyPath); err == nil {
			ca.KeyFileRemoved = true
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return ca, nil
}

// readKey reads the CA key from its file.
func readKey(path string) (ed25519.PrivateKey, error) {
	kb, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	kp, _ := pem.Decode(kb)
	if kp == nil {
		return nil, errors.New("bad ca.key")
	}
	k, err := x509.ParsePKCS8PrivateKey(kp.Bytes)
	if err != nil {
		return nil, err
	}
	priv, ok := k.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("ca.key is not an Ed25519 key")
	}
	return priv, nil
}

// selfSigned makes the CA certificate for a key.
func selfSigned(key crypto.Signer) (*x509.Certificate, []byte, error) {
	tmpl := &x509.Certificate{
		SerialNumber:          serial(),
		Subject:               pkix.Name{CommonName: "broker machine CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key)
	if err != nil {
		return nil, nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, err
	}
	return cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), nil
}

// Fingerprint is the pin a setup command carries: base32 of SHA-256 over the CA certificate, first 16 chars.
func (ca *CA) Fingerprint() string { return Fingerprint(ca.Cert.Raw) }

// Fingerprint of a DER certificate.
func Fingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:]))[:16]
}

// ServerCert issues the daemon listener's certificate for the given hosts.
func (ca *CA) ServerCert(hosts []string) (certPEM []byte, key crypto.Signer, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: "broker"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(1, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	for _, h := range hosts {
		if ip := net.ParseIP(h); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		} else if h != "" {
			tmpl.DNSNames = append(tmpl.DNSNames, h)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.Cert, pub, ca.key)
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), priv, nil
}

// ClientCert issues a machine certificate for its own Ed25519 key, valid 24 h.
func (ca *CA) ClientCert(machineID string, pub ed25519.PublicKey) ([]byte, error) {
	tmpl := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: machineID},
		NotBefore:    time.Now().Add(-5 * time.Minute),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.Cert, pub, ca.key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), nil
}

// RelayToken signs a relay token with the CA key, apart from certificates by the token's own domain
// prefix. Every paired computer pinned this CA, so each can check the token. It fails only when the key is in
// OpenBao and OpenBao does not sign.
func (ca *CA) RelayToken(c relaytoken.Claims) (string, error) { return relaytoken.Sign(ca.key, c) }

// Pool returns a cert pool holding only this CA.
func (ca *CA) Pool() *x509.CertPool {
	p := x509.NewCertPool()
	p.AddCert(ca.Cert)
	return p
}

func parseCert(b []byte) (*x509.Certificate, error) {
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("bad certificate PEM")
	}
	return x509.ParseCertificate(blk.Bytes)
}

func serial() *big.Int {
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	return n
}

// Verify checks a signature over nonce with a machine's public key.
func Verify(pub ed25519.PublicKey, nonce, sigB64 string) error {
	sig, err := decodeB64(sigB64)
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, []byte(nonce), sig) {
		return errors.New("bad signature")
	}
	return nil
}
