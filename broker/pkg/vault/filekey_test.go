package vault

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLoadFileKeyMakesA32ByteKeyOnlyWhenAsked(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "ws")
	k, err := loadFileKey(dir, false)
	if err != nil || k != nil {
		t.Fatalf("with no vault.key and create off: key %v, err %v; want neither", k, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "vault.key")); !os.IsNotExist(err) {
		t.Fatalf("vault.key was made with create off (stat: %v)", err)
	}
	if k, err = loadFileKey(dir, true); err != nil || k == nil {
		t.Fatalf("with create on: key %v, err %v", k, err)
	}
	st, err := os.Stat(filepath.Join(dir, "vault.key"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != 32 {
		t.Fatalf("vault.key is %d bytes, want 32", st.Size())
	}
	if runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		t.Fatalf("vault.key has mode %v, want 0600", st.Mode().Perm())
	}
}

func TestLoadFileKeyReadsTheSameKeyAgain(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	ctx := context.Background()
	first, err := loadFileKey(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := first.seal(ctx, "secret/a/dev", []byte("value"))
	if err != nil {
		t.Fatal(err)
	}
	for _, create := range []bool{true, false} {
		again, err := loadFileKey(dir, create)
		if err != nil || again == nil {
			t.Fatalf("reload (create %v): key %v, err %v", create, again, err)
		}
		plain, err := again.open(ctx, "secret/a/dev", sealed)
		if err != nil || string(plain) != "value" {
			t.Fatalf("reload (create %v) opened %q, err %v", create, plain, err)
		}
	}
}

func TestLoadFileKeyRefusesAKeyOfAnotherLength(t *testing.T) {
	t.Parallel()
	for _, size := range []int{0, 16, 31, 33, 64} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "vault.key"), make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, create := range []bool{true, false} {
			if _, err := loadFileKey(dir, create); err == nil || !strings.Contains(err.Error(), "32 bytes") {
				t.Errorf("a %d byte vault.key (create %v): err %v, want one saying 32 bytes", size, create, err)
			}
		}
	}
}

func TestLoadFileKeyFailsWhenTheFileCannotBeReadOrMade(t *testing.T) {
	t.Parallel()
	asFolder := t.TempDir()
	if err := os.Mkdir(filepath.Join(asFolder, "vault.key"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := loadFileKey(asFolder, true); err == nil {
		t.Error("a vault.key that is a folder was loaded")
	}
	file := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadFileKey(filepath.Join(file, "ws"), true); err == nil {
		t.Error("a key was made under a path that is a file")
	}
}

func TestFileKeySealsEachValueDifferentlyAndOpensIt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k, err := loadFileKey(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, plain := range [][]byte{nil, []byte("x"), bytes.Repeat([]byte("long "), 4096)} {
		a, err := k.seal(ctx, "n", plain)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := k.seal(ctx, "n", plain)
		if bytes.Equal(a, b) {
			t.Fatalf("a %d byte value sealed twice to the same bytes", len(plain))
		}
		if len(plain) > 8 && bytes.Contains(a, plain[:8]) {
			t.Fatal("the value is readable in what it sealed to")
		}
		got, err := k.open(ctx, "n", a)
		if err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("a %d byte value opened as %d bytes, err %v", len(plain), len(got), err)
		}
	}
}

func TestFileKeyRefusesWhatItDidNotSealUnderThatName(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k, _ := loadFileKey(t.TempDir(), true)
	other, _ := loadFileKey(t.TempDir(), true)
	sealed, err := k.seal(ctx, "secret/a/dev", []byte("value"))
	if err != nil {
		t.Fatal(err)
	}
	flipped := bytes.Clone(sealed)
	flipped[len(flipped)-1] ^= 1
	cases := []struct {
		name   string
		key    *fileKey
		row    string
		sealed []byte
	}{
		{"another row's name", k, "secret/b/dev", sealed},
		{"another key", other, "secret/a/dev", sealed},
		{"a changed byte", k, "secret/a/dev", flipped},
		{"cut off after the nonce", k, "secret/a/dev", sealed[:12]},
		{"shorter than a nonce", k, "secret/a/dev", sealed[:5]},
		{"nothing", k, "secret/a/dev", nil},
		{"a value OpenBao sealed", k, "secret/a/dev", []byte("vault:v1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")},
	}
	for _, c := range cases {
		if got, err := c.key.open(ctx, c.row, c.sealed); err == nil {
			t.Errorf("%s: opened as %q", c.name, got)
		}
	}
}
