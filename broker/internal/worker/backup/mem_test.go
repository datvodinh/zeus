package backup

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
)

var errTooBig = errors.New("blob is over the size limit")

// memStore keeps blobs in memory as the blob store does: a put lands whole or not at all, a blob opens only as the
// project it was put for, and fail, when set, refuses a call ("put", "get", "size", "delete") on a name.
type memStore struct {
	mu   sync.Mutex
	objs map[string]memBlob
	fail func(op, name string) bool
}

type memBlob struct {
	project string
	body    []byte
}

func newMem() *memStore { return &memStore{objs: map[string]memBlob{}} }

func (m *memStore) refused(op, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil && m.fail(op, name) {
		return fmt.Errorf("%s %s: refused", op, name)
	}
	return nil
}

func (m *memStore) Fail(fail func(op, name string) bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fail = fail
}

func (m *memStore) Put(project, name string, r io.Reader, limit int64) (int64, error) {
	if err := m.refused("put", name); err != nil {
		return 0, err
	}
	var buf bytes.Buffer
	piece := make([]byte, 64<<10)
	for {
		n, err := r.Read(piece)
		buf.Write(piece[:n])
		if limit > 0 && int64(buf.Len()) > limit {
			return int64(buf.Len()), errTooBig
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objs[name] = memBlob{project: project, body: buf.Bytes()}
	return int64(buf.Len()), nil
}

func (m *memStore) blob(name string) (memBlob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objs[name]
	if !ok {
		return b, fmt.Errorf("%s: %w", name, os.ErrNotExist)
	}
	return b, nil
}

func (m *memStore) Get(project, name string, w io.Writer) error {
	if err := m.refused("get", name); err != nil {
		return err
	}
	b, err := m.blob(name)
	if err != nil {
		return err
	}
	if b.project != project {
		return errors.New("sealed blob does not open")
	}
	_, err = w.Write(b.body)
	return err
}

func (m *memStore) Size(name string) (int64, error) {
	if err := m.refused("size", name); err != nil {
		return 0, err
	}
	b, err := m.blob(name)
	return int64(len(b.body)), err
}

func (m *memStore) Delete(name string) error {
	if err := m.refused("delete", name); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objs, name)
	return nil
}

func (m *memStore) Names(prefix string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for n := range m.objs {
		if strings.HasPrefix(n, prefix) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out, nil
}
