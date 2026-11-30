package keystore

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"

	"example.com/app/services/internal/common/sealbox"
)

// LoadOrCreate returns the machine key, creating it on first use. The file is readable only by its owner.
// (The OS keystore backends come with the desktop builds; the file stays the fallback on servers.)
func LoadOrCreate(dir string) (ed25519.PrivateKey, error) {
	path := filepath.Join(dir, "machine.key")
	if b, err := os.ReadFile(path); err == nil {
		blk, _ := pem.Decode(b)
		if blk == nil {
			return nil, errors.New("machine.key is not PEM")
		}
		k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
		if err != nil {
			return nil, err
		}
		ek, ok := k.(ed25519.PrivateKey)
		if !ok {
			return nil, errors.New("machine.key is not Ed25519")
		}
		return ek, nil
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		return nil, err
	}
	return priv, nil
}

// LoadOrCreateBox returns the key this computer takes sealed messages on (X25519), creating it on first use.
func LoadOrCreateBox(dir string) (*ecdh.PrivateKey, error) {
	path := filepath.Join(dir, "box.key")
	if b, err := os.ReadFile(path); err == nil {
		return ecdh.X25519().NewPrivateKey(b)
	}
	k, err := sealbox.NewKey()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, k.Bytes(), 0o600); err != nil {
		return nil, err
	}
	return k, nil
}
