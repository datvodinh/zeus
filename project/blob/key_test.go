package blob

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"os"
	"path/filepath"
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
