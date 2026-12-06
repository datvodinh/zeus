package vault

import (
	"context"

	"example.com/app/services/internal/db/gen/store"
)

// valueName is what one value of a credential is sealed under: its row's name, so it cannot be moved to another.
func valueName(kind, name, env, key string) string { return kind + "/" + name + "/" + env + "/" + key }

// PutValue stores one value of a credential (a connection's), sealed on its own and addressed by its key.
func (v *Vault) PutValue(ctx context.Context, kind, name, env, key string, value []byte, hint string) error {
	sealed, err := v.key.seal(ctx, valueName(kind, name, env, key), value)
	if err != nil {
		return err
	}
	return v.q.PutCredentialValue(ctx, store.PutCredentialValueParams{Kind: kind, Name: name, Env: env, Key: key, ValueSealed: sealed, Hint: hint})
}

// Values reads every value of a credential, by key.
func (v *Vault) Values(ctx context.Context, kind, name, env string) (map[string][]byte, error) {
	rows, err := v.q.ListCredentialValuesSealed(ctx, store.ListCredentialValuesSealedParams{Kind: kind, Name: name, Env: env})
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(rows))
	for _, r := range rows {
		b, err := v.unseal(ctx, valueName(r.Kind, r.Name, r.Env, r.Key), r.ValueSealed)
		if err != nil {
			return nil, err
		}
		out[r.Key] = b
	}
	return out, nil
}

// moveValues is move for the values of connections.
func (v *Vault) moveValues(ctx context.Context) error {
	rows, err := v.q.ListAllCredentialValuesSealed(ctx)
	if err != nil {
		return err
	}
	for _, r := range rows {
		name := valueName(r.Kind, r.Name, r.Env, r.Key)
		sealed, err := v.reseal(ctx, name, r.ValueSealed)
		if err != nil || sealed == nil {
			if err != nil {
				return err
			}
			continue
		}
		if err := v.q.SetCredentialValueSealed(ctx, store.SetCredentialValueSealedParams{Kind: r.Kind, Name: r.Name, Env: r.Env, Key: r.Key, ValueSealed: sealed}); err != nil {
			return err
		}
	}
	return nil
}
