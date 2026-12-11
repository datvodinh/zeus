package pairing

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/relaytoken"
)

func openFileCA(t *testing.T, dir string) *CA {
	t.Helper()
	ca, err := OpenCA(context.Background(), dir, nil)
	if err != nil {
		t.Fatalf("OpenCA: %v", err)
	}
	return ca
}

func firstCert(t *testing.T, pemBytes []byte) *x509.Certificate {
	t.Helper()
	blk, _ := pem.Decode(pemBytes)
	if blk == nil {
		t.Fatal("no PEM block in the certificate")
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	return c
}

func TestOpenCAMakesATenYearCAWithAPrivateKeyFile(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "ws")
	ca := openFileCA(t, dir)
	if !ca.Cert.IsCA || ca.Cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		t.Fatal("the certificate is not a CA that may sign certificates")
	}
	years := time.Until(ca.Cert.NotAfter).Hours() / 24 / 365
	if years < 9.9 || years > 10.1 {
		t.Fatalf("the CA runs out in %.2f years, want 10", years)
	}
	if ca.KeyFileRemoved {
		t.Fatal("KeyFileRemoved is set for a CA whose key is the file")
	}
	onDisk, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(onDisk, ca.CertPEM) {
		t.Fatal("ca.pem is not the certificate OpenCA returned")
	}
	if runtime.GOOS != "windows" {
		st, err := os.Stat(filepath.Join(dir, "ca.key"))
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("ca.key has mode %v, want 0600", st.Mode().Perm())
		}
	}
}

func TestOpenCAReopensTheSameCA(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	first := openFileCA(t, dir)
	second := openFileCA(t, dir)
	if first.Fingerprint() != second.Fingerprint() {
		t.Fatal("reopening the folder gave another CA")
	}
	pub := ed25519.PublicKey(bytes.Repeat([]byte{7}, ed25519.PublicKeySize))
	certPEM, err := second.ClientCert("m_1", pub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := firstCert(t, certPEM).Verify(x509.VerifyOptions{Roots: first.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Fatalf("a certificate from the reopened CA does not verify under the first: %v", err)
	}
}

func pkcs8PEM(t *testing.T, key any) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

func TestOpenCARefusesDamagedFiles(t *testing.T) {
	t.Parallel()
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		// damage changes the folder of a CA that opened once.
		damage func(t *testing.T, dir string)
		want   string
	}{
		{"ca.pem is not PEM", func(t *testing.T, dir string) { write(t, dir, "ca.pem", []byte("hello")) }, "bad certificate PEM"},
		{"ca.pem is empty", func(t *testing.T, dir string) { write(t, dir, "ca.pem", nil) }, "bad certificate PEM"},
		{"ca.pem is cut short", func(t *testing.T, dir string) {
			b := read(t, dir, "ca.pem")
			blk, _ := pem.Decode(b)
			write(t, dir, "ca.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: blk.Bytes[:len(blk.Bytes)/2]}))
		}, ""},
		{"ca.key is gone", func(t *testing.T, dir string) { remove(t, dir, "ca.key") }, "ca.key"},
		{"ca.key is not PEM", func(t *testing.T, dir string) { write(t, dir, "ca.key", []byte("hello")) }, "bad ca.key"},
		{"ca.key is not a key", func(t *testing.T, dir string) {
			write(t, dir, "ca.key", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1, 2, 3}}))
		}, ""},
		{"ca.key is an EC key", func(t *testing.T, dir string) { write(t, dir, "ca.key", pkcs8PEM(t, ec)) }, "not an Ed25519 key"},
		{"ca.pem is a folder", func(t *testing.T, dir string) {
			remove(t, dir, "ca.pem")
			if err := os.Mkdir(filepath.Join(dir, "ca.pem"), 0o700); err != nil {
				t.Fatal(err)
			}
		}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			openFileCA(t, dir)
			c.damage(t, dir)
			_, err := OpenCA(context.Background(), dir, nil)
			if err == nil {
				t.Fatal("OpenCA opened a damaged CA")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not say %q", err, c.want)
			}
		})
	}
}

func TestOpenCAFailsWhenTheFolderCannotBeMade(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "plain")
	write(t, filepath.Dir(file), "plain", []byte("x"))
	if _, err := OpenCA(context.Background(), filepath.Join(file, "ws"), nil); err == nil {
		t.Fatal("OpenCA made a CA under a path that is a file")
	}
}

func write(t *testing.T, dir, name string, b []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func remove(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

func TestFingerprintIsSixteenLowerBase32CharsOfTheCertificate(t *testing.T) {
	t.Parallel()
	a, b := openFileCA(t, t.TempDir()), openFileCA(t, t.TempDir())
	fp := a.Fingerprint()
	if !regexp.MustCompile(`^[a-z2-7]{16}$`).MatchString(fp) {
		t.Fatalf("fingerprint %q is not 16 lower-case base32 characters", fp)
	}
	if fp != Fingerprint(a.Cert.Raw) {
		t.Fatal("the CA's fingerprint is not the fingerprint of its certificate")
	}
	if fp == b.Fingerprint() {
		t.Fatal("two CAs have the same fingerprint")
	}
	// The pin is a fixed function of the bytes: a daemon computes it on its side.
	if got := Fingerprint([]byte("abc")); got != "xj4bnp4pahh6uqkb" {
		t.Fatalf("Fingerprint(abc) = %q, want xj4bnp4pahh6uqkb", got)
	}
}

func TestServerCertNamesItsHostsAndVerifiesUnderTheCA(t *testing.T) {
	t.Parallel()
	ca := openFileCA(t, t.TempDir())
	certPEM, key, err := ca.ServerCert([]string{"broker.example.com", "127.0.0.1", "", "::1", "localhost"})
	if err != nil {
		t.Fatal(err)
	}
	cert := firstCert(t, certPEM)
	if got := strings.Join(cert.DNSNames, ","); got != "broker.example.com,localhost" {
		t.Fatalf("DNS names %q, want broker.example.com,localhost", got)
	}
	if len(cert.IPAddresses) != 2 || !cert.IPAddresses[0].Equal(net.ParseIP("127.0.0.1")) || !cert.IPAddresses[1].Equal(net.ParseIP("::1")) {
		t.Fatalf("IP addresses %v, want 127.0.0.1 and ::1", cert.IPAddresses)
	}
	if !cert.PublicKey.(ed25519.PublicKey).Equal(key.Public()) {
		t.Fatal("the returned key is not the certificate's key")
	}
	for _, host := range []string{"broker.example.com", "127.0.0.1"} {
		if _, err := cert.Verify(x509.VerifyOptions{Roots: ca.Pool(), DNSName: host, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err != nil {
			t.Errorf("does not verify for %s: %v", host, err)
		}
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: ca.Pool(), DNSName: "other.example.com"}); err == nil {
		t.Error("verifies for a host it was not issued for")
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: ca.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err == nil {
		t.Error("a server certificate verifies as a client certificate")
	}
}

func TestClientCertCarriesTheMachineAndItsKeyForADay(t *testing.T) {
	t.Parallel()
	ca, other := openFileCA(t, t.TempDir()), openFileCA(t, t.TempDir())
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	certPEM, err := ca.ClientCert("m_abc", pub)
	if err != nil {
		t.Fatal(err)
	}
	cert := firstCert(t, certPEM)
	if cert.Subject.CommonName != "m_abc" {
		t.Fatalf("common name %q, want m_abc", cert.Subject.CommonName)
	}
	if !cert.PublicKey.(ed25519.PublicKey).Equal(pub) {
		t.Fatal("the certificate does not carry the machine's key")
	}
	if left := time.Until(cert.NotAfter); left < 23*time.Hour || left > 25*time.Hour {
		t.Fatalf("valid for %v more, want 24h", left)
	}
	if cert.IsCA {
		t.Fatal("a machine certificate is a CA")
	}
	opts := x509.VerifyOptions{Roots: ca.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	if _, err := cert.Verify(opts); err != nil {
		t.Fatalf("does not verify under its CA: %v", err)
	}
	opts.Roots = other.Pool()
	if _, err := cert.Verify(opts); err == nil {
		t.Fatal("verifies under another workspace's CA")
	}
	opts.Roots, opts.KeyUsages = ca.Pool(), []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	if _, err := cert.Verify(opts); err == nil {
		t.Fatal("a machine certificate verifies as a server certificate")
	}
}

func TestClientCertSerialsDiffer(t *testing.T) {
	t.Parallel()
	ca := openFileCA(t, t.TempDir())
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	a, err := ca.ClientCert("m", pub)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ca.ClientCert("m", pub)
	if err != nil {
		t.Fatal(err)
	}
	if firstCert(t, a).SerialNumber.Cmp(firstCert(t, b).SerialNumber) == 0 {
		t.Fatal("two certificates share a serial number")
	}
}

func TestRelayTokenVerifiesWithTheCAKeyOnly(t *testing.T) {
	t.Parallel()
	ca, other := openFileCA(t, t.TempDir()), openFileCA(t, t.TempDir())
	claims := relaytoken.Claims{ID: "t1", User: "u1", Machine: "m1", Project: "p1", Sum: relaytoken.Sum([]byte("call")), ExpMs: 42}
	tok, err := ca.RelayToken(claims)
	if err != nil {
		t.Fatal(err)
	}
	got, err := relaytoken.Verify(ca.Cert.PublicKey.(ed25519.PublicKey), tok)
	if err != nil {
		t.Fatalf("the token does not verify with the CA's key: %v", err)
	}
	if got != claims {
		t.Fatalf("claims %+v, want %+v", got, claims)
	}
	if _, err := relaytoken.Verify(other.Cert.PublicKey.(ed25519.PublicKey), tok); err == nil {
		t.Fatal("the token verifies with another CA's key")
	}
}

func TestVerifyChecksTheSignatureOverTheNonce(t *testing.T) {
	t.Parallel()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	otherPub, _, _ := ed25519.GenerateKey(rand.Reader)
	nonce := NewNonce()
	sig := ed25519.Sign(priv, []byte(nonce))
	std, raw := base64.StdEncoding.EncodeToString(sig), base64.RawURLEncoding.EncodeToString(sig)
	cases := []struct {
		name  string
		pub   ed25519.PublicKey
		nonce string
		sig   string
		ok    bool
	}{
		{"standard base64", pub, nonce, std, true},
		{"url base64", pub, nonce, raw, true},
		{"another nonce", pub, nonce + "x", std, false},
		{"another key", otherPub, nonce, std, false},
		{"not base64", pub, nonce, "!!!", false},
		{"empty signature", pub, nonce, "", false},
		{"signature cut short", pub, nonce, base64.StdEncoding.EncodeToString(sig[:40]), false},
		{"signature with a byte more", pub, nonce, base64.StdEncoding.EncodeToString(append(bytes.Clone(sig), 0)), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := Verify(c.pub, c.nonce, c.sig)
			if c.ok && err != nil {
				t.Fatalf("refused a good signature: %v", err)
			}
			if !c.ok && err == nil {
				t.Fatal("accepted a bad signature")
			}
		})
	}
}
