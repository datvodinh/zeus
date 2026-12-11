package backup

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// MoveFrom puts each backup an older broker kept as a file in dir (<data>/backups) into the blob store, and removes
// the file only once the store gives the same bytes back. A file whose move fails stays where it is, named in the
// error, and the next start tries again. It runs before the first pass.
func (s *Service) MoveFrom(dir string) (moved int, err error) {
	s.going <- struct{}{}
	defer func() { <-s.going }()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var failed []error
	for _, e := range entries {
		name, path := e.Name(), filepath.Join(dir, e.Name())
		switch {
		case e.IsDir():
		case strings.HasPrefix(name, ".make-"):
			// Never a backup: an older broker renamed a finished one, and left this when it stopped while making it.
			_ = os.Remove(path)
		case projectID.MatchString(name):
			if err := s.moveOne(name, path); err != nil {
				failed = append(failed, fmt.Errorf("backup %s stays in %s: %w", name, dir, err))
				continue
			}
			moved++
		}
	}
	// Removes the folder only when nothing is left in it.
	_ = os.Remove(dir)
	return moved, errors.Join(failed...)
}

// moveOne puts one file in the store, reads it back and removes the file when both are the same.
func (s *Service) moveOne(project, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	file := sha256.New()
	_, err = s.blobs.Size(Name(project))
	switch {
	case err == nil:
		// A move that stopped before it removed the file, or a newer backup made after one that failed.
		if _, err := io.Copy(file, f); err != nil {
			return err
		}
		if same, err := s.storedIs(project, file.Sum(nil)); err != nil || !same {
			return errors.Join(err, errors.New("the store holds another backup of this project; remove the file if that one is the one to keep"))
		}
	case errors.Is(err, os.ErrNotExist):
		if _, err := s.blobs.Put(project, Name(project), io.TeeReader(f, file), 0); err != nil {
			return err
		}
		if same, err := s.storedIs(project, file.Sum(nil)); err != nil || !same {
			// A copy that does not read back whole is not kept, so it is never served in place of the file.
			_ = s.blobs.Delete(Name(project))
			return errors.Join(err, errors.New("the store's copy does not read back the same"))
		}
	default:
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	s.forgetHead(project)
	return os.Remove(path)
}

// storedIs reports whether the project's backup in the store has the hash sum.
func (s *Service) storedIs(project string, sum []byte) (bool, error) {
	h := sha256.New()
	if err := s.blobs.Get(project, Name(project), h); err != nil {
		return false, err
	}
	return bytes.Equal(h.Sum(nil), sum), nil
}
