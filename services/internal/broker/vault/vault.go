// Package vault seals and opens stored secrets with the workspace's key: a key file in the data folder
// (AES-256-GCM), or a key that stays in OpenBao's Transit engine. Only lease may import it (depguard).
package vault

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/services/internal/db/gen/store"
)

// Vault seals credential values and keeps them in the database.
type Vault struct {
	// key seals new values and opens the ones it sealed.
	key sealer
	// old opens values sealed under the key file before the key moved to OpenBao; nil when there is none.
	old *fileKey
	q   *store.Queries
}

// sealer seals one value bound to the name of its row, so a sealed value cannot be moved to another row.
type sealer interface {
	seal(ctx context.Context, name string, plain []byte) ([]byte, error)
	open(ctx context.Context, name string, sealed []byte) ([]byte, error)
}

// Options say where a workspace's key is.
type Options struct {
	// Dir is the workspace's data folder: vault.key is here when the key is a file.
	Dir string
	// Transit keeps the key in OpenBao instead; nil keeps it in the file.
	Transit *Transit
}

// Open opens the vault of one workspace. With the key in a file it loads or creates Dir/vault.key. With the key in
// OpenBao it checks that the key answers, then moves every value still sealed under the file to it.
func Open(ctx context.Context, o Options, q *store.Queries) (*Vault, error) {
	if o.Transit == nil {
		k, err := loadFileKey(o.Dir, true)
		if err != nil {
			return nil, err
		}
		return &Vault{key: k, q: q}, nil
	}
	old, err := loadFileKey(o.Dir, false)
	if err != nil {
		return nil, err
	}
	v := &Vault{key: o.Transit, old: old, q: q}
	if err := o.Transit.check(ctx); err != nil {
		return nil, fmt.Errorf("openbao transit key %q: %w", o.Transit.Key, err)
	}
	if err := v.move(ctx); err != nil {
		return nil, err
	}
	return v, nil
}

// unseal opens a stored value with the key that sealed it.
func (v *Vault) unseal(ctx context.Context, name string, sealed []byte) ([]byte, error) {
	if v.old != nil && !isTransit(sealed) {
		return v.old.open(ctx, name, sealed)
	}
	return v.key.open(ctx, name, sealed)
}

// Put stores a credential.
func (v *Vault) Put(ctx context.Context, kind, name, env, provider string, value []byte, expires pgtype.Timestamptz) error {
	sealed, err := v.key.seal(ctx, kind+"/"+name+"/"+env, value)
	if err != nil {
		return err
	}
	return v.q.PutCredential(ctx, store.PutCredentialParams{
		Kind: kind, Name: name, Env: env, Provider: provider, ValueSealed: sealed, ExpiresAt: expires,
	})
}

// Get reads one credential's plaintext.
func (v *Vault) Get(ctx context.Context, kind, name, env string) ([]byte, error) {
	c, err := v.q.GetCredentialSealed(ctx, store.GetCredentialSealedParams{Kind: kind, Name: name, Env: env})
	if err != nil {
		return nil, err
	}
	return v.unseal(ctx, c.Kind+"/"+c.Name+"/"+c.Env, c.ValueSealed)
}

// Find reads the newest credential of a kind for a provider.
func (v *Vault) Find(ctx context.Context, kind, provider string) ([]byte, error) {
	c, err := v.q.FindCredentialSealed(ctx, store.FindCredentialSealedParams{Kind: kind, Provider: provider})
	if err != nil {
		return nil, err
	}
	return v.unseal(ctx, c.Kind+"/"+c.Name+"/"+c.Env, c.ValueSealed)
}

// FindNamed is Find plus the credential's name and environment, for lease records.
func (v *Vault) FindNamed(ctx context.Context, kind, provider string) (name, env string, value []byte, err error) {
	c, err := v.q.FindCredentialSealed(ctx, store.FindCredentialSealedParams{Kind: kind, Provider: provider})
	if err != nil {
		return "", "", nil, err
	}
	value, err = v.unseal(ctx, c.Kind+"/"+c.Name+"/"+c.Env, c.ValueSealed)
	return c.Name, c.Env, value, err
}
