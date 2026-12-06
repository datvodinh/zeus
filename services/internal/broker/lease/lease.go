// Package lease hands out short-lived credentials for one process. It is the only package that reads the vault.
package lease

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/services/internal/broker/vault"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/seam"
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

// Grant is env for one process.
type Grant = seam.Grant

// ErrNoLogin means no subscription token or key is stored; the machine's own login is used.
var ErrNoLogin = seam.ErrNoLogin

// keyEnv is the variable each provider's key goes in for harnesses that take any provider (OpenCode).
var keyEnv = map[string]string{
	"anthropic": "ANTHROPIC_API_KEY", "openai": "OPENAI_API_KEY", "openrouter": "OPENROUTER_API_KEY",
	"google": "GOOGLE_GENERATIVE_AI_API_KEY", "xai": "XAI_API_KEY", "groq": "GROQ_API_KEY", "deepseek": "DEEPSEEK_API_KEY",
	"mistral": "MISTRAL_API_KEY", "opencode": "OPENCODE_API_KEY",
}

// ModelLogin returns the env a harness needs for its provider when it runs on an API key. A subscription sign-in is
// never here: one of your computers keeps it (logins), or the machine uses its own. OpenCode takes the key of the
// provider its model names ("openrouter/…"); its free models need none.
func (l *Leaser) ModelLogin(ctx context.Context, harness, model string, useAPIKey bool) (Grant, error) {
	exp := time.Now().Add(time.Hour)
	switch harness {
	case "claude-code":
		if !useAPIKey {
			// Subscription first: the shared sign-in a computer keeps, else the machine's own.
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
	case "opencode":
		// On an OpenAI model the machine's ChatGPT sign-in through OpenCode comes first; never the Claude subscription.
		provider, _, _ := strings.Cut(model, "/")
		if provider == "openai" && !useAPIKey {
			break
		}
		if v := keyEnv[provider]; v != "" {
			if name, env, key, err := l.v.FindNamed(ctx, "api_key", provider); err == nil {
				return Grant{Env: map[string]string{v: string(key)}, Login: "api_key", Expires: exp, Kind: "api_key", Name: name, CredEnv: env}, nil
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

// ProviderKeys is every stored provider key in the variable OpenCode reads it from, so its model list shows each
// provider you can run.
func (l *Leaser) ProviderKeys(ctx context.Context) map[string]string {
	out := map[string]string{}
	for provider, v := range keyEnv {
		if _, _, key, err := l.v.FindNamed(ctx, "api_key", provider); err == nil {
			out[v] = string(key)
		}
	}
	return out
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
