package blob

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeBao seals with a key only it holds, like OpenBao's Transit engine; down makes every call fail.
type fakeBao struct {
	mu    sync.Mutex
	down  bool
	calls int
}

var errDown = errors.New("openbao: connection refused")

func (f *fakeBao) aead() cipher.AEAD {
	blk, _ := aes.NewCipher([]byte("openbao-transit-key-32-bytes!!!!"))
	a, _ := cipher.NewGCM(blk)
	return a
}

func (f *fakeBao) Seal(_ context.Context, plain []byte) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.down {
		return nil, errDown
	}
	nonce := bytes.Repeat([]byte{byte(f.calls)}, 12)
	return append([]byte("vault:v1:"), f.aead().Seal(nonce, nonce, plain, nil)...), nil
}

func (f *fakeBao) Open(_ context.Context, sealed []byte) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.down {
		return nil, errDown
	}
	raw, ok := bytes.CutPrefix(sealed, []byte("vault:v1:"))
	if !ok || len(raw) < 12 {
		return nil, errors.New("openbao: not a sealed value")
	}
	return f.aead().Open(nil, raw[:12], raw[12:], nil)
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// With OpenBao the store key is sealed by it: a new store writes only blob.key.sealed, and an existing blob.key is
// sealed, checked and removed, and the same key opens what it sealed before.
func TestTheStoreKeyMovesIntoOpenBao(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Put("p1", "note", strings.NewReader("before OpenBao"), 0); err != nil {
		t.Fatal(err)
	}
	bao := &fakeBao{}
	s, err = OpenSealed(t.Context(), dir, bao)
	if err != nil {
		t.Fatal(err)
	}
	if exists(dir, "blob.key") || !exists(dir, "blob.key.sealed") {
		t.Fatal("blob.key was not replaced by blob.key.sealed")
	}
	var out bytes.Buffer
	if err := s.Get("p1", "note", &out); err != nil || out.String() != "before OpenBao" {
		t.Fatalf("the moved key does not open what it sealed: %v %q", err, out.String())
	}
	sealed, _ := os.ReadFile(filepath.Join(dir, "blob.key.sealed"))
	if info, _ := os.Stat(filepath.Join(dir, "blob.key.sealed")); info.Mode().Perm() != 0o600 || !bytes.HasPrefix(sealed, []byte("vault:v1:")) {
		t.Fatalf("blob.key.sealed is %v %q", info.Mode().Perm(), sealed)
	}
	again, err := OpenSealed(t.Context(), dir, bao)
	if err != nil || !bytes.Equal(again.key, s.key) {
		t.Fatalf("the next start: %v", err)
	}

	fresh := t.TempDir()
	if _, err := OpenSealed(t.Context(), fresh, bao); err != nil || exists(fresh, "blob.key") || !exists(fresh, "blob.key.sealed") {
		t.Fatalf("a new store with OpenBao: %v, plain key on disk %v", err, exists(fresh, "blob.key"))
	}
}

// OpenBao down at start, or a broker started without it, with a sealed key: the store does not open, and no new key
// is made, since a new key opens none of the old blobs.
func TestBlobKeyNeedsOpenBao(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bao := &fakeBao{}
	if _, err := OpenSealed(t.Context(), dir, bao); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "blob.key.sealed"))
	bao.down = true
	if _, err := OpenSealed(t.Context(), dir, bao); err == nil || !errors.Is(err, errDown) {
		t.Fatalf("OpenBao down: %v", err)
	}
	if _, err := Open(dir); err == nil || !strings.Contains(err.Error(), "-bao") {
		t.Fatalf("without OpenBao: %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "blob.key.sealed"))
	if exists(dir, "blob.key") || !bytes.Equal(before, after) {
		t.Fatal("a refused start made a key or changed the sealed one")
	}

	// A plain key that cannot be sealed stays where it is.
	plain := t.TempDir()
	if _, err := Open(plain); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSealed(t.Context(), plain, bao); err == nil || !exists(plain, "blob.key") || exists(plain, "blob.key.sealed") {
		t.Fatalf("OpenBao down at the move: %v", err)
	}
}

// A move that stopped after it wrote the sealed key and before it removed the plain one ends at the next start; a
// plain key that differs from the sealed one stops it.
func TestAMoveThatStoppedHalfWayEnds(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bao := &fakeBao{}
	s, err := OpenSealed(t.Context(), dir, bao)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "blob.key"), s.key, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSealed(t.Context(), dir, bao); err != nil || exists(dir, "blob.key") {
		t.Fatalf("the left plain key: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "blob.key"), bytes.Repeat([]byte{7}, 32), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSealed(t.Context(), dir, bao); err == nil || !exists(dir, "blob.key") {
		t.Fatalf("a different plain key: %v", err)
	}
}
