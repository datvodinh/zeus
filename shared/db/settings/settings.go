// Package settings changes what you chose for the whole workspace: a value for each key.
package settings

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db/gen/store"
)

// The keys that more than one package changes.
const (
	Agents = "agents"
	Rules  = "policy.saved"
)

// Change keeps what fn makes of a key's value, which is empty when nobody chose one. No other change comes in between, and
// a value that could not be read is not changed.
func Change[T any](ctx context.Context, db interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}, key string, fn func(was T) (T, error),
) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		q := store.New(tx)
		b, err := q.HoldSetting(ctx, key)
		if err != nil {
			return err
		}
		var v T
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		if v, err = fn(v); err != nil {
			return err
		}
		if b, err = json.Marshal(v); err != nil {
			return err
		}
		return q.PutSetting(ctx, store.PutSettingParams{Key: key, Value: b})
	})
}
