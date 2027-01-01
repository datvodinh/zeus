package keystore

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"example.com/app/shared/common/sealbox"
)

// ErrNotFound is a backend's answer for a secret it does not hold.
var ErrNotFound = errors.New("not in the keystore")

// Backend keeps this computer's secrets in the OS keystore, readable only by the user that wrote them.
type Backend interface {
	// Name is the keystore's name as the person knows it, for errors.
	Name() string
	Get(name string) ([]byte, error)
	Put(name string, secret []byte) error
}

// Store reads the machine key and the box key from the OS keystore where this OS has one, else from 0600 files.
type Store struct {
	dir string
	b   Backend
}

// Open is the store in dir with this OS's keystore.
func Open(dir string) *Store { return &Store{dir: dir, b: osBackend(dir)} }

// New is the store in dir with b as its keystore; nil keeps the keys in files.
func New(dir string, b Backend) *Store { return &Store{dir: dir, b: b} }

// LoadOrCreate returns the machine key, creating it on first use.
func LoadOrCreate(dir string) (ed25519.PrivateKey, error) { return Open(dir).MachineKey() }

// LoadOrCreateBox returns the key this computer takes sealed messages on (X25519), creating it on first use.
func LoadOrCreateBox(dir string) (*ecdh.PrivateKey, error) { return Open(dir).BoxKey() }

// NewKey makes a machine key that is kept nowhere yet.
func NewKey() (ed25519.PrivateKey, error) {
	_, k, err := ed25519.GenerateKey(rand.Reader)
	return k, err
}

// Replace keeps k as the machine key in place of the last one, which no broker takes any more.
func Replace(dir string, k ed25519.PrivateKey) error { return Open(dir).Replace(k) }

// Settle deletes the key files whose keys the keystore holds, once the daemon that moved them is healthy.
func Settle(dir string) ([]string, error) { return Open(dir).Settle() }

// MachineKey returns the Ed25519 machine key.
func (s *Store) MachineKey() (ed25519.PrivateKey, error) {
	b, err := s.secret("machine.key", newMachineKey)
	if err != nil {
		return nil, err
	}
	return parseMachineKey(b)
}

// BoxKey returns the X25519 key sealed messages come to.
func (s *Store) BoxKey() (*ecdh.PrivateKey, error) {
	b, err := s.secret("box.key", func() ([]byte, error) {
		k, err := sealbox.NewKey()
		if err != nil {
			return nil, err
		}
		return k.Bytes(), nil
	})
	if err != nil {
		return nil, err
	}
	return ecdh.X25519().NewPrivateKey(b)
}

// Replace writes the machine key over the last one.
func (s *Store) Replace(k ed25519.PrivateKey) error {
	b, err := machineKeyPEM(k)
	if err != nil {
		return err
	}
	path := filepath.Join(s.dir, "machine.key")
	if s.b == nil {
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, b, 0o600); err != nil {
			return err
		}
		return os.Rename(tmp, path)
	}
	// The file goes first: one that differs from the keystore would have both refused.
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return s.b.Put("machine.key", b)
}

// Settle removes machine.key and box.key where the keystore holds the same bytes, and names what it removed.
// Until then a daemon rolled back to the previous binary still finds the files.
func (s *Store) Settle() ([]string, error) {
	if s.b == nil {
		return nil, nil
	}
	var gone []string
	for _, name := range []string{"machine.key", "box.key"} {
		path := filepath.Join(s.dir, name)
		file, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return gone, err
		}
		kept, err := s.b.Get(name)
		if err != nil || !bytes.Equal(kept, file) {
			return gone, fmt.Errorf("%s stays: %s does not hold the same key", name, s.b.Name())
		}
		if err := os.Remove(path); err != nil {
			return gone, err
		}
		gone = append(gone, name)
	}
	return gone, nil
}

// secret finds name in the keystore, else in its file, else makes it. A secret the keystore or the file holds but
// cannot give back is an error, never a reason to make a new one: a new machine key is a new, unpaired computer.
func (s *Store) secret(name string, mint func() ([]byte, error)) ([]byte, error) {
	path := filepath.Join(s.dir, name)
	file, ferr := os.ReadFile(path)
	if ferr != nil && !errors.Is(ferr, fs.ErrNotExist) {
		return nil, ferr
	}
	if s.b == nil {
		if ferr == nil {
			return file, nil
		}
		fresh, err := mint()
		if err != nil {
			return nil, err
		}
		return fresh, writeNew(s.dir, path, fresh)
	}
	kept, err := s.b.Get(name)
	switch {
	case err == nil:
		if ferr == nil && !bytes.Equal(kept, file) {
			return nil, fmt.Errorf("%s and %s hold different keys; neither is used", name, s.b.Name())
		}
		return kept, nil
	case !errors.Is(err, ErrNotFound):
		return nil, fmt.Errorf("the %s is in %s and cannot be read: %w", keyWord(name), s.b.Name(), err)
	}
	put := file
	if ferr != nil {
		if put, err = mint(); err != nil {
			return nil, err
		}
	} else if err := check(name, file); err != nil {
		return nil, err
	}
	if err := s.b.Put(name, put); err != nil {
		return nil, fmt.Errorf("keep the %s in %s: %w", keyWord(name), s.b.Name(), err)
	}
	back, err := s.b.Get(name)
	if err != nil || !bytes.Equal(back, put) {
		return nil, fmt.Errorf("%s did not give the %s back as written", s.b.Name(), keyWord(name))
	}
	return put, nil
}

// check refuses to move a file that is not a key: the move would carry the damage into the keystore.
func check(name string, b []byte) error {
	if name == "machine.key" {
		_, err := parseMachineKey(b)
		return err
	}
	_, err := ecdh.X25519().NewPrivateKey(b)
	return err
}

func keyWord(name string) string {
	if name == "box.key" {
		return "box key"
	}
	return "machine key"
}

func newMachineKey() ([]byte, error) {
	k, err := NewKey()
	if err != nil {
		return nil, err
	}
	return machineKeyPEM(k)
}

func machineKeyPEM(k ed25519.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

func parseMachineKey(b []byte) (ed25519.PrivateKey, error) {
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("machine.key is not PEM")
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	ek, ok := k.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("machine.key is not Ed25519")
	}
	return ek, nil
}

// writeNew writes a key file that must not exist yet, readable by its owner only.
func writeNew(dir, path string, b []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
