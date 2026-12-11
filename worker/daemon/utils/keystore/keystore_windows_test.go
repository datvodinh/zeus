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
	before, err := New(dir, nil).MachineKey()
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := os.ReadFile(filepath.Join(dir, "machine.key"))
	s := Open(dir)
	if after, err := s.MachineKey(); err != nil || !after.Equal(before) {
		t.Fatalf("the key in DPAPI = %v", err)
	}
	if _, err := s.BoxKey(); err != nil {
		t.Fatal(err)
	}
	sealed, err := os.ReadFile(filepath.Join(dir, "machine.key.dpapi"))
	if err != nil || bytes.Contains(sealed, plain[40:80]) {
		t.Fatalf("machine.key.dpapi = %v, or it holds the key in the clear", err)
	}
	if gone, err := s.Settle(); err != nil || len(gone) != 2 {
		t.Fatalf("Settle = %v, %v", gone, err)
	}
	if again, err := Open(dir).MachineKey(); err != nil || !again.Equal(before) {
		t.Fatal("after Settle the key from DPAPI is another key")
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
