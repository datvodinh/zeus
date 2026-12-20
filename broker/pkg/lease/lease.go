// Package lease hands out the secrets you stored for outside systems, short-lived, for one process. It is the only
// package that reads the vault: the values are in OpenBao's key-value store, which a broker needs. No model sign-in
// or key is ever there: an agent runs on what its own computer is signed in with.
package lease

import (
	"context"
	"database/sql"
	"errors"

	"example.com/app/broker/pkg/vault"
)

// Leaser issues leases. Its zero value stores and reads nothing: a broker built to start without OpenBao (a test's).
type Leaser struct {
	v *vault.Vault
}

// Keys say where OpenBao is: its key-value store keeps each workspace's values, and its Transit engine the keys that
// seal the broker's own key files and, for a broker before, the values it kept in Postgres.
type Keys struct {
	// Addr is OpenBao's address, e.g. http://openbao:8200.
	Addr string
	// TokenFile holds the broker's OpenBao token.
	TokenFile string
	// Mount is where the Transit engine is mounted.
	Mount string
	// KV is where the key-value store (KV v2) is mounted.
	KV string
}

// errNoBao is why a workspace cannot open without OpenBao.
var errNoBao = errors.New("OpenBao is required (-bao, BROKER_BAO_ADDR): the values of connectors are kept in its key-value store")

func (k Keys) kv(workspace string) *vault.KV {
	mount := k.KV
	if mount == "" {
		mount = "secret"
	}
	return &vault.KV{Addr: k.Addr, TokenFile: k.TokenFile, Mount: mount, Prefix: "workspaces/" + workspace}
}

func (k Keys) transit(workspace string) *vault.Transit {
	return &vault.Transit{Addr: k.Addr, TokenFile: k.TokenFile, Mount: k.Mount, Key: "broker-" + workspace}
}

// Sealer seals one of the broker's own key files (the blob store's key, the setup token) with the workspace's key
// in OpenBao, bound to the file's name. Nil when the keys are not in OpenBao.
func (k Keys) Sealer(workspace, name string) *Sealer {
	if k.Addr == "" {
		return nil
	}
	return &Sealer{t: k.transit(workspace), name: name}
}

// Sealer seals a small value, such as a key file, with a workspace's OpenBao key; the caller keeps what it returns.
type Sealer struct {
	t    *vault.Transit
	name string
}

func (s *Sealer) Seal(ctx context.Context, plain []byte) ([]byte, error) {
	return s.t.Seal(ctx, s.name, plain)
}

func (s *Sealer) Open(ctx context.Context, sealed []byte) ([]byte, error) {
	return s.t.Open(ctx, s.name, sealed)
}

// Open opens a workspace's values in OpenBao, and refuses without it.
func Open(ctx context.Context, workspace string, k Keys) (*Leaser, error) {
	if k.Addr == "" {
		return nil, errNoBao
	}
	v, err := vault.Open(ctx, k.kv(workspace))
	if err != nil {
		return nil, err
	}
	return &Leaser{v: v}, nil
}

// Move moves the values a broker before kept sealed in the workspace's Postgres into OpenBao, once, before the
// migration that drops their columns (db.Step). dir is the workspace's data folder, where vault.key may be.
func Move(ctx context.Context, db *sql.DB, workspace, dir string, k Keys) (keyFileGone bool, err error) {
	if k.Addr == "" {
		return false, errNoBao
	}
	return vault.Move(ctx, db, vault.Sealed{Dir: dir, Transit: k.transit(workspace)}, k.kv(workspace))
}

// On says whether the leaser has a vault: without one, no value is kept.
func (l *Leaser) On() bool { return l.v != nil }

// Named reads a credential that is one value, the GitHub token, for a lease.
func (l *Leaser) Named(ctx context.Context, kind, name string) (string, error) {
	if l.v == nil {
		return "", errNoBao
	}
	m, err := l.v.Values(ctx, kind, name)
	if err != nil {
		return "", err
	}
	v, ok := m["token"]
	if !ok {
		return "", errors.New("no such credential")
	}
	return v, nil
}

// PutNamed stores a credential that is one value (write-only from the app).
func (l *Leaser) PutNamed(ctx context.Context, kind, name, value string) error {
	if l.v == nil {
		return errNoBao
	}
	return l.v.Put(ctx, kind, name, map[string]string{"token": value})
}

// SetValues stores a connection's values whole, by the variable each reaches a run as.
func (l *Leaser) SetValues(ctx context.Context, kind, name string, values map[string]string) error {
	if l.v == nil {
		return errNoBao
	}
	return l.v.Put(ctx, kind, name, values)
}

// ErrChanged is a save refused because someone else saved the same credential's values meanwhile.
var ErrChanged = vault.ErrChanged

// ValuesAt reads a connection's values and the version they are at, for SetValuesAt.
func (l *Leaser) ValuesAt(ctx context.Context, kind, name string) (map[string]string, int, error) {
	if l.v == nil {
		return nil, 0, errNoBao
	}
	return l.v.ValuesAt(ctx, kind, name)
}

// SetValuesAt stores a connection's values whole if they are still at version, else ErrChanged.
func (l *Leaser) SetValuesAt(ctx context.Context, kind, name string, values map[string]string, version int) error {
	if l.v == nil {
		return errNoBao
	}
	return l.v.PutAt(ctx, kind, name, values, version)
}

// Values reads every value of a connection for a run's lease, by the variable each reaches the run as.
func (l *Leaser) Values(ctx context.Context, kind, name string) (map[string]string, error) {
	if l.v == nil {
		return nil, errNoBao
	}
	return l.v.Values(ctx, kind, name)
}

// Delete removes a credential's values.
func (l *Leaser) Delete(ctx context.Context, kind, name string) error {
	if l.v == nil {
		return errNoBao
	}
	return l.v.Delete(ctx, kind, name)
}

// Stored names a credential whose values a workspace keeps in OpenBao.
type Stored = vault.Credential

// Drop deletes the values a removed workspace kept in OpenBao: each credential named, with every version.
func (k Keys) Drop(ctx context.Context, workspace string, creds []Stored) error {
	if k.Addr == "" {
		return nil
	}
	return vault.Drop(ctx, k.kv(workspace), creds)
}
