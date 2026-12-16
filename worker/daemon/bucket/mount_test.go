package bucket

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

var access = &pb.BucketAccess{Endpoint: "https://s3.example.com", Bucket: "b", Region: "us-east-1", Prefix: "w1/assets/", AccessKey: "AK", SecretKey: "SK"}

func TestTheKeysStayOutOfTheCommandLine(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		args := Args(goos, "/mnt/assets", access)
		if strings.Contains(strings.Join(args, " "), "SK") || strings.Contains(strings.Join(args, " "), "AK") {
			t.Fatalf("%s: keys in %v", goos, args)
		}
		if args[1] != "zassets:b/w1/assets/" || args[2] != "/mnt/assets" {
			t.Fatalf("%s: %v", goos, args)
		}
		want := map[string]string{"darwin": "nfsmount", "linux": "mount", "windows": "mount"}[goos]
		if args[0] != want {
			t.Fatalf("%s mounts with %s", goos, args[0])
		}
		if !slices.Contains(args, "--read-only") {
			t.Fatalf("%s mounts the assets writable: %v", goos, args)
		}
	}
	env := Env(access)
	for _, want := range []string{"RCLONE_CONFIG_ZASSETS_SECRET_ACCESS_KEY=SK", "RCLONE_CONFIG_ZASSETS_ENDPOINT=https://s3.example.com", "RCLONE_CONFIG_ZASSETS_NO_CHECK_BUCKET=true"} {
		if !slices.Contains(env, want) {
			t.Fatalf("no %s in %v", want, env)
		}
	}
}

func TestKeysAreKeptAndAskedForAgainWhenFresh(t *testing.T) {
	dir := t.TempDir()
	asks := 0
	m := &Mount{Keys: filepath.Join(dir, "bucket.json"), Ask: func(context.Context) (*pb.BucketAccess, error) {
		asks++
		return &pb.BucketAccess{AccessKey: "AK" + strings.Repeat("x", asks), SecretKey: "SK"}, nil
	}}
	a, err := m.access(context.Background(), false)
	if err != nil || asks != 1 || a.AccessKey != "AKx" {
		t.Fatalf("%+v %v %d", a, err, asks)
	}
	if st, _ := os.Stat(m.Keys); st.Mode().Perm() != 0o600 {
		t.Fatalf("the keys file is %v", st.Mode())
	}
	if a, _ = m.access(context.Background(), false); asks != 1 || a.AccessKey != "AKx" {
		t.Fatalf("asked again for kept keys: %d", asks)
	}
	if a, _ = m.access(context.Background(), true); asks != 2 || a.AccessKey != "AKxx" {
		t.Fatalf("fresh did not ask: %d", asks)
	}
}
