package blob

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ErrTooBig is returned by Put when the payload passes the limit; nothing is kept.
var ErrTooBig = errors.New("blob is over the size limit")

const (
	chunk = 1 << 20
	magic = "BLB1"
)

var nameOK = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

// Store keeps blobs on local disk, each sealed with its project's key (derived from the store key) in 1 MiB chunks
// bound to the blob's name, its position and whether it is the last.
type Store struct {
	dir string
	key []byte
}

// Open loads (or creates) the store key in dir.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "objects"), 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "blob.key")
	key, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, key, 0o600); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if len(key) != 32 {
		return nil, errors.New("blob.key must be 32 bytes")
	}
	return &Store{dir: dir, key: key}, nil
}

func (s *Store) aead(project string) (cipher.AEAD, error) {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte("project:" + project))
	blk, err := aes.NewCipher(m.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(blk)
}

func (s *Store) path(name string) (string, error) {
	if !nameOK.MatchString(name) {
		return "", fmt.Errorf("bad blob name %q", name)
	}
	return filepath.Join(s.dir, "objects", name), nil
}

func aad(name string, n uint32, last bool) []byte {
	b := append([]byte(name), 0, 0, 0, 0, 0)
	binary.BigEndian.PutUint32(b[len(name):], n)
	if last {
		b[len(b)-1] = 1
	}
	return b
}

// Put seals r under name for project, keeping at most limit plain bytes (0 = no limit). It returns the plain size.
func (s *Store) Put(project, name string, r io.Reader, limit int64) (int64, error) {
	p, err := s.path(name)
	if err != nil {
		return 0, err
	}
	a, err := s.aead(project)
	if err != nil {
		return 0, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".put-*")
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	prefix := make([]byte, a.NonceSize()-4)
	if _, err := rand.Read(prefix); err != nil {
		return 0, err
	}
	if _, err := tmp.Write(append([]byte(magic), prefix...)); err != nil {
		return 0, err
	}
	buf := make([]byte, chunk)
	var total int64
	for n := uint32(0); ; n++ {
		k, rerr := io.ReadFull(r, buf)
		if rerr != nil && rerr != io.EOF && !errors.Is(rerr, io.ErrUnexpectedEOF) {
			_ = tmp.Close()
			return 0, rerr
		}
		total += int64(k)
		if limit > 0 && total > limit {
			_ = tmp.Close()
			return total, ErrTooBig
		}
		last := k < chunk
		nonce := binary.BigEndian.AppendUint32(append([]byte(nil), prefix...), n)
		sealed := a.Seal(nil, nonce, buf[:k], aad(name, n, last))
		hdr := binary.BigEndian.AppendUint32(nil, uint32(len(sealed)))
		if _, err := tmp.Write(append(hdr, sealed...)); err != nil {
			_ = tmp.Close()
			return 0, err
		}
		if last {
			break
		}
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	return total, os.Rename(tmp.Name(), p)
}

// Get writes the plain blob to w. A blob cut short or sealed for another project or name fails.
func (s *Store) Get(project, name string, w io.Writer) error {
	p, err := s.path(name)
	if err != nil {
		return err
	}
	a, err := s.aead(project)
	if err != nil {
		return err
	}
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, len(magic)+a.NonceSize()-4)
	if _, err := io.ReadFull(f, head); err != nil || string(head[:len(magic)]) != magic {
		return errors.New("not a sealed blob")
	}
	prefix := head[len(magic):]
	var hdr [4]byte
	for n := uint32(0); ; n++ {
		if _, err := io.ReadFull(f, hdr[:]); err != nil {
			return errors.New("sealed blob is cut short")
		}
		size := binary.BigEndian.Uint32(hdr[:])
		if size > chunk+uint32(a.Overhead()) {
			return errors.New("sealed blob is damaged")
		}
		sealed := make([]byte, size)
		if _, err := io.ReadFull(f, sealed); err != nil {
			return errors.New("sealed blob is cut short")
		}
		nonce := binary.BigEndian.AppendUint32(append([]byte(nil), prefix...), n)
		last := int(size)-a.Overhead() < chunk
		plain, err := a.Open(nil, nonce, sealed, aad(name, n, last))
		if err != nil {
			return errors.New("sealed blob does not open")
		}
		if _, err := w.Write(plain); err != nil {
			return err
		}
		if last {
			return nil
		}
	}
}

// Delete removes a blob; a missing one is fine.
func (s *Store) Delete(name string) error {
	p, err := s.path(name)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Has reports whether the blob exists.
func (s *Store) Has(name string) bool {
	p, err := s.path(name)
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

// Names are the blobs whose name starts with prefix.
func (s *Store) Names(prefix string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, "objects"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if n := e.Name(); strings.HasPrefix(n, prefix) && nameOK.MatchString(n) && n[0] != '.' {
			out = append(out, n)
		}
	}
	return out, nil
}
