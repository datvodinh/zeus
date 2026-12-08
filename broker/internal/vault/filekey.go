package vault

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
)

// fileKey is the key kept in the data folder: vault.key, 32 random bytes, AES-256-GCM.
type fileKey struct{ aead cipher.AEAD }

// loadFileKey reads dir/vault.key. A missing file is made when create is set, and is no key (nil) otherwise.
func loadFileKey(dir string, create bool) (*fileKey, error) {
	path := filepath.Join(dir, "vault.key")
	key, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist) && !create:
		return nil, nil //nolint:nilnil // no key file is not an error: the key is in OpenBao
	case errors.Is(err, os.ErrNotExist):
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, key, 0o600); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	}
	if len(key) != 32 {
		return nil, errors.New("vault.key must be 32 bytes")
	}
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	return &fileKey{aead: aead}, nil
}

func (k *fileKey) seal(_ context.Context, name string, plain []byte) ([]byte, error) {
	nonce := make([]byte, k.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return k.aead.Seal(nonce, nonce, plain, []byte(name)), nil
}

func (k *fileKey) open(_ context.Context, name string, sealed []byte) ([]byte, error) {
	n := k.aead.NonceSize()
	if len(sealed) < n {
		return nil, errors.New("sealed value too short")
	}
	return k.aead.Open(nil, sealed[:n], sealed[n:], []byte(name))
}
