package blob

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// disk keeps sealed blobs as files in dir/objects.
type disk struct{ dir string }

func openDisk(dir string) (*disk, error) {
	d := &disk{dir: filepath.Join(dir, "objects")}
	return d, os.MkdirAll(d.dir, 0o700)
}

func (d *disk) tempDir() string { return d.dir }

func (d *disk) path(name string) string { return filepath.Join(d.dir, name) }

func (d *disk) commit(tmp, name string) error { return os.Rename(tmp, d.path(name)) }

func (d *disk) open(name string) (io.ReadCloser, error) { return os.Open(d.path(name)) }

func (d *disk) remove(name string) error {
	if err := os.Remove(filepath.Join(d.dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (d *disk) has(name string) bool {
	_, err := os.Stat(filepath.Join(d.dir, name))
	return err == nil
}

func (d *disk) names(string) ([]string, error) {
	entries, err := os.ReadDir(d.dir)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out, nil
}
