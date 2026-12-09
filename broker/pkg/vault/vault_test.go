package vault

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenWithAFileKeyMakesVaultKey(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "ws")
	v, err := Open(context.Background(), Options{Dir: dir}, nil)
	if err != nil || v == nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "vault.key")); err != nil {
		t.Fatalf("vault.key was not made: %v", err)
	}
}

func TestOpenRefusesADamagedVaultKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "vault.key"), []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(context.Background(), Options{Dir: dir}, nil); err == nil {
		t.Error("opened with a 5 byte vault.key")
	}
	// With the key in OpenBao the file still opens the values sealed before: a damaged one stops the start too.
	if _, err := Open(context.Background(), Options{Dir: dir, Transit: newFakeBao(t).transit()}, nil); err == nil {
		t.Error("opened with OpenBao and a 5 byte vault.key")
	}
}

func TestOpenStopsWhenOpenBaoDoesNotAnswer(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	tr := bao.transit()
	bao.set(func(f *fakeBao) { f.token = "another" })
	_, err := Open(context.Background(), Options{Dir: t.TempDir(), Transit: tr}, nil)
	if err == nil {
		t.Fatal("opened although OpenBao refused the token")
	}
	for _, want := range []string{`openbao transit key "broker-ws1"`, "403 Forbidden"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not say %q", err, want)
		}
	}
}

func fileVault(t *testing.T) (*Vault, *fakeBao) {
	t.Helper()
	old, err := loadFileKey(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	bao := newFakeBao(t)
	return &Vault{key: bao.transit(), old: old}, bao
}

func TestResealMovesAFileKeyValueToOpenBao(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	v, _ := fileVault(t)
	sealed, err := v.old.seal(ctx, "secret/a/dev", []byte("value"))
	if err != nil {
		t.Fatal(err)
	}
	moved, err := v.reseal(ctx, "secret/a/dev", sealed)
	if err != nil {
		t.Fatal(err)
	}
	if !isTransit(moved) {
		t.Fatalf("the moved value is not sealed by OpenBao: %.20q", moved)
	}
	plain, err := v.unseal(ctx, "secret/a/dev", moved)
	if err != nil || string(plain) != "value" {
		t.Fatalf("the moved value opened as %q, err %v", plain, err)
	}
	if _, err := v.unseal(ctx, "secret/b/dev", moved); err == nil {
		t.Fatal("the moved value opens under another row's name")
	}
}

func TestResealLeavesAValueOpenBaoSealedAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	v, bao := fileVault(t)
	sealed, err := v.key.seal(ctx, "secret/a/dev", []byte("value"))
	if err != nil {
		t.Fatal(err)
	}
	before := len(bao.seen())
	moved, err := v.reseal(ctx, "secret/a/dev", sealed)
	if err != nil || moved != nil {
		t.Fatalf("reseal of an OpenBao value: %q, err %v; want nothing", moved, err)
	}
	if after := len(bao.seen()); after != before {
		t.Fatalf("OpenBao was called %d times for a value it already sealed", after-before)
	}
}

func TestResealRefusals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("no vault.key to open the value with", func(t *testing.T) {
		t.Parallel()
		v, _ := fileVault(t)
		sealed, _ := v.old.seal(ctx, "secret/a/dev", []byte("value"))
		v.old = nil
		_, err := v.reseal(ctx, "secret/a/dev", sealed)
		if err == nil || !strings.Contains(err.Error(), "put the file back") {
			t.Fatalf("err %v, want one saying to put vault.key back", err)
		}
	})
	t.Run("the value was sealed under another vault.key", func(t *testing.T) {
		t.Parallel()
		v, _ := fileVault(t)
		other, _ := loadFileKey(t.TempDir(), true)
		sealed, _ := other.seal(ctx, "secret/a/dev", []byte("value"))
		_, err := v.reseal(ctx, "secret/a/dev", sealed)
		if err == nil || !strings.Contains(err.Error(), "open secret/a/dev with vault.key") {
			t.Fatalf("err %v, want one naming the value it cannot open", err)
		}
	})
	t.Run("the value belongs to another row", func(t *testing.T) {
		t.Parallel()
		v, _ := fileVault(t)
		sealed, _ := v.old.seal(ctx, "secret/a/dev", []byte("value"))
		if _, err := v.reseal(ctx, "secret/b/dev", sealed); err == nil {
			t.Fatal("a value moved to another row was resealed")
		}
	})
	t.Run("OpenBao does not seal", func(t *testing.T) {
		t.Parallel()
		v, bao := fileVault(t)
		sealed, _ := v.old.seal(ctx, "secret/a/dev", []byte("value"))
		bao.set(func(f *fakeBao) {
			f.override = func(w http.ResponseWriter, _ *http.Request) bool {
				refuse(w, http.StatusServiceUnavailable, "sealed")
				return true
			}
		})
		_, err := v.reseal(ctx, "secret/a/dev", sealed)
		if err == nil || !strings.Contains(err.Error(), "seal secret/a/dev") {
			t.Fatalf("err %v, want one naming the value it cannot seal", err)
		}
		if strings.Contains(err.Error(), b64([]byte("value"))) {
			t.Fatalf("the error carries the value: %v", err)
		}
	})
}

func TestUnsealPicksTheKeyThatSealedTheValue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	v, bao := fileVault(t)
	byFile, _ := v.old.seal(ctx, "n", []byte("from the file key"))
	byBao, _ := v.key.seal(ctx, "n", []byte("from openbao"))
	before := len(bao.seen())
	if got, err := v.unseal(ctx, "n", byFile); err != nil || string(got) != "from the file key" {
		t.Fatalf("a file-key value opened as %q, err %v", got, err)
	}
	if n := len(bao.seen()) - before; n != 0 {
		t.Fatalf("OpenBao was called %d times to open a file-key value", n)
	}
	if got, err := v.unseal(ctx, "n", byBao); err != nil || string(got) != "from openbao" {
		t.Fatalf("an OpenBao value opened as %q, err %v", got, err)
	}
}
