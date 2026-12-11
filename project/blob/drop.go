package blob

import (
	"context"
	"fmt"
	"regexp"

	"github.com/minio/minio-go/v7"
)

// folderPrefix is a prefix DropS3 deletes under: one folder at the top of the bucket, such as a workspace's.
var folderPrefix = regexp.MustCompile(`^[A-Za-z0-9_-]+/$`)

// DropS3 deletes every object under c.Prefix, the blobs of one store that shares the bucket, and returns how many
// it deleted. A store that is gone takes its blobs with it; the store key is not needed for that.
func DropS3(ctx context.Context, c S3) (int, error) {
	if !folderPrefix.MatchString(c.Prefix) {
		return 0, fmt.Errorf("s3 prefix %q is not one folder: refusing to delete under it", c.Prefix)
	}
	cl, _, err := c.client()
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, s3Transfer)
	defer cancel()
	n := 0
	for o := range cl.ListObjects(ctx, c.Bucket, minio.ListObjectsOptions{Prefix: c.Prefix, Recursive: true}) {
		if o.Err != nil {
			return n, notExistBucket(o.Err)
		}
		if err := cl.RemoveObject(ctx, c.Bucket, o.Key, minio.RemoveObjectOptions{}); err != nil {
			return n, fmt.Errorf("delete %s: %w", o.Key, err)
		}
		n++
	}
	return n, nil
}

// notExistBucket is nil for a bucket that does not exist: nothing is under the prefix.
func notExistBucket(err error) error {
	if minio.ToErrorResponse(err).Code == "NoSuchBucket" {
		return nil
	}
	return err
}
