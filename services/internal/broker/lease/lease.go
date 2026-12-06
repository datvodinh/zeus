// Package lease hands out the secrets you stored for outside systems, short-lived, for one process. It is the only
// package that reads the vault. No model sign-in or key is ever in the vault: an agent runs on what its own computer
// is signed in with.
package lease

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/services/internal/broker/vault"
	"example.com/app/services/internal/db/gen/store"
)

// Leaser issues leases.
type Leaser struct {
	v *vault.Vault
}

// Keys say where the vaults' keys are. The zero value keeps each workspace's key in a file in its data folder
// (vault.key); with Addr set the keys stay in OpenBao's Transit engine, one a workspace.
type Keys struct {
	// Addr is OpenBao's address, e.g. http://openbao:8200.
	Addr string
	// TokenFile holds the broker's OpenBao token.
	TokenFile string
	// Mount is where the Transit engine is mounted.
	Mount string
}

// Open opens the vault of the workspace whose data folder is dir and wraps it.
func Open(ctx context.Context, dir, workspace string, k Keys, q *store.Queries) (*Leaser, error) {
	o := vault.Options{Dir: dir}
	if k.Addr != "" {
		o.Transit = &vault.Transit{Addr: k.Addr, TokenFile: k.TokenFile, Mount: k.Mount, Key: "broker-" + workspace}
	}
	v, err := vault.Open(ctx, o, q)
	if err != nil {
		return nil, err
	}
	return &Leaser{v: v}, nil
}

// Put stores a credential (write-only from the app).
func (l *Leaser) Put(ctx context.Context, kind, name, env, provider, value string, expires time.Time) error {
	ts := pgtype.Timestamptz{}
	if !expires.IsZero() {
		ts = pgtype.Timestamptz{Time: expires, Valid: true}
	}
	return l.v.Put(ctx, kind, name, env, provider, []byte(value), ts)
}

// Secret reads one environment secret for a task lease.
func (l *Leaser) Secret(ctx context.Context, name, env string) (string, error) {
	b, err := l.v.Get(ctx, "secret", name, env)
	return string(b), err
}

// Named reads one stored credential by kind, name and environment for a task lease.
func (l *Leaser) Named(ctx context.Context, kind, name, env string) (string, error) {
	b, err := l.v.Get(ctx, kind, name, env)
	return string(b), err
}

// PutValue stores one value of a connection (write-only from the app).
func (l *Leaser) PutValue(ctx context.Context, kind, name, env, key, value, hint string) error {
	return l.v.PutValue(ctx, kind, name, env, key, []byte(value), hint)
}

// Values reads every value of a connection for a run's lease, by the variable each reaches the run as.
func (l *Leaser) Values(ctx context.Context, kind, name, env string) (map[string]string, error) {
	m, err := l.v.Values(ctx, kind, name, env)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = string(v)
	}
	return out, nil
}
