// Package assets is a project's folder in the S3 bucket: binaries, text of 5 MB or more and text holding a secret
// no one could redact, kept as they are, not sealed (D5). The objects of every project of a workspace are under
// <workspace>/assets/<project>/, which every worker mounts read-write with its own keys (D18, D19).
package assets

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Config names the bucket and the folder under it that holds the workspace's assets.
type Config struct {
	Endpoint, Region, Bucket string
	AccessKey, SecretKey     string
	// Prefix is <workspace>/assets/, with its slash.
	Prefix string
}

// Use reports whether a bucket is named.
func (c Config) Use() bool { return c.Endpoint != "" && c.Bucket != "" }

// Store reads and writes the projects' folders.
type Store struct {
	c      *minio.Client
	bucket string
	prefix string
}

// Object is one asset: its path in the project's folder, size, type and when it was last written.
type Object struct {
	Path     string
	Size     int64
	Type     string
	Modified time.Time
}

// ErrNotFound is an asset that is not there.
var ErrNotFound = errors.New("no such asset")

// Refused says the server turned the keys away: on some S3 servers new keys take a few seconds to work.
func Refused(err error) bool {
	switch minio.ToErrorResponse(err).Code {
	case "AccessDenied", "InvalidAccessKeyId", "SignatureDoesNotMatch", "Forbidden":
		return true
	}
	return false
}

// Open connects to the bucket.
func Open(c Config) (*Store, error) {
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("s3 endpoint %q is not an http or https URL", c.Endpoint)
	}
	region := c.Region
	if region == "" {
		region = "us-east-1"
	}
	cl, err := minio.New(u.Host, &minio.Options{Creds: credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""), Secure: u.Scheme == "https", Region: region})
	if err != nil {
		return nil, err
	}
	return &Store{c: cl, bucket: c.Bucket, prefix: c.Prefix}, nil
}

// Clean is a path in a project's folder, or "" when it is not one: relative, no "..", no empty part.
func Clean(p string) string {
	p = strings.TrimPrefix(p, "/")
	if p == "" || path.Clean(p) != p || p == "." || strings.HasPrefix(p, "../") || strings.Contains(p, "/../") {
		return ""
	}
	return p
}

// Key is the object's name in the bucket.
func (s *Store) Key(project, p string) string { return s.prefix + project + "/" + p }

// Put writes the asset at p of project.
func (s *Store) Put(ctx context.Context, project, p string, r io.Reader, size int64, typ string) error {
	if Clean(p) == "" || Clean(project) == "" || strings.Contains(project, "/") {
		return fmt.Errorf("bad asset path %q", p)
	}
	_, err := s.c.PutObject(ctx, s.bucket, s.Key(project, p), r, size, minio.PutObjectOptions{ContentType: typ})
	return err
}

// Get opens the asset at p of project.
func (s *Store) Get(ctx context.Context, project, p string) (io.ReadCloser, Object, error) {
	o, err := s.c.GetObject(ctx, s.bucket, s.Key(project, p), minio.GetObjectOptions{})
	if err != nil {
		return nil, Object{}, err
	}
	st, err := o.Stat()
	if err != nil {
		_ = o.Close()
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, Object{}, ErrNotFound
		}
		return nil, Object{}, err
	}
	return o, Object{Path: p, Size: st.Size, Type: st.ContentType, Modified: st.LastModified}, nil
}

// Delete removes the asset at p of project; one already gone is not an error.
func (s *Store) Delete(ctx context.Context, project, p string) error {
	return s.c.RemoveObject(ctx, s.bucket, s.Key(project, p), minio.RemoveObjectOptions{})
}

// List is every asset of project under prefix, in name order.
func (s *Store) List(ctx context.Context, project, prefix string) ([]Object, error) {
	root := s.Key(project, "")
	var out []Object
	for o := range s.c.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Prefix: root + prefix, Recursive: true}) {
		if o.Err != nil {
			return nil, o.Err
		}
		out = append(out, Object{Path: strings.TrimPrefix(o.Key, root), Size: o.Size, Type: o.ContentType, Modified: o.LastModified})
	}
	return out, nil
}
