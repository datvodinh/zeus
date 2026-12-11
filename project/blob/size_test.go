package blob

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"example.com/app/project/blob/blobtest"
)

func TestSizeIsThePlainSizeOfABlobOnDiskAndInABucket(t *testing.T) {
	t.Parallel()
	disk, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, url := blobtest.New(t)
	stores := map[string]*Store{"disk": disk, "bucket": openS3(t, url, t.TempDir(), "ws/")}
	for name, s := range stores {
		for _, n := range []int{0, 1, chunk - 1, chunk, chunk + 1, 2*chunk + 5} {
			plain := random(t, n)
			if _, err := s.Put("p1", "a", bytes.NewReader(plain), 0); err != nil {
				t.Fatal(err)
			}
			if got, err := s.Size("a"); err != nil || got != int64(n) {
				t.Errorf("%s: Size of %d bytes = %d, %v", name, n, got, err)
			}
		}
		if _, err := s.Size("missing"); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: Size of a missing blob: %v, want os.ErrNotExist", name, err)
		}
		if _, err := s.Size("../a"); err == nil {
			t.Errorf("%s: Size took a bad name", name)
		}
	}
}

func TestSizeRefusesAFileThatIsNoSealedBlob(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 5, 12 + 19} {
		if err := os.WriteFile(filepath.Join(dir, "objects", "a"), make([]byte, n), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Size("a"); err == nil {
			t.Errorf("Size of %d stray bytes = %d, want an error", n, got)
		}
	}
}
