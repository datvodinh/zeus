package blob

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3 names a bucket on any server that speaks the S3 API (SeaweedFS, Cloudflare R2, AWS and so on).
type S3 struct {
	// Endpoint is the server's URL, e.g. http://seaweedfs:8333 or https://s3.eu-central-1.amazonaws.com.
	Endpoint string
	// Region is the bucket's region; "us-east-1" when empty, which servers that have no regions accept.
	Region string
	// Bucket holds the blobs. It is made when it is missing and the keys may make it.
	Bucket string
	// AccessKey and SecretKey sign the calls.
	AccessKey string
	SecretKey string
	// Prefix goes before every blob's name, so several stores share a bucket: one a workspace.
	Prefix string
	// Transport carries the calls; nil is the client's own. The broker counts them with it.
	Transport http.RoundTripper
}

// Use reports whether a bucket is named at all.
func (c S3) Use() bool { return c.Bucket != "" }

const (
	// s3Quick bounds a call that carries no blob; s3Transfer one that does.
	s3Quick    = 30 * time.Second
	s3Transfer = 15 * time.Minute
)

// bucket keeps sealed blobs as objects in a bucket.
type bucket struct {
	c      *minio.Client
	name   string
	prefix string
	tmp    string
}

// OpenS3 keeps blobs in the bucket and the store key in dir, as OpenSealed does (ks may be nil). Blobs an earlier start left in dir
// (the broker kept them on disk before it was given a bucket) are moved to the bucket first.
func OpenS3(ctx context.Context, dir string, c S3, ks KeySealer) (*Store, error) {
	cl, region, err := c.client()
	if err != nil {
		return nil, err
	}
	b := &bucket{c: cl, name: c.Bucket, prefix: c.Prefix, tmp: filepath.Join(dir, "tmp")}
	// Sealed blobs that were on their way to the bucket when the broker last stopped.
	_ = os.RemoveAll(b.tmp)
	if err := os.MkdirAll(b.tmp, 0o700); err != nil {
		return nil, err
	}
	key, err := loadKey(ctx, dir, ks)
	if err != nil {
		return nil, err
	}
	qctx, cancel := context.WithTimeout(ctx, s3Quick)
	defer cancel()
	ok, err := cl.BucketExists(qctx, c.Bucket)
	if err != nil {
		return nil, fmt.Errorf("s3 bucket %q: %w", c.Bucket, err)
	}
	if !ok {
		if err := cl.MakeBucket(qctx, c.Bucket, minio.MakeBucketOptions{Region: region}); err != nil {
			return nil, fmt.Errorf("make s3 bucket %q: %w", c.Bucket, err)
		}
	}
	if err := b.takeFrom(filepath.Join(dir, "objects")); err != nil {
		return nil, err
	}
	return &Store{objs: b, key: key}, nil
}

// client is a client for the server the bucket is on, and the bucket's region.
func (c S3) client() (*minio.Client, string, error) {
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, "", fmt.Errorf("s3 endpoint %q is not an http or https URL", c.Endpoint)
	}
	region := c.Region
	if region == "" {
		region = "us-east-1"
	}
	cl, err := minio.New(u.Host, &minio.Options{
		Creds: credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""), Secure: u.Scheme == "https", Region: region,
		Transport: c.Transport,
	})
	return cl, region, err
}

// takeFrom moves the sealed blobs in a disk store's folder to the bucket. Each file goes only after its upload.
func (b *bucket) takeFrom(objects string) error {
	entries, err := os.ReadDir(objects)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !nameOK.MatchString(n) || n[0] == '.' {
			continue
		}
		if err := b.commit(filepath.Join(objects, n), n); err != nil {
			return fmt.Errorf("move blob %s to the bucket: %w", n, err)
		}
	}
	return nil
}

func (b *bucket) tempDir() string { return b.tmp }

func (b *bucket) commit(tmp, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), s3Transfer)
	defer cancel()
	// An object appears whole or not at all: S3 shows it only once the upload ends.
	if _, err := b.c.FPutObject(ctx, b.name, b.prefix+name, tmp, minio.PutObjectOptions{ContentType: "application/octet-stream"}); err != nil {
		return err
	}
	return os.Remove(tmp)
}

func (b *bucket) open(name string) (io.ReadCloser, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s3Transfer)
	obj, err := b.c.GetObject(ctx, b.name, b.prefix+name, minio.GetObjectOptions{})
	if err != nil {
		cancel()
		return nil, err
	}
	// GetObject asks nothing yet: Stat does, so a missing blob is an error here and not at the first read.
	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		cancel()
		return nil, notExist(err)
	}
	return &s3Reader{Object: obj, cancel: cancel}, nil
}

// s3Reader ends the call's context when the blob is closed.
type s3Reader struct {
	*minio.Object
	cancel context.CancelFunc
}

func (r *s3Reader) Close() error {
	defer r.cancel()
	return r.Object.Close()
}

func (b *bucket) remove(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), s3Quick)
	defer cancel()
	// Removing a missing object is no error in S3.
	return b.c.RemoveObject(ctx, b.name, b.prefix+name, minio.RemoveObjectOptions{})
}

func (b *bucket) has(name string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), s3Quick)
	defer cancel()
	_, err := b.c.StatObject(ctx, b.name, b.prefix+name, minio.StatObjectOptions{})
	return err == nil
}

func (b *bucket) size(name string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s3Quick)
	defer cancel()
	st, err := b.c.StatObject(ctx, b.name, b.prefix+name, minio.StatObjectOptions{})
	if err != nil {
		return 0, notExist(err)
	}
	return st.Size, nil
}

func (b *bucket) names(prefix string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s3Transfer)
	defer cancel()
	var out []string
	for o := range b.c.ListObjects(ctx, b.name, minio.ListObjectsOptions{Prefix: b.prefix + prefix}) {
		if o.Err != nil {
			return nil, o.Err
		}
		out = append(out, strings.TrimPrefix(o.Key, b.prefix))
	}
	return out, nil
}

// notExist turns S3's "no such key" into an error that is os.ErrNotExist, as a missing file is.
func notExist(err error) error {
	if r := minio.ToErrorResponse(err); r.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%w: %s", os.ErrNotExist, r.Code)
	}
	return err
}
