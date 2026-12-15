//go:build integration

package bucket

import (
	"context"
	"os"
	"testing"
)

// The pinned rclone downloads and passes its check (needs the network).
func TestEnsureDownloadsThePinnedRclone(t *testing.T) {
	if os.Getenv("BUCKET_DOWNLOAD") == "" {
		t.Skip("set BUCKET_DOWNLOAD=1 to download rclone")
	}
	dir := os.Getenv("BUCKET_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	bin, err := Ensure(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(bin)
}
