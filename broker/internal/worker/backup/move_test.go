package backup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// old writes the files an older broker kept in <data>/backups.
func old(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func left(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// failing is a service whose store the test can make fail.
func failing(t *testing.T) (*Service, *memStore) {
	t.Helper()
	s := offline(t)
	return s, s.blobs.(*memStore)
}

func TestMoveFromPutsEachBackupInTheStoreAndEmptiesTheFolder(t *testing.T) {
	t.Parallel()
	s := offline(t)
	sealed := sealedBackup(t, "p1", []byte("the project"))
	dir := old(t, map[string]string{"p1": string(sealed), "p2": "two", ".make-123": "half written"})
	moved, err := s.MoveFrom(dir)
	if err != nil || moved != 2 {
		t.Fatalf("MoveFrom = %d, %v; want both", moved, err)
	}
	if got := stored(t, s, "p1"); !bytes.Equal(got, sealed) {
		t.Fatalf("p1 reads back as %d bytes", len(got))
	}
	if got := stored(t, s, "p2"); string(got) != "two" {
		t.Fatalf("p2 reads back as %q", got)
	}
	if got := left(t, dir); len(got) != 0 {
		t.Fatalf("left in the folder: %v", got)
	}
	if s.sealedKey("p1") == nil {
		t.Fatal("the moved backup has no sealed key")
	}
}

func TestMoveFromWithNoFolderMovesNothing(t *testing.T) {
	t.Parallel()
	s := offline(t)
	if moved, err := s.MoveFrom(filepath.Join(t.TempDir(), "backups")); moved != 0 || err != nil {
		t.Fatalf("MoveFrom = %d, %v", moved, err)
	}
}

func TestMoveFromLeavesWhatIsNoBackup(t *testing.T) {
	t.Parallel()
	s := offline(t)
	dir := old(t, map[string]string{"not-a-project": "x"})
	if err := os.Mkdir(filepath.Join(dir, "p9"), 0o700); err != nil {
		t.Fatal(err)
	}
	if moved, err := s.MoveFrom(dir); moved != 0 || err != nil {
		t.Fatalf("MoveFrom = %d, %v", moved, err)
	}
	if got := left(t, dir); len(got) != 2 {
		t.Fatalf("left = %v, want both untouched", got)
	}
}

func TestAMoveTheBucketRefusesKeepsTheFileAndTheNextStartMovesIt(t *testing.T) {
	t.Parallel()
	s, fake := failing(t)
	dir := old(t, map[string]string{"p1": "one", "p2": "two"})
	fake.Fail(func(op, name string) bool { return op == "put" && name == "backup-p1" })
	moved, err := s.MoveFrom(dir)
	if moved != 1 || err == nil || !strings.Contains(err.Error(), "p1") {
		t.Fatalf("MoveFrom = %d, %v; want p2 moved and p1's error", moved, err)
	}
	if got := left(t, dir); len(got) != 1 || got[0] != "p1" {
		t.Fatalf("left = %v, want p1 kept", got)
	}
	fake.Fail(nil)
	if moved, err := s.MoveFrom(dir); moved != 1 || err != nil {
		t.Fatalf("the next start: MoveFrom = %d, %v", moved, err)
	}
	if got := stored(t, s, "p1"); string(got) != "one" {
		t.Fatalf("p1 reads back as %q", got)
	}
}

func TestAMoveWhoseCopyDoesNotReadBackKeepsTheFile(t *testing.T) {
	t.Parallel()
	s, fake := failing(t)
	dir := old(t, map[string]string{"p1": "one"})
	fake.Fail(func(op, name string) bool { return op == "get" && name == "backup-p1" })
	if moved, err := s.MoveFrom(dir); moved != 0 || err == nil {
		t.Fatalf("MoveFrom = %d, %v; want the read back's error", moved, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "p1")); err != nil || string(got) != "one" {
		t.Fatalf("the file is %q, %v; want it kept as it was", got, err)
	}
}

func TestAMoveThatStoppedBeforeRemovingTheFileEndsIt(t *testing.T) {
	t.Parallel()
	s := offline(t)
	put(t, s, "p1", "one")
	dir := old(t, map[string]string{"p1": "one"})
	if moved, err := s.MoveFrom(dir); moved != 1 || err != nil {
		t.Fatalf("MoveFrom = %d, %v", moved, err)
	}
	if got := left(t, dir); len(got) != 0 {
		t.Fatalf("left = %v", got)
	}
}

func TestAMoveKeepsTheFileWhenTheStoreHasANewerBackup(t *testing.T) {
	t.Parallel()
	s := offline(t)
	put(t, s, "p1", "newer")
	dir := old(t, map[string]string{"p1": "older"})
	if moved, err := s.MoveFrom(dir); moved != 0 || err == nil {
		t.Fatalf("MoveFrom = %d, %v; want the file left with a reason", moved, err)
	}
	if got := stored(t, s, "p1"); string(got) != "newer" {
		t.Fatalf("the store's backup is now %q, want the newer one kept", got)
	}
	if got := left(t, dir); len(got) != 1 {
		t.Fatalf("left = %v, want the older file kept", got)
	}
}
