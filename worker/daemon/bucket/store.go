package bucket

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"example.com/app/project/assets"
	"example.com/app/project/files"
)

// Store is the bucket through the keys the mount keeps, opened again when the mount takes new ones (a key the broker
// made again ends the one before). The keys read the projects' assets and write only this computer's staging folder.
type Store struct {
	M *Mount
	// Machine is this computer, whose staging folder is the one its keys write.
	Machine string

	mu  sync.Mutex
	key string
	st  *assets.Store
}

func (s *Store) open(ctx context.Context) (*assets.Store, error) {
	a, err := s.M.access(ctx, false)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st != nil && s.key == a.GetAccessKey() {
		return s.st, nil
	}
	st, err := assets.Open(assets.Config{
		Endpoint: a.GetEndpoint(), Region: a.GetRegion(), Bucket: a.GetBucket(),
		AccessKey: a.GetAccessKey(), SecretKey: a.GetSecretKey(), Prefix: a.GetPrefix(),
	})
	if err != nil {
		return nil, err
	}
	s.st, s.key = st, a.GetAccessKey()
	return st, nil
}

// Ready says this worker has keys to the bucket: a broker with no bucket gives none.
func (s *Store) Ready(ctx context.Context) error {
	_, err := s.M.access(ctx, false)
	return err
}

// with runs f on the store, again for a while when the keys are new and the server does not take them yet.
func (s *Store) with(ctx context.Context, f func(st *assets.Store) error) error {
	for wait := time.Second; ; wait *= 2 {
		st, err := s.open(ctx)
		if err != nil {
			return err
		}
		err = f(st)
		if err == nil || !assets.Refused(err) || !s.M.keysNewer(time.Minute) || wait > 16*time.Second {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(wait):
		}
	}
}

// Get opens an asset.
func (s *Store) Get(ctx context.Context, project, p string) (rc io.ReadCloser, o assets.Object, err error) {
	err = s.with(ctx, func(st *assets.Store) error {
		rc, o, err = st.Get(ctx, project, p)
		return err
	})
	return rc, o, err
}

// List is a project's assets under prefix.
func (s *Store) List(ctx context.Context, project, prefix string) (out []assets.Object, err error) {
	err = s.with(ctx, func(st *assets.Store) error {
		out, err = st.List(ctx, project, prefix)
		return err
	})
	return out, err
}

// ErrChanged is a file that changed while it was sent: what reached the bucket is not the file that was hashed.
var ErrChanged = errors.New("the file changed while it was sent")

// StageFile puts the file p of dir, whose SHA-256 is sum, in this computer's staging folder as p of project for
// thread: its name there and its size. A file that no longer hashes to sum is taken back out (ErrChanged).
func (s *Store) StageFile(ctx context.Context, project, thread string, dir *os.Root, p, sum string) (key string, size int64, err error) {
	err = s.with(ctx, func(st *assets.Store) error {
		f, err := dir.Open(p)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		info, err := f.Stat()
		if err != nil {
			return err
		}
		h := sha256.New()
		key, size = st.Staged(s.Machine, project, thread, sum, p), info.Size()
		if err := st.Stage(ctx, key, io.TeeReader(f, h), size, files.Mime(p)); err != nil {
			return err
		}
		if hex.EncodeToString(h.Sum(nil)) != sum {
			_ = st.Unstage(context.WithoutCancel(ctx), key)
			return ErrChanged
		}
		return nil
	})
	return key, size, err
}

// stage puts body in this computer's staging folder as p of project for thread: its name there and its SHA-256.
func (s *Store) stage(ctx context.Context, project, thread, p string, body []byte, typ string) (key, sum string, err error) {
	h := sha256.Sum256(body)
	sum = hex.EncodeToString(h[:])
	err = s.with(ctx, func(st *assets.Store) error {
		key = st.Staged(s.Machine, project, thread, sum, p)
		return st.Stage(ctx, key, bytes.NewReader(body), int64(len(body)), typ)
	})
	return key, sum, err
}

func (s *Store) unstage(ctx context.Context, key string) error {
	return s.with(ctx, func(st *assets.Store) error { return st.Unstage(ctx, key) })
}
