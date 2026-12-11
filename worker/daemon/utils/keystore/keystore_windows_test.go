package keystore

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// On Windows the keys move into DPAPI: the sealed files hold no key in the clear, the plain files go on Settle, and
// the key read back is the same. That a copy opens on no other account is DPAPI's own promise; check it by hand by
// copying the folder to another account and starting the daemon there (it stops with the reason).
func TestTheKeysMoveIntoDPAPI(t *testing.T) {
	dir := t.TempDir()
	plainStore := New(dir, nil)
	before, err := plainStore.MachineKey()
	if err != nil {
		t.Fatal(err)
	}
	box, err := plainStore.BoxKey()
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := os.ReadFile(filepath.Join(dir, "machine.key"))
	plainBox, _ := os.ReadFile(filepath.Join(dir, "box.key"))
	s := Open(dir)
	if after, err := s.MachineKey(); err != nil || !after.Equal(before) {
		t.Fatalf("the machine key in DPAPI = %v", err)
	}
	if after, err := s.BoxKey(); err != nil || !after.Equal(box) {
		t.Fatalf("the box key in DPAPI = %v", err)
	}
	sealed, err := os.ReadFile(filepath.Join(dir, "machine.key.dpapi"))
	if err != nil || bytes.Contains(sealed, plain[40:80]) {
		t.Fatalf("machine.key.dpapi = %v, or it holds the key in the clear", err)
	}
	sealedBox, err := os.ReadFile(filepath.Join(dir, "box.key.dpapi"))
	if err != nil || bytes.Contains(sealedBox, plainBox) {
		t.Fatalf("box.key.dpapi = %v, or it holds the key in the clear", err)
	}
	if gone, err := s.Settle(); err != nil || len(gone) != 2 {
		t.Fatalf("Settle = %v, %v", gone, err)
	}
	for _, name := range []string{"machine.key", "box.key"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Fatalf("%s is still there after Settle", name)
		}
	}
	again := Open(dir)
	if k, err := again.MachineKey(); err != nil || !k.Equal(before) {
		t.Fatal("after Settle the machine key from DPAPI is another key")
	}
	if k, err := again.BoxKey(); err != nil || !k.Equal(box) {
		t.Fatal("after Settle the box key from DPAPI is another key")
	}
	if err := os.WriteFile(filepath.Join(dir, "machine.key.dpapi"), []byte("not sealed by DPAPI"), 0o600); err != nil {
		t.Fatal(err)
	}
	if k, err := Open(dir).MachineKey(); err == nil || k != nil {
		t.Fatal("a blob DPAPI cannot open gave a key")
	}
	if _, err := os.Stat(filepath.Join(dir, "machine.key")); err == nil {
		t.Fatal("a blob DPAPI cannot open made a new key file")
	}
}
