package blob

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// KeySealer seals the store key with a key that stays in a key manager (OpenBao's Transit engine). With one, the
// folder holds only blob.key.sealed and the store key is in memory only.
type KeySealer interface {
	Seal(ctx context.Context, plain []byte) ([]byte, error)
	Open(ctx context.Context, sealed []byte) ([]byte, error)
}

const (
	keyFile    = "blob.key"
	sealedFile = "blob.key.sealed"
)

// OpenSealed is Open with the store key sealed by ks: an existing blob.key is sealed, checked and removed.
func OpenSealed(ctx context.Context, dir string, ks KeySealer) (*Store, error) {
	objs, err := openDisk(dir)
	if err != nil {
		return nil, err
	}
	key, err := loadKey(ctx, dir, ks)
	if err != nil {
		return nil, err
	}
	return &Store{objs: objs, key: key}, nil
}

// loadKey loads the store key in dir, sealed by ks when it is not nil. A key is made only when there is none at all:
// with a sealed key that cannot be opened it fails, since a new key opens none of the old blobs.
func loadKey(ctx context.Context, dir string, ks KeySealer) ([]byte, error) {
	plainPath, sealedPath := filepath.Join(dir, keyFile), filepath.Join(dir, sealedFile)
	sealed, err := os.ReadFile(sealedPath)
	switch {
	case err == nil && ks == nil:
		return nil, errors.New("blob.key is sealed in OpenBao (blob.key.sealed): start the broker with -bao")
	case err == nil:
		return openSealed(ctx, ks, sealed, plainPath)
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}
	key, err := os.ReadFile(plainPath)
	fresh := errors.Is(err, os.ErrNotExist)
	if fresh {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if len(key) != 32 {
		return nil, errors.New("blob.key must be 32 bytes")
	}
	if ks == nil {
		if fresh {
			return key, os.WriteFile(plainPath, key, 0o600)
		}
		return key, nil
	}
	return key, sealKey(ctx, ks, key, sealedPath, plainPath)
}

// openSealed opens the sealed key, and ends a move that stopped before it removed the plain one.
func openSealed(ctx context.Context, ks KeySealer, sealed []byte, plainPath string) ([]byte, error) {
	key, err := ks.Open(ctx, sealed)
	if err != nil {
		return nil, fmt.Errorf("open blob.key.sealed through OpenBao: %w", err)
	}
	if len(key) != 32 {
		return nil, errors.New("blob.key.sealed does not hold a 32-byte key")
	}
	plain, err := os.ReadFile(plainPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return key, nil
	case err != nil:
		return nil, err
	case !bytes.Equal(plain, key):
		return nil, errors.New("blob.key and blob.key.sealed hold different keys: keep the one that opens the blobs and remove the other")
	}
	return key, os.Remove(plainPath)
}

// sealKey writes key sealed, reads it back through ks and, once it opens to the same key, removes the plain file.
func sealKey(ctx context.Context, ks KeySealer, key []byte, sealedPath, plainPath string) error {
	sealed, err := ks.Seal(ctx, key)
	if err != nil {
		return fmt.Errorf("seal blob.key through OpenBao: %w", err)
	}
	tmp := sealedPath + ".tmp"
	if err := os.WriteFile(tmp, sealed, 0o600); err != nil {
		return err
	}
	back, err := os.ReadFile(tmp)
	if err == nil {
		back, err = ks.Open(ctx, back)
	}
	if err != nil || !bytes.Equal(back, key) {
		_ = os.Remove(tmp)
		return fmt.Errorf("blob.key does not open again from OpenBao: %w", err)
	}
	if err := os.Rename(tmp, sealedPath); err != nil {
		return err
	}
	if err := os.Remove(plainPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
