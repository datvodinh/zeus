package vault

import (
	"context"
	"fmt"
)

// Vault is a workspace's values in OpenBao.
type Vault struct{ kv *KV }

// Open checks that the workspace's part of the store answers, so a wrong token or policy stops the start.
func Open(ctx context.Context, kv *KV) (*Vault, error) {
	if err := kv.Check(ctx); err != nil {
		return nil, fmt.Errorf("openbao key-value store %s/%s: %w", kv.Mount, kv.Prefix, err)
	}
	return &Vault{kv: kv}, nil
}

// pathOf is where a credential's values are: a connector's under connectors/<name>, the GitHub token on its own.
func pathOf(kind, name string) (string, error) {
	switch kind {
	case "connection":
		return "connectors/" + name, nil
	case "github_token":
		return "github-token", nil
	}
	return "", fmt.Errorf("no values are kept for a credential of kind %q", kind)
}

// Put writes a credential's values whole: a key left out is gone.
func (v *Vault) Put(ctx context.Context, kind, name string, values map[string]string) error {
	p, err := pathOf(kind, name)
	if err != nil {
		return err
	}
	return v.kv.Put(ctx, p, values)
}

// Values reads a credential's values by key; empty when it has none.
func (v *Vault) Values(ctx context.Context, kind, name string) (map[string]string, error) {
	p, err := pathOf(kind, name)
	if err != nil {
		return nil, err
	}
	m, err := v.kv.Get(ctx, p)
	if m == nil && err == nil {
		m = map[string]string{}
	}
	return m, err
}

// Delete removes a credential's values with every version OpenBao kept.
func (v *Vault) Delete(ctx context.Context, kind, name string) error {
	p, err := pathOf(kind, name)
	if err != nil {
		return err
	}
	return v.kv.Delete(ctx, p)
}
