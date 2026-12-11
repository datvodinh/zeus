package workspaces

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"example.com/app/broker/internal/server"
	"example.com/app/shared/common/ids"
)

const tokenFile = "owner-setup-token" //nolint:gosec // G101: a file name, not a credential

// tokenSealer keeps the setup token sealed by OpenBao (lease.Sealer).
type tokenSealer interface {
	Seal(ctx context.Context, plain []byte) ([]byte, error)
	Open(ctx context.Context, sealed []byte) ([]byte, error)
}

// tokenSealerFor is the home workspace's key in OpenBao, or nil when the broker has no -bao.
func tokenSealerFor(cfg *server.Config, home string) tokenSealer {
	if s := cfg.VaultKeys.Sealer(home, tokenFile); s != nil {
		return s
	}
	return nil
}

// openSetupToken is the first workspace's setup token, made on the first start. With ks it is kept sealed and a
// plain one from before is sealed and removed. Once the workspace has an owner it is deleted and never made again.
func openSetupToken(ctx context.Context, dir string, ks tokenSealer, owned bool) (string, error) {
	plainPath, sealedPath := filepath.Join(dir, tokenFile), filepath.Join(dir, tokenFile+".sealed")
	if owned {
		dropSetupToken(dir)
		return "", nil
	}
	if ks == nil {
		return readOrCreate(plainPath, ids.Token(12))
	}
	if b, err := os.ReadFile(sealedPath); err == nil {
		tok, err := ks.Open(ctx, b)
		if err != nil {
			return "", fmt.Errorf("open %s.sealed through OpenBao: %w", tokenFile, err)
		}
		_ = os.Remove(plainPath)
		return string(tok), nil
	}
	tok := ids.Token(12)
	if b, err := os.ReadFile(plainPath); err == nil {
		tok = strings.TrimSpace(string(b))
	}
	sealed, err := ks.Seal(ctx, []byte(tok))
	if err != nil {
		return "", fmt.Errorf("seal %s through OpenBao: %w", tokenFile, err)
	}
	if err := os.WriteFile(sealedPath, sealed, 0o600); err != nil {
		return "", err
	}
	if back, err := ks.Open(ctx, sealed); err != nil || string(back) != tok {
		_ = os.Remove(sealedPath)
		return "", fmt.Errorf("%s does not open again from OpenBao: %w", tokenFile, err)
	}
	_ = os.Remove(plainPath)
	return tok, nil
}

// readSetupToken reads the setup token for the operator's commands; it never makes one.
func readSetupToken(ctx context.Context, dir string, ks tokenSealer) (string, error) {
	if b, err := os.ReadFile(filepath.Join(dir, tokenFile+".sealed")); err == nil {
		if ks == nil {
			return "", errors.New("the setup token is sealed in OpenBao: run this with the broker's -bao settings")
		}
		tok, err := ks.Open(ctx, b)
		return string(tok), err
	}
	b, err := os.ReadFile(filepath.Join(dir, tokenFile))
	return strings.TrimSpace(string(b)), err
}

// dropSetupToken deletes the token once the workspace it claims has an owner.
func dropSetupToken(dir string) {
	_ = os.Remove(filepath.Join(dir, tokenFile))
	_ = os.Remove(filepath.Join(dir, tokenFile+".sealed"))
}

func readOrCreate(path, fresh string) (string, error) {
	if b, err := os.ReadFile(path); err == nil {
		return strings.TrimSpace(string(b)), nil
	}
	if err := os.WriteFile(path, []byte(fresh+"\n"), 0o600); err != nil {
		return "", err
	}
	return fresh, nil
}
