package sealbox

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"strings"
	"testing"
	"time"
)

var now = time.Unix(1_800_000_000, 0)

type authority struct {
	cert *x509.Certificate
	key  ed25519.PrivateKey
}

func newCA(t *testing.T) authority {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "ca"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return authority{cert, priv}
}

// leaf issues a certificate for name over pub, valid from an hour before now to an hour after.
func (a authority) leaf(t *testing.T, name string, pub any) []byte {
	t.Helper()
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: name},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, a.cert, pub, a.key)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func TestSealedMessageOpensWithItsKeyAndInfo(t *testing.T) {
	t.Parallel()
	key, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	for _, plain := range [][]byte{nil, []byte("x"), bytes.Repeat([]byte("secret "), 10_000)} {
		sealed, err := Seal(key.PublicKey().Bytes(), "info", plain)
		if err != nil {
			t.Fatal(err)
		}
		if len(plain) > 16 && bytes.Contains(sealed, plain) {
			t.Fatal("the sealed bytes hold the plain text")
		}
		got, err := Open(key, "info", sealed)
		if err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("Open = %d bytes, %v; want %d bytes", len(got), err, len(plain))
		}
	}
}

func TestSealingTwiceGivesDifferentBytes(t *testing.T) {
	t.Parallel()
	key, _ := NewKey()
	a, _ := Seal(key.PublicKey().Bytes(), "i", []byte("same"))
	b, _ := Seal(key.PublicKey().Bytes(), "i", []byte("same"))
	if bytes.Equal(a, b) {
		t.Fatal("two seals of one message are the same bytes")
	}
}

func TestOpenRefusesWhatWasNotSealedForIt(t *testing.T) {
	t.Parallel()
	key, _ := NewKey()
	other, _ := NewKey()
	sealed, err := Seal(key.PublicKey().Bytes(), "info", []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	flipped := bytes.Clone(sealed)
	flipped[len(flipped)-1] ^= 1
	head := bytes.Clone(sealed)
	head[0] ^= 1
	cases := []struct {
		name string
		open func() ([]byte, error)
	}{
		{"another key", func() ([]byte, error) { return Open(other, "info", sealed) }},
		{"another info", func() ([]byte, error) { return Open(key, "info2", sealed) }},
		{"empty info", func() ([]byte, error) { return Open(key, "", sealed) }},
		{"a changed last byte", func() ([]byte, error) { return Open(key, "info", flipped) }},
		{"a changed first byte", func() ([]byte, error) { return Open(key, "info", head) }},
		{"cut short", func() ([]byte, error) { return Open(key, "info", sealed[:len(sealed)-1]) }},
		{"only the encapsulated key", func() ([]byte, error) { return Open(key, "info", sealed[:32]) }},
		{"ten bytes", func() ([]byte, error) { return Open(key, "info", sealed[:10]) }},
		{"nothing", func() ([]byte, error) { return Open(key, "info", nil) }},
		{"bytes after the end", func() ([]byte, error) { return Open(key, "info", append(bytes.Clone(sealed), 0)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got, err := tc.open(); err == nil {
				t.Fatalf("opened to %q", got)
			}
		})
	}
}

func TestSealRefusesAKeyThatIsNotX25519(t *testing.T) {
	t.Parallel()
	for _, key := range [][]byte{nil, make([]byte, 31), make([]byte, 33)} {
		if _, err := Seal(key, "info", []byte("x")); err == nil {
			t.Fatalf("sealed for a key of %d bytes", len(key))
		}
	}
}

func TestCheckSigAcceptsOnlyTheMachinesOwnWordForThatKey(t *testing.T) {
	t.Parallel()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	otherPub, _, _ := ed25519.GenerateKey(rand.Reader)
	box, _ := NewKey()
	key := box.PublicKey().Bytes()
	sig := SignKey(priv, key)
	if err := CheckSig(pub, key, sig); err != nil {
		t.Fatal(err)
	}
	otherBox, _ := NewKey()
	cases := []struct {
		name     string
		pub      ed25519.PublicKey
		key, sig []byte
	}{
		{"another computer's key", otherPub, key, sig},
		{"another box key", pub, otherBox.PublicKey().Bytes(), sig},
		{"box key of 31 bytes", pub, key[:31], SignKey(priv, key[:31])},
		{"box key of 33 bytes", pub, append(bytes.Clone(key), 0), SignKey(priv, append(bytes.Clone(key), 0))},
		{"no signature", pub, key, nil},
		{"short signature", pub, key, sig[:63]},
		{"a signature over the bare key, without the domain", pub, key, ed25519.Sign(priv, key)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := CheckSig(tc.pub, tc.key, tc.sig); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestCheckAcceptsABoxKeySignedByTheNamedComputersCertificate(t *testing.T) {
	t.Parallel()
	ca := newCA(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	box, _ := NewKey()
	key := box.PublicKey().Bytes()
	cert := ca.leaf(t, "m_1", pub)
	if err := Check(ca.cert, "m_1", cert, key, SignKey(priv, key), now); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRefusesEachBrokenLink(t *testing.T) {
	t.Parallel()
	ca, otherCA := newCA(t), newCA(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	box, _ := NewKey()
	key := box.PublicKey().Bytes()
	sig := SignKey(priv, key)
	good := ca.leaf(t, "m_1", pub)
	cases := []struct {
		name    string
		ca      *x509.Certificate
		machine string
		cert    []byte
		sig     []byte
		at      time.Time
		want    string
	}{
		{"certificate is not DER", ca.cert, "m_1", []byte("-----BEGIN CERTIFICATE-----"), sig, now, "does not parse"},
		{"certificate is empty", ca.cert, "m_1", nil, sig, now, "does not parse"},
		{"certificate cut short", ca.cert, "m_1", good[:len(good)/2], sig, now, "does not parse"},
		{"from another CA", otherCA.cert, "m_1", good, sig, now, "not from this broker's CA"},
		{"before it starts", ca.cert, "m_1", good, sig, now.Add(-2 * time.Hour), "out of date"},
		{"after it ends", ca.cert, "m_1", good, sig, now.Add(2 * time.Hour), "out of date"},
		{"names another computer", ca.cert, "m_2", good, sig, now, "another computer's"},
		{"no computer asked for", ca.cert, "", ca.leaf(t, "", pub), sig, now, "another computer's"},
		{"key is not Ed25519", ca.cert, "m_1", ca.leaf(t, "m_1", &ec.PublicKey), sig, now, "not Ed25519"},
		{"box key signed by another key", ca.cert, "m_1", good, SignKey(otherPriv, key), now, "not signed by its computer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := Check(tc.ca, tc.machine, tc.cert, key, tc.sig, tc.at)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Check = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestInfoAndCallBytesTellEveryFieldApart(t *testing.T) {
	t.Parallel()
	if GrantInfo("codex", "r1") == GrantInfo("codex", "r2") || GrantInfo("codex", "r1") == GrantInfo("gemini", "r1") {
		t.Fatal("two grants share an info")
	}
	if GrantInfo("codex", "") == KeepInfo("codex") {
		t.Fatal("a grant and a kept login share an info")
	}
	if KeepInfo("codex") == KeepInfo("gemini") {
		t.Fatal("two harnesses share a keep info")
	}
	base := string(SealCall("codex", "r1", "m1", []byte{1, 2}))
	for name, other := range map[string][]byte{
		"harness": SealCall("gemini", "r1", "m1", []byte{1, 2}),
		"ref":     SealCall("codex", "r2", "m1", []byte{1, 2}),
		"machine": SealCall("codex", "r1", "m2", []byte{1, 2}),
		"key":     SealCall("codex", "r1", "m1", []byte{1, 3}),
	} {
		if string(other) == base {
			t.Errorf("a seal call with another %s has the same bytes", name)
		}
	}
	if bytes.Equal(KeepCall("codex", []byte("a")), KeepCall("codex", []byte("b"))) ||
		bytes.Equal(KeepCall("codex", []byte("a")), KeepCall("gemini", []byte("a"))) {
		t.Fatal("two keep calls share their bytes")
	}
	if bytes.Equal(KeepCall("codex", nil), SealCall("codex", "", "", nil)) {
		t.Fatal("a keep call and a seal call share their bytes")
	}
}
