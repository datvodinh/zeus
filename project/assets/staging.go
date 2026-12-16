package assets

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"

	"example.com/app/shared/common/bucketpath"
)

var (
	// ErrStale is a staged file that is gone, or no longer the bytes it was proposed with.
	ErrStale = errors.New("the staged file changed since it was proposed")
	// ErrNotStaged is a name that is not a file staged in this workspace for that path of that project.
	ErrNotStaged = errors.New("not a file staged for that path of that project")
)

// Staged is where machine stages p of project for thread, the bytes that hash to sum: a name in that computer's
// staging folder, the only place its keys write.
func (s *Store) Staged(machine, project, thread, sum, p string) string {
	return bucketpath.Staged(bucketpath.Workspace(s.prefix), machine, project, thread, sum, p)
}

// staged reads key as a file in a computer's staging folder of this store's workspace.
func (s *Store) staged(key string) (bucketpath.Stage, bool) {
	st, ok := bucketpath.ParseStaged(key)
	if !ok || st.Workspace != bucketpath.Workspace(s.prefix) || Clean(st.Path) != st.Path {
		return bucketpath.Stage{}, false
	}
	return st, true
}

// Stage writes r at key, a name Staged gave.
func (s *Store) Stage(ctx context.Context, key string, r io.Reader, size int64, typ string) error {
	if _, ok := s.staged(key); !ok {
		return fmt.Errorf("%w: %q", ErrNotStaged, key)
	}
	_, err := s.c.PutObject(ctx, s.bucket, key, r, size, minio.PutObjectOptions{ContentType: typ})
	return err
}

// Promote puts the staged file key at p of project, the path and hash it was staged with, when its bytes still hash
// to sum, and takes it out of staging: ErrStale when they do not, or it is gone. It checks a copy no computer can
// write, so what lands is what it hashed. Only the broker's keys may write the assets.
func (s *Store) Promote(ctx context.Context, project, key, p, sum string) (int64, error) {
	st, ok := s.staged(key)
	if !ok || st.Project != project || st.Path != Clean(p) || st.SHA256 != sum {
		return 0, fmt.Errorf("%w: %q to %q", ErrNotStaged, key, p)
	}
	to := st.Path
	raw := make([]byte, 12)
	_, _ = rand.Read(raw)
	tmp := bucketpath.Promoting(bucketpath.Workspace(s.prefix)) + hex.EncodeToString(raw)
	if err := s.copy(ctx, key, tmp); err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return 0, ErrStale
		}
		return 0, err
	}
	defer func() { _ = s.c.RemoveObject(context.WithoutCancel(ctx), s.bucket, tmp, minio.RemoveObjectOptions{}) }()
	o, err := s.c.GetObject(ctx, s.bucket, tmp, minio.GetObjectOptions{})
	if err != nil {
		return 0, err
	}
	h := sha256.New()
	n, err := io.Copy(h, o)
	_ = o.Close()
	if err != nil {
		return 0, err
	}
	if hex.EncodeToString(h.Sum(nil)) != sum {
		return 0, ErrStale
	}
	if err := s.copy(ctx, tmp, s.Key(project, to)); err != nil {
		return 0, err
	}
	_ = s.c.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
	return n, nil
}

// Unstage removes a staged file; one already gone is not an error.
func (s *Store) Unstage(ctx context.Context, key string) error {
	if _, ok := s.staged(key); !ok {
		return fmt.Errorf("%w: %q", ErrNotStaged, key)
	}
	return s.c.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}

func (s *Store) copy(ctx context.Context, from, to string) error {
	_, err := s.c.CopyObject(ctx, minio.CopyDestOptions{Bucket: s.bucket, Object: to}, minio.CopySrcOptions{Bucket: s.bucket, Object: from})
	return err
}
