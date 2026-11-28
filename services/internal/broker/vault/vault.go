// Package vault seals and opens stored secrets with the broker key (AES-256-GCM).
// Only lease may import it (depguard). A KMS-wrapped data key replaces the file key in production.
package vault

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/services/internal/broker/db/gen/store"
)

// Vault holds the data key.
type Vault struct {
	aead cipher.AEAD
	q    *store.Queries
}

// Open loads (or creates) the 32-byte key file in dir.
func Open(dir string, q *store.Queries) (*Vault, error) {
	path := filepath.Join(dir, "vault.key")
	key, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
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
	} else if err != nil {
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
	return &Vault{aead: aead, q: q}, nil
}

// Seal encrypts a value, binding it to its name.
func (v *Vault) Seal(name string, plain []byte) []byte {
	nonce := make([]byte, v.aead.NonceSize())
	_, _ = rand.Read(nonce)
	return v.aead.Seal(nonce, nonce, plain, []byte(name))
}

// OpenSealed decrypts a value sealed for name.
func (v *Vault) OpenSealed(name string, sealed []byte) ([]byte, error) {
	n := v.aead.NonceSize()
	if len(sealed) < n {
		return nil, errors.New("sealed value too short")
	}
	return v.aead.Open(nil, sealed[:n], sealed[n:], []byte(name))
}

// Put stores a credential.
func (v *Vault) Put(ctx context.Context, kind, name, env, provider string, value []byte, expires pgtype.Timestamptz) error {
	return v.q.PutCredential(ctx, store.PutCredentialParams{
		Kind: kind, Name: name, Env: env, Provider: provider,
		ValueSealed: v.Seal(kind+"/"+name+"/"+env, value), ExpiresAt: expires,
	})
}

// Get reads one credential's plaintext.
func (v *Vault) Get(ctx context.Context, kind, name, env string) ([]byte, error) {
	c, err := v.q.GetCredentialSealed(ctx, store.GetCredentialSealedParams{Kind: kind, Name: name, Env: env})
	if err != nil {
		return nil, err
	}
	return v.OpenSealed(c.Kind+"/"+c.Name+"/"+c.Env, c.ValueSealed)
}

// Find reads the newest credential of a kind for a provider.
func (v *Vault) Find(ctx context.Context, kind, provider string) ([]byte, error) {
	c, err := v.q.FindCredentialSealed(ctx, store.FindCredentialSealedParams{Kind: kind, Provider: provider})
	if err != nil {
		return nil, err
	}
	return v.OpenSealed(c.Kind+"/"+c.Name+"/"+c.Env, c.ValueSealed)
}

// FindNamed is Find plus the credential's name and environment, for lease records.
func (v *Vault) FindNamed(ctx context.Context, kind, provider string) (name, env string, value []byte, err error) {
	c, err := v.q.FindCredentialSealed(ctx, store.FindCredentialSealedParams{Kind: kind, Provider: provider})
	if err != nil {
		return "", "", nil, err
	}
	value, err = v.OpenSealed(c.Kind+"/"+c.Name+"/"+c.Env, c.ValueSealed)
	return c.Name, c.Env, value, err
}
