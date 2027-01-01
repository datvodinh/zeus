package keystore

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLoadOrCreateMakesTheKeyOnceAndReturnsItAgain(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "state", "nested")
	first, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Equal(second) {
		t.Fatal("the second call made a new machine key")
	}
	if runtime.GOOS == "windows" {
		return
	}
	st, err := os.Stat(filepath.Join(dir, "machine.key"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("machine.key has mode %v, want owner only", st.Mode().Perm())
	}
}

func TestLoadOrCreateRefusesAKeyFileItCannotRead(t *testing.T) {
	t.Parallel()
	_, ec, err := ecdsaPEM()
	if err != nil {
		t.Fatal(err)
	}
	good, err := LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(good)
	if err != nil {
		t.Fatal(err)
	}
	whole := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	cases := []struct {
		name string
		file []byte
		want string
	}{
		{"an empty file", nil, "not PEM"},
		{"text that is not PEM", []byte("hello\n"), "not PEM"},
		{"a truncated PEM block", whole[:len(whole)/2], "not PEM"},
		{"PEM around bytes that are no key", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("junk")}), ""},
		{"a truncated key inside the PEM", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der[:len(der)-5]}), ""},
		{"a key of another kind", ec, "not Ed25519"},
		{"a megabyte of noise", []byte(strings.Repeat("x", 1<<20)), "not PEM"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := filepath.Join(dir, "machine.key")
			if err := os.WriteFile(path, c.file, 0o600); err != nil {
				t.Fatal(err)
			}
			k, err := LoadOrCreate(dir)
			if err == nil || k != nil {
				t.Fatalf("LoadOrCreate = %v, %v: want an error and no key", k, err)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q does not say %q", err, c.want)
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(after, c.file) {
				t.Error("the unreadable key file was replaced")
			}
		})
	}
}

func ecdsaPEM() (*ecdsa.PrivateKey, []byte, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		return nil, nil, err
	}
	return k, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

func TestLoadOrCreateFailsWhenTheFolderCannotBeMade(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "a-file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreate(filepath.Join(file, "state")); err == nil {
		t.Error("LoadOrCreate made a key under a file")
	}
	if _, err := LoadOrCreateBox(filepath.Join(file, "state")); err == nil {
		t.Error("LoadOrCreateBox made a key under a file")
	}
}

func TestLoadOrCreateBoxMakesTheKeyOnceAndReturnsItAgain(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "state")
	first, err := LoadOrCreateBox(dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadOrCreateBox(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Equal(second) {
		t.Fatal("the second call made a new box key")
	}
	if _, err := os.Stat(filepath.Join(dir, "machine.key")); err == nil {
		t.Error("the box key was written as the machine key")
	}
}

func TestLoadOrCreateBoxRefusesAKeyOfTheWrongLength(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, 1, 31, 33, 1 << 20} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "box.key"), make([]byte, n), 0o600); err != nil {
			t.Fatal(err)
		}
		if k, err := LoadOrCreateBox(dir); err == nil {
			t.Errorf("a %d-byte box.key was taken as the key %v", n, k)
		}
	}
}

// A new machine key takes the place of the last one, whether that was in a file, in the keystore or in both.
func TestReplaceKeepsOnlyTheNewKey(t *testing.T) {
	t.Parallel()
	for name, b := range map[string]Backend{"files": nil, "a keystore": newMemory()} {
		dir := t.TempDir()
		if _, err := New(dir, nil).MachineKey(); err != nil {
			t.Fatal(err)
		}
		s := New(dir, b)
		if _, err := s.MachineKey(); err != nil {
			t.Fatal(err)
		}
		k, err := NewKey()
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Replace(k); err != nil {
			t.Fatal(err)
		}
		if got, err := New(dir, b).MachineKey(); err != nil || !got.Equal(k) {
			t.Errorf("%s: another key is kept (%v)", name, err)
		}
	}
}
