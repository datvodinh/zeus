package bucket

import (
	"bytes"
	"context"
	"io"
	"sync"
	"time"

	"example.com/app/project/assets"
)

// Store is the bucket as the project side on this computer uses it: the projects' assets through the keys the mount
// keeps, opened again when the mount takes new ones (a key the broker made again ends the one before).
type Store struct {
	M *Mount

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

// Put writes an asset; r must be a reader the store can read again (a bytes.Reader), as a retry rereads it.
func (s *Store) Put(ctx context.Context, project, p string, r io.Reader, size int64, typ string) error {
	body, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return s.with(ctx, func(st *assets.Store) error { return st.Put(ctx, project, p, bytes.NewReader(body), size, typ) })
}

// Get opens an asset.
func (s *Store) Get(ctx context.Context, project, p string) (rc io.ReadCloser, o assets.Object, err error) {
	err = s.with(ctx, func(st *assets.Store) error {
		rc, o, err = st.Get(ctx, project, p)
		return err
	})
	return rc, o, err
}

// Delete removes an asset.
func (s *Store) Delete(ctx context.Context, project, p string) error {
	return s.with(ctx, func(st *assets.Store) error { return st.Delete(ctx, project, p) })
}

// List is a project's assets under prefix.
func (s *Store) List(ctx context.Context, project, prefix string) (out []assets.Object, err error) {
	err = s.with(ctx, func(st *assets.Store) error {
		out, err = st.List(ctx, project, prefix)
		return err
	})
	return out, err
}
