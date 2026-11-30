// Package sealbox seals a message for one paired computer (ADR 0007). Each computer has a box key: an X25519 key its
// machine key signed. With the machine certificate the broker CA issued, any other paired computer can check whose
// key it is before sealing, so the broker carries what it cannot read. Sealing is HPKE (RFC 9180: X25519,
// HKDF-SHA256, ChaCha20-Poly1305); info names what the message is for, and opening with another info fails.
package sealbox

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hpke"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"time"
)

// keyDomain sets a box key's signature apart from everything else a machine key signs.
const keyDomain = "box-key-v1\n"

func kem() hpke.KEM { return hpke.DHKEM(ecdh.X25519()) }

// NewKey makes a box key.
func NewKey() (*ecdh.PrivateKey, error) { return ecdh.X25519().GenerateKey(rand.Reader) }

// SignKey is the machine key's word that a box key is its own.
func SignKey(machine ed25519.PrivateKey, key []byte) []byte {
	return ed25519.Sign(machine, append([]byte(keyDomain), key...))
}

// CheckSig checks that word against a machine's public key.
func CheckSig(machine ed25519.PublicKey, key, sig []byte) error {
	if len(key) != 32 || !ed25519.Verify(machine, append([]byte(keyDomain), key...), sig) {
		return errors.New("the box key is not signed by its computer")
	}
	return nil
}

// Check says whether key is the box key of the computer named machine: its certificate (DER) is from this CA and in
// date, names that computer, and its key signed the box key.
func Check(ca *x509.Certificate, machine string, cert, key, sig []byte, now time.Time) error {
	c, err := x509.ParseCertificate(cert)
	if err != nil {
		return errors.New("the computer's certificate does not parse")
	}
	if err := c.CheckSignatureFrom(ca); err != nil {
		return errors.New("the computer's certificate is not from this broker's CA")
	}
	if now.Before(c.NotBefore) || now.After(c.NotAfter) {
		return errors.New("the computer's certificate is out of date")
	}
	if machine == "" || c.Subject.CommonName != machine {
		return errors.New("the certificate is another computer's")
	}
	pub, ok := c.PublicKey.(ed25519.PublicKey)
	if !ok {
		return errors.New("the computer's key is not Ed25519")
	}
	return CheckSig(pub, key, sig)
}

// Seal seals plain for the holder of a box key.
func Seal(key []byte, info string, plain []byte) ([]byte, error) {
	pk, err := kem().NewPublicKey(key)
	if err != nil {
		return nil, err
	}
	return hpke.Seal(pk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte(info), plain)
}

// Open opens what was sealed for this box key under the same info.
func Open(key *ecdh.PrivateKey, info string, sealed []byte) ([]byte, error) {
	sk, err := hpke.NewDHKEMPrivateKey(key)
	if err != nil {
		return nil, err
	}
	return hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte(info), sealed)
}

// GrantInfo is the info a sign-in grant for one run is sealed under; KeepInfo the info a renewed login file sent
// back to its keeper is sealed under.
func GrantInfo(harness, ref string) string { return "login-grant-v1\n" + harness + "\n" + ref }
func KeepInfo(harness string) string       { return "login-keep-v1\n" + harness }

// SealCall and KeepCall are the bytes a relay token is signed over when the broker asks the computer that keeps a
// sign-in to seal it for another computer's key, or to keep a renewed login file.
func SealCall(harness, ref, machine string, key []byte) []byte {
	return []byte("login-seal\n" + harness + "\n" + ref + "\n" + machine + "\n" + hex.EncodeToString(key))
}

func KeepCall(harness string, sealed []byte) []byte {
	sum := sha256.Sum256(sealed)
	return []byte("login-keep\n" + harness + "\n" + hex.EncodeToString(sum[:]))
}
