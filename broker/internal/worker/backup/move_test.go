package backup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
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
