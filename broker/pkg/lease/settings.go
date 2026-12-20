package lease

import (
	"context"

	"example.com/app/broker/pkg/vault"
)

// Settings is the broker's own secret in OpenBao (secret/broker, whose keys the Agent writes out as its environment
// file), which the broker may read and, for the GitHub App the owner makes in the app, patch.
type Settings struct{ kv *vault.KV }

// Settings is the broker's own secret on these keys' OpenBao.
func (k Keys) Settings() *Settings {
	return &Settings{kv: k.kv("")}
}

// CanPatch says whether the broker's policy lets it patch its settings.
func (s *Settings) CanPatch(ctx context.Context) error { return s.kv.CanPatchBroker(ctx) }

// Patch merges values into the settings, leaving the other keys as they are.
func (s *Settings) Patch(ctx context.Context, values map[string]string) error {
	return s.kv.PatchBroker(ctx, values)
}
