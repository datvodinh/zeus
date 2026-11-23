// Package lease hands out short-lived credentials for one process. It is the only package that reads the vault.
package lease

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/services/internal/broker/store"
	"example.com/app/services/internal/broker/vault"
)

// Leaser issues leases.
type Leaser struct {
	v *vault.Vault
}

// Open opens the vault in dir and wraps it.
func Open(dir string, q *store.Queries) (*Leaser, error) {
	v, err := vault.Open(dir, q)
	if err != nil {
		return nil, err
	}
	return &Leaser{v: v}, nil
}

// Grant is env for one process.
type Grant struct {
	Env     map[string]string
	Login   string
	Expires time.Time
	// The stored credential behind it (empty for the machine's own sign-in), for the lease record.
	Kind, Name, CredEnv string
}

// ErrNoLogin means no subscription token or key is stored; the machine's own login is used.
var ErrNoLogin = errors.New("no login stored")

// ModelLogin returns the env a harness needs for its provider, subscription first, then the API key.
// The Claude token goes only to Claude Code processes.
func (l *Leaser) ModelLogin(ctx context.Context, harness string, useAPIKey bool) (Grant, error) {
	exp := time.Now().Add(time.Hour)
	switch harness {
	case "claude-code":
		if !useAPIKey {
			// Subscription first: the stored token, else the machine's own sign-in.
			if tok, err := l.v.Get(ctx, "claude_token", "claude", ""); err == nil {
				return Grant{Env: map[string]string{"CLAUDE_CODE_OAUTH_TOKEN": string(tok)}, Login: "subscription", Expires: exp, Kind: "claude_token", Name: "claude"}, nil
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return Grant{}, err
			}
			break
		}
		if name, env, key, err := l.v.FindNamed(ctx, "api_key", "anthropic"); err == nil {
			return Grant{Env: map[string]string{"ANTHROPIC_API_KEY": string(key)}, Login: "api_key", Expires: exp, Kind: "api_key", Name: name, CredEnv: env}, nil
		}
	case "computer-use":
		// The daemon's own agent calls the Messages API: an API key only, never the Claude subscription token.
		if name, env, key, err := l.v.FindNamed(ctx, "api_key", "anthropic"); err == nil {
			return Grant{Env: map[string]string{"ANTHROPIC_API_KEY": string(key)}, Login: "api_key", Expires: exp, Kind: "api_key", Name: name, CredEnv: env}, nil
		}
	case "codex":
		if useAPIKey {
			if name, env, key, err := l.v.FindNamed(ctx, "api_key", "openai"); err == nil {
				return Grant{Env: map[string]string{"OPENAI_API_KEY": string(key)}, Login: "api_key", Expires: exp, Kind: "api_key", Name: name, CredEnv: env}, nil
			}
		}
	case "gemini-cli":
		if name, env, key, err := l.v.FindNamed(ctx, "api_key", "google"); err == nil {
			return Grant{Env: map[string]string{"GEMINI_API_KEY": string(key)}, Login: "api_key", Expires: exp, Kind: "api_key", Name: name, CredEnv: env}, nil
		}
	case "grok-build":
		if useAPIKey {
			if name, env, key, err := l.v.FindNamed(ctx, "api_key", "xai"); err == nil {
				return Grant{Env: map[string]string{"XAI_API_KEY": string(key)}, Login: "api_key", Expires: exp, Kind: "api_key", Name: name, CredEnv: env}, nil
			}
		}
	}
	// The machine's own sign-in (a subscription) is used.
	return Grant{Env: map[string]string{}, Login: "subscription", Expires: exp}, ErrNoLogin
}

// HasAPIKey says whether a fallback key exists for a provider.
func (l *Leaser) HasAPIKey(ctx context.Context, provider string) bool {
	_, err := l.v.Find(ctx, "api_key", provider)
	return err == nil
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
