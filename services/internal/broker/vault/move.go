package vault

import (
	"context"
	"errors"
	"fmt"

	"example.com/app/services/internal/db/gen/store"
)

// move seals under the OpenBao key every value still sealed under the key file, once, when a broker that kept
// its key in a file starts with the key in OpenBao. A value it cannot open stops the start: going on would leave
// a credential nobody can read.
func (v *Vault) move(ctx context.Context) error {
	rows, err := v.q.ListCredentialsSealed(ctx)
	if err != nil {
		return err
	}
	for _, c := range rows {
		sealed, err := v.reseal(ctx, c.Kind+"/"+c.Name+"/"+c.Env, c.ValueSealed)
		if err != nil {
			return err
		}
		if sealed == nil {
			continue
		}
		if err := v.q.SetCredentialSealed(ctx, store.SetCredentialSealedParams{Kind: c.Kind, Name: c.Name, Env: c.Env, ValueSealed: sealed}); err != nil {
			return err
		}
	}
	return v.moveValues(ctx)
}

// reseal opens a value sealed under the key file and seals it under the OpenBao key; nil when it already is.
func (v *Vault) reseal(ctx context.Context, name string, sealed []byte) ([]byte, error) {
	if isTransit(sealed) {
		return nil, nil
	}
	if v.old == nil {
		return nil, errors.New("credentials are sealed under vault.key and the data folder has none: put the file back to move them to OpenBao")
	}
	plain, err := v.old.open(ctx, name, sealed)
	if err != nil {
		return nil, fmt.Errorf("open %s with vault.key: %w", name, err)
	}
	out, err := v.key.seal(ctx, name, plain)
	if err != nil {
		return nil, fmt.Errorf("seal %s: %w", name, err)
	}
	return out, nil
}
