// Package vault seals and opens stored secrets with the workspace's key: a key file in the data folder
// (AES-256-GCM), or a key that stays in OpenBao's Transit engine. Only lease may import it (depguard).
package vault

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/db/gen/store"
)

// Vault seals credential values and keeps them in the database.
type Vault struct {
	// key seals new values and opens the ones it sealed.
	key sealer
	// old opens values sealed under the key file before the key moved to OpenBao; nil when there is none.
	old *fileKey
	q   *store.Queries
	// keyFileGone: vault.key sealed nothing left at this start, so it was deleted.
	keyFileGone bool
}

// RemovedKeyFile says this start moved every value to OpenBao and deleted vault.key, its last copy on disk.
func (v *Vault) RemovedKeyFile() bool { return v.keyFileGone }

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
// OpenBao it checks that the key answers, then moves every value still sealed under the file to it. Either way it
// reseals, once, each value still sealed under the name its row had when credentials had an environment.
func Open(ctx context.Context, o Options, q *store.Queries) (*Vault, error) {
	if o.Transit == nil {
		k, err := loadFileKey(o.Dir, true)
		if err != nil {
			return nil, err
		}
		v := &Vault{key: k, q: q}
		if q == nil {
			return v, nil
		}
		err = v.move(ctx)
		return v, err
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
	if old != nil {
		if err := os.Remove(filepath.Join(o.Dir, "vault.key")); err != nil {
			return nil, err
		}
		v.old, v.keyFileGone = nil, true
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
func (v *Vault) Put(ctx context.Context, kind, name, provider string, value []byte, expires pgtype.Timestamptz) error {
	sealed, err := v.key.seal(ctx, kind+"/"+name, value)
	if err != nil {
		return err
	}
	return v.q.PutCredential(ctx, store.PutCredentialParams{
		Kind: kind, Name: name, Provider: provider, ValueSealed: sealed, ExpiresAt: expires,
	})
}

// Get reads one credential's plaintext.
func (v *Vault) Get(ctx context.Context, kind, name string) ([]byte, error) {
	c, err := v.q.GetCredentialSealed(ctx, store.GetCredentialSealedParams{Kind: kind, Name: name})
	if err != nil {
		return nil, err
	}
	return v.unseal(ctx, c.Kind+"/"+c.Name, c.ValueSealed)
}
