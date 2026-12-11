package keystore

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	return err == nil
}

// A computer paired before the keystore: its key files move into the keystore with the same keys, and stay on disk
// until Settle, which a healthy daemon calls.
func TestTheKeysMoveIntoTheKeystoreAndTheFilesGoOnSettle(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	before, err := New(dir, nil).MachineKey()
	if err != nil {
		t.Fatal(err)
	}
	box, err := New(dir, nil).BoxKey()
	if err != nil {
		t.Fatal(err)
	}
	m := newMemory()
	s := New(dir, m)
	after, err := s.MachineKey()
	if err != nil || !after.Equal(before) {
		t.Fatalf("the moved machine key = %v, %v: want the same key", after, err)
	}
	if b, err := s.BoxKey(); err != nil || !b.Equal(box) {
		t.Fatalf("the moved box key = %v", err)
	}
	if len(m.held()) != 2 {
		t.Fatalf("the keystore holds %d keys, want 2", len(m.held()))
	}
	for _, f := range []string{"machine.key", "box.key"} {
		if !exists(t, filepath.Join(dir, f)) {
			t.Fatalf("%s went before the daemon was healthy", f)
		}
	}
	gone, err := s.Settle()
	if err != nil || strings.Join(gone, ",") != "machine.key,box.key" {
		t.Fatalf("Settle = %v, %v", gone, err)
	}
	for _, f := range []string{"machine.key", "box.key"} {
		if exists(t, filepath.Join(dir, f)) {
			t.Fatalf("%s is still on disk after Settle", f)
		}
	}
	again, err := s.MachineKey()
	if err != nil || !again.Equal(before) {
		t.Fatal("the key read from the keystore alone is not the machine key")
	}
	if gone, err := s.Settle(); err != nil || len(gone) != 0 {
		t.Fatalf("a second Settle = %v, %v", gone, err)
	}
}

// A new computer with a keystore never writes the key to a file.
func TestANewKeyGoesOnlyIntoTheKeystore(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	m := newMemory()
	k, err := New(dir, m).MachineKey()
	if err != nil {
		t.Fatal(err)
	}
	if exists(t, filepath.Join(dir, "machine.key")) {
		t.Fatal("a key made with a keystore was written to a file")
	}
	if again, err := New(dir, m).MachineKey(); err != nil || !again.Equal(k) {
		t.Fatal("the next start read another key")
	}
}

// A keystore that cannot be read stops the daemon with the reason, and nothing is made or written.
func TestALockedKeystoreStopsWithTheReasonAndMakesNoKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	m := newMemory()
	first, err := New(dir, m).MachineKey()
	if err != nil {
		t.Fatal(err)
	}
	m.locked = true
	k, err := New(dir, m).MachineKey()
	if err == nil || k != nil || !strings.Contains(err.Error(), "the machine key is in the test keystore and cannot be read") {
		t.Fatalf("a locked keystore gave %v, %v", k, err)
	}
	if _, err := New(dir, m).BoxKey(); err == nil {
		t.Fatal("a locked keystore gave a box key")
	}
	if exists(t, filepath.Join(dir, "machine.key")) || exists(t, filepath.Join(dir, "box.key")) {
		t.Fatal("a locked keystore left a key file behind")
	}
	m.locked = false
	if k, err := New(dir, m).MachineKey(); err != nil || !k.Equal(first) {
		t.Fatal("unlocked, the keystore did not give the first key back")
	}
}

// A keystore that does not give back what it was given keeps the file, and the daemon stops.
func TestAMoveThatDoesNotReadBackKeepsTheFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := New(dir, nil).MachineKey(); err != nil {
		t.Fatal(err)
	}
	m := newMemory()
	m.short = true
	if _, err := New(dir, m).MachineKey(); err == nil || !strings.Contains(err.Error(), "did not give the machine key back") {
		t.Fatalf("a bad read-back = %v", err)
	}
	if gone, err := New(dir, m).Settle(); err == nil || len(gone) != 0 || !exists(t, filepath.Join(dir, "machine.key")) {
		t.Fatalf("Settle removed a file the keystore does not hold: %v, %v", gone, err)
	}
}

// A file and a keystore that disagree are both refused: one of them was tampered with.
func TestAFileAndAKeystoreThatDisagreeAreRefused(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	m := newMemory()
	if _, err := New(dir, m).MachineKey(); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	if _, err := New(other, nil).MachineKey(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(other, "machine.key"))
	if err := os.WriteFile(filepath.Join(dir, "machine.key"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(dir, m).MachineKey(); err == nil || !strings.Contains(err.Error(), "hold different keys") {
		t.Fatalf("disagreeing keys = %v", err)
	}
}

// A key file that cannot be read is an error, never a reason to write a new key over it.
func TestAnUnreadableKeyFileIsNotReplaced(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root reads a file of mode 0, and Windows has no such mode")
	}
	dir := t.TempDir()
	if _, err := New(dir, nil).MachineKey(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "machine.key")
	before, _ := os.ReadFile(path)
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
	for _, b := range []Backend{nil, newMemory()} {
		if k, err := New(dir, b).MachineKey(); err == nil || k != nil {
			t.Fatalf("an unreadable machine.key gave %v, %v", k, err)
		}
	}
	_ = os.Chmod(path, 0o600)
	if after, _ := os.ReadFile(path); !bytes.Equal(after, before) {
		t.Fatal("the unreadable key file was replaced")
	}
}
