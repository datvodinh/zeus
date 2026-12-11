package blob

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"example.com/app/project/blob/blobtest"
)

func openS3(t *testing.T, url, dir, prefix string) *Store {
	t.Helper()
	s, err := OpenS3(context.Background(), dir, S3{Endpoint: url, Bucket: "blobs", AccessKey: "k", SecretKey: "s", Prefix: prefix}, nil)
	if err != nil {
		t.Fatalf("OpenS3: %v", err)
	}
	return s
}

func TestS3UseNeedsABucket(t *testing.T) {
	t.Parallel()
	if (S3{Endpoint: "http://x"}).Use() {
		t.Error("Use = true with no bucket")
	}
	if !(S3{Bucket: "b"}).Use() {
		t.Error("Use = false with a bucket")
	}
}

func TestOpenS3RefusesABadEndpoint(t *testing.T) {
	t.Parallel()
	for _, endpoint := range []string{"", "seaweedfs:8333", "ftp://host", "http://", "://x", "http://bad host"} {
		_, err := OpenS3(context.Background(), t.TempDir(), S3{Endpoint: endpoint, Bucket: "b"}, nil)
		if err == nil || !strings.Contains(err.Error(), "not an http or https URL") {
			t.Errorf("OpenS3(%q) error = %v, want the endpoint refusal", endpoint, err)
		}
	}
}

func TestOpenS3MakesTheBucketAndKeepsBlobsUnderThePrefix(t *testing.T) {
	t.Parallel()
	fake, url := blobtest.New(t)
	dir := t.TempDir()
	s := openS3(t, url, dir, "ws1/")
	plain := random(t, chunk+77)
	if n, err := s.Put("p1", "a", bytes.NewReader(plain), 0); err != nil || n != int64(len(plain)) {
		t.Fatalf("Put = %d, %v", n, err)
	}
	if got := fake.Keys("blobs"); !slices.Equal(got, []string{"ws1/a"}) {
		t.Fatalf("bucket holds %v, want ws1/a", got)
	}
	if got := get(t, s, "a"); !bytes.Equal(got, plain) {
		t.Fatal("Get returned other bytes than were put")
	}
	if !s.Has("a") || s.Has("b") {
		t.Errorf("Has(a) = %v, Has(b) = %v", s.Has("a"), s.Has("b"))
	}
	names, err := s.Names("")
	if err != nil || !slices.Equal(names, []string{"a"}) {
		t.Errorf("Names = %v, %v; want the name without the prefix", names, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "tmp")); len(entries) != 0 {
		t.Errorf("%d sealed files were left on disk after the upload", len(entries))
	}
	if err := s.Get("p1", "missing", io.Discard); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Get of a missing blob: %v, want os.ErrNotExist", err)
	}
	for range 2 {
		if err := s.Delete("a"); err != nil {
			t.Fatalf("Delete: %v", err)
		}
	}
	if s.Has("a") {
		t.Error("Has = true after Delete")
	}
}

func TestOpenS3MovesBlobsADiskStoreLeft(t *testing.T) {
	t.Parallel()
	fake, url := blobtest.New(t)
	dir := t.TempDir()
	disk, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := disk.Put("p1", "old", strings.NewReader("from disk"), 0); err != nil {
		t.Fatal(err)
	}
	stray := filepath.Join(dir, "objects", ".put-1")
	if err := os.WriteFile(stray, []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := openS3(t, url, dir, "")
	if got := fake.Keys("blobs"); !slices.Equal(got, []string{"old"}) {
		t.Fatalf("bucket holds %v, want only the blob", got)
	}
	if got := string(get(t, s, "old")); got != "from disk" {
		t.Fatalf("Get = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "objects", "old")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the file is still on disk after its upload: %v", err)
	}
	if _, err := os.Stat(stray); err != nil {
		t.Errorf("a file that is no blob was touched: %v", err)
	}
}

func TestOpenS3FailsWhenTheServerRefuses(t *testing.T) {
	t.Parallel()
	fake, url := blobtest.New(t)
	fake.Refuse(http.StatusForbidden)
	_, err := OpenS3(context.Background(), t.TempDir(), S3{Endpoint: url, Bucket: "blobs", AccessKey: "k", SecretKey: "s"}, nil)
	if err == nil || !strings.Contains(err.Error(), `s3 bucket "blobs"`) {
		t.Fatalf("OpenS3 error = %v, want one naming the bucket", err)
	}
}

func TestS3PutThatCannotUploadFailsAndKeepsNothing(t *testing.T) {
	t.Parallel()
	fake, url := blobtest.New(t)
	s := openS3(t, url, t.TempDir(), "")
	fake.Refuse(http.StatusForbidden)
	if _, err := s.Put("p1", "a", strings.NewReader("x"), 0); err == nil {
		t.Fatal("Put succeeded though the server refused")
	}
	if _, err := s.Names(""); err == nil {
		t.Error("Names succeeded though the server refused")
	}
	fake.Refuse(0)
	if got := fake.Keys("blobs"); len(got) != 0 {
		t.Fatalf("bucket holds %v after a refused upload", got)
	}
}

func TestDropS3DeletesOnlyThePrefixItIsGiven(t *testing.T) {
	t.Parallel()
	fake, url := blobtest.New(t)
	for _, k := range []string{"w_a/one", "w_a/two", "w_ab/one", "w_a", "w_b/one", "other"} {
		fake.Set("blobs", k, []byte(k))
	}
	c := S3{Endpoint: url, Bucket: "blobs", AccessKey: "k", SecretKey: "s", Prefix: "w_a/"}
	for range 2 {
		if n, err := DropS3(context.Background(), c); err != nil {
			t.Fatalf("DropS3: %d, %v", n, err)
		}
	}
	if got := fake.Keys("blobs"); !slices.Equal(got, []string{"other", "w_a", "w_ab/one", "w_b/one"}) {
		t.Fatalf("bucket holds %v, want everything but w_a/", got)
	}
}

func TestDropS3RefusesAPrefixThatIsNotOneFolder(t *testing.T) {
	t.Parallel()
	fake, url := blobtest.New(t)
	fake.Set("blobs", "w_a/one", []byte("x"))
	for _, prefix := range []string{"", "/", "w_a", "w_a/b/", "../", "a b/"} {
		if _, err := DropS3(context.Background(), S3{Endpoint: url, Bucket: "blobs", Prefix: prefix}); err == nil {
			t.Errorf("DropS3(prefix %q) deleted with no error", prefix)
		}
	}
	if got := fake.Keys("blobs"); len(got) != 1 {
		t.Fatalf("a refused drop deleted objects: %v", got)
	}
}

func TestDropS3FailsWhenAnObjectStays(t *testing.T) {
	t.Parallel()
	fake, url := blobtest.New(t)
	fake.Set("blobs", "w_a/one", []byte("x"))
	fake.Fail(func(method, _ string) bool { return method == http.MethodDelete })
	if _, err := DropS3(context.Background(), S3{Endpoint: url, Bucket: "blobs", Prefix: "w_a/"}); err == nil {
		t.Fatal("DropS3 said nothing when the bucket refused a delete")
	}
}
