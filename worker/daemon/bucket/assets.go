package bucket

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"

	"example.com/app/project/assets"
	"example.com/app/shared/seam"
)

// Broker writes the projects' assets for the computer that holds the project: no computer's keys write them.
type Broker interface {
	PromoteAsset(ctx context.Context, project, key, p, sum string) (int64, error)
	RemoveAsset(ctx context.Context, project, p string) error
	Unstage(ctx context.Context, key string) error
}

// Assets is the projects' assets for the project side on this computer: it reads them with this computer's keys,
// and the broker writes them, a new file from this computer's staging folder.
type Assets struct {
	*Store
	Broker Broker
}

// Put stages r and has the broker copy it to p of project.
func (a *Assets) Put(ctx context.Context, project, p string, r io.Reader, _ int64, typ string) error {
	body, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	key, sum, err := a.stage(ctx, project, "put-"+hex.EncodeToString(raw), p, body, typ)
	if err != nil {
		return err
	}
	if _, err := a.Promote(ctx, project, key, p, sum); err != nil {
		_ = a.unstage(context.WithoutCancel(ctx), key)
		return err
	}
	return nil
}

// Delete has the broker remove p of project.
func (a *Assets) Delete(ctx context.Context, project, p string) error {
	return a.Broker.RemoveAsset(ctx, project, p)
}

// Promote has the broker copy the staged file key to p of project: assets.ErrStale when it no longer hashes to sum.
func (a *Assets) Promote(ctx context.Context, project, key, p, sum string) (int64, error) {
	n, err := a.Broker.PromoteAsset(ctx, project, key, p, sum)
	if errors.Is(err, seam.ErrStale) {
		return 0, assets.ErrStale
	}
	return n, err
}

// Unstage has the broker remove a staged file: a proposal's is in the staging folder of the computer that made it.
func (a *Assets) Unstage(ctx context.Context, key string) error {
	return a.Broker.Unstage(ctx, key)
}
