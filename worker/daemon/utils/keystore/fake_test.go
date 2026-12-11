package keystore

import (
	"errors"
	"maps"
	"sync"
)

// memory is a keystore in memory. locked stands for an item that cannot be read (a Keychain prompt nobody answers, a
// DPAPI blob of another account) in a keystore that still takes new items.
type memory struct {
	mu      sync.Mutex
	secrets map[string][]byte
	locked  bool
	// short makes Get hand back a different secret than was put.
	short bool
}

func newMemory() *memory { return &memory{secrets: map[string][]byte{}} }

func (*memory) Name() string { return "the test keystore" }

func (m *memory) Get(name string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.locked {
		return nil, errors.New("locked")
	}
	b, ok := m.secrets[name]
	if !ok {
		return nil, ErrNotFound
	}
	if m.short {
		b = b[:len(b)-1]
	}
	return append([]byte(nil), b...), nil
}

func (m *memory) Put(name string, secret []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.secrets[name] = append([]byte(nil), secret...)
	return nil
}

func (m *memory) held() map[string][]byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.secrets)
}
