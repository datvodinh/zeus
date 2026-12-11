package workspaces

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// boxBao seals by prefixing, and fails every call while down, like OpenBao away.
type boxBao struct{ down bool }

var errBaoDown = errors.New("openbao: connection refused")

func (b *boxBao) Seal(_ context.Context, plain []byte) ([]byte, error) {
	if b.down {
		return nil, errBaoDown
	}
	return append([]byte("vault:v1:"), plain...), nil
}

func (b *boxBao) Open(_ context.Context, sealed []byte) ([]byte, error) {
	if b.down {
		return nil, errBaoDown
	}
	plain, ok := bytes.CutPrefix(sealed, []byte("vault:v1:"))
	if !ok {
		return nil, errors.New("not sealed")
	}
	return plain, nil
}

func has(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// With OpenBao the setup token is kept sealed: a plain one from before is sealed and removed, the same token opens
// at every start until an owner exists, and OpenBao down stops the start. Once the workspace has an owner the token
// is gone in both modes and never made again.
func TestTheSetupTokenIsSealedAndGoesOnceOwned(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	plain, err := openSetupToken(ctx, dir, nil, false)
	if err != nil || plain == "" || !has(dir, "owner-setup-token") {
		t.Fatalf("without OpenBao: %q, %v", plain, err)
	}
	if again, _ := openSetupToken(ctx, dir, nil, false); again != plain {
		t.Fatal("the plain token changed between starts")
	}
	bao := &boxBao{}
	sealed, err := openSetupToken(ctx, dir, bao, false)
	if err != nil || sealed != plain || has(dir, "owner-setup-token") || !has(dir, "owner-setup-token.sealed") {
		t.Fatalf("moved into OpenBao: %q, %v", sealed, err)
	}
	if got, err := readSetupToken(ctx, dir, bao); err != nil || got != plain {
		t.Fatalf("the operator's setup-link: %q, %v", got, err)
	}
	if _, err := readSetupToken(ctx, dir, nil); err == nil {
		t.Fatal("a sealed token was read without OpenBao")
	}
	bao.down = true
	if _, err := openSetupToken(ctx, dir, bao, false); !errors.Is(err, errBaoDown) {
		t.Fatalf("OpenBao down: %v", err)
	}
	bao.down = false
	if tok, err := openSetupToken(ctx, dir, bao, true); err != nil || tok != "" || has(dir, "owner-setup-token.sealed") || has(dir, "owner-setup-token") {
		t.Fatalf("owned: %q, %v", tok, err)
	}
	if tok, err := openSetupToken(ctx, dir, nil, true); err != nil || tok != "" || has(dir, "owner-setup-token") {
		t.Fatalf("owned, without OpenBao: %q, %v", tok, err)
	}
	fresh := t.TempDir()
	if tok, err := openSetupToken(ctx, fresh, bao, false); err != nil || tok == "" || has(fresh, "owner-setup-token") {
		t.Fatalf("a new broker with OpenBao: %q, %v", tok, err)
	}
	dropSetupToken(fresh)
	if has(fresh, "owner-setup-token.sealed") {
		t.Fatal("the claimed workspace kept its token")
	}
}
