package bucket

import (
	"strings"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a computer with keys of its own never mounted the assets of a workspace that had none yet: its key cannot
// read the folder's own name, and rclone took the empty folder for a file. Property: whatever the bucket, prefix and
// system, the mount's source is the assets folder and ends in one slash, so rclone takes it for a folder.
func TestTheMountSourceIsAlwaysAFolder(t *testing.T) {
	seg := rapid.StringMatching(`[a-z0-9_.-]{1,12}`)
	rapid.Check(t, func(t *rapid.T) {
		bucket := seg.Draw(t, "bucket")
		folder := strings.Join(rapid.SliceOfN(seg, 1, 3).Draw(t, "folders"), "/")
		prefix := folder + rapid.SampledFrom([]string{"", "/"}).Draw(t, "slash")
		goos := rapid.SampledFrom([]string{"darwin", "linux", "windows"}).Draw(t, "goos")
		src := Args(goos, "/mnt/assets", &pb.BucketAccess{Bucket: bucket, Prefix: prefix})[1]
		if !strings.HasSuffix(src, "/") || strings.HasSuffix(src, "//") {
			t.Fatalf("source %q of prefix %q does not end in one slash", src, prefix)
		}
		if got := strings.TrimSuffix(strings.TrimPrefix(src, remote+":"+bucket+"/"), "/"); got != folder {
			t.Fatalf("source %q mounts %q, not %q", src, got, folder)
		}
	})
}
