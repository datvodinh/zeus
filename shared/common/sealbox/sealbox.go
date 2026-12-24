// Package sealbox seals a message for one paired computer's box key (X25519, signed by its machine key), so the
// broker carries what it cannot read. Sealing is HPKE (RFC 9180: X25519, HKDF-SHA256, ChaCha20-Poly1305); info
// names what the message is for, and opening with another info fails.
package sealbox

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hpke"
	"crypto/rand"
	"errors"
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
