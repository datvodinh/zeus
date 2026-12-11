package blob

import (
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeS3 is the little of the S3 API the store uses, kept in memory.
type fakeS3 struct {
	mu      sync.Mutex
	buckets map[string]map[string][]byte
	// refuse answers every call with this status when set.
	refuse int
}

func newFakeS3(t *testing.T) (*fakeS3, string) {
	t.Helper()
	f := &fakeS3{buckets: map[string]map[string][]byte{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, srv.URL
}

func s3Error(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, `<?xml version="1.0"?><Error><Code>`+code+`</Code><Message>`+code+`</Message></Error>`)
}

// body reads an upload, plain or in the signed chunks the client sends over plain HTTP.
func body(r *http.Request) ([]byte, error) {
	if !strings.HasPrefix(r.Header.Get("X-Amz-Content-Sha256"), "STREAMING-") {
		return io.ReadAll(r.Body)
	}
	br := bufio.NewReader(r.Body)
	var out []byte
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		size, err := strconv.ParseInt(strings.TrimSpace(strings.SplitN(line, ";", 2)[0]), 16, 64)
		if err != nil {
			return nil, err
		}
		if size == 0 {
			return out, nil
		}
		part := make([]byte, size+2)
		if _, err := io.ReadFull(br, part); err != nil {
			return nil, err
		}
		out = append(out, part[:size]...)
	}
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.refuse != 0 {
		s3Error(w, f.refuse, "AccessDenied")
		return
	}
	bucket, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	objs, ok := f.buckets[bucket]
	switch {
	case key == "" && r.Method == http.MethodPut:
		f.buckets[bucket] = map[string][]byte{}
	case !ok:
		s3Error(w, http.StatusNotFound, "NoSuchBucket")
	case key == "" && r.Method == http.MethodHead:
	case key == "" && r.Method == http.MethodGet:
		f.list(w, objs, r.URL.Query().Get("prefix"))
	case r.Method == http.MethodPut:
		b, err := body(r)
		if err != nil {
			s3Error(w, http.StatusBadRequest, "IncompleteBody")
			return
		}
		objs[key] = b
		w.Header().Set("ETag", `"etag"`)
	case r.Method == http.MethodDelete:
		delete(objs, key)
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		b, ok := objs[key]
		if !ok {
			s3Error(w, http.StatusNotFound, "NoSuchKey")
			return
		}
		w.Header().Set("ETag", `"etag"`)
		http.ServeContent(w, r, "", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), bytes.NewReader(b))
	default:
		s3Error(w, http.StatusMethodNotAllowed, "MethodNotAllowed")
	}
}

func (f *fakeS3) list(w http.ResponseWriter, objs map[string][]byte, prefix string) {
	type content struct {
		Key          string
		Size         int
		LastModified string
	}
	var res struct {
		XMLName  xml.Name `xml:"ListBucketResult"`
		Contents []content
	}
	for k, v := range objs {
		if strings.HasPrefix(k, prefix) {
			res.Contents = append(res.Contents, content{Key: k, Size: len(v), LastModified: "2026-01-01T00:00:00.000Z"})
		}
	}
	w.Header().Set("Content-Type", "application/xml")
	_ = xml.NewEncoder(w).Encode(res)
}

func (f *fakeS3) keys(bucket string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for k := range f.buckets[bucket] {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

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
	fake, url := newFakeS3(t)
	dir := t.TempDir()
	s := openS3(t, url, dir, "ws1/")
	plain := random(t, chunk+77)
	if n, err := s.Put("p1", "a", bytes.NewReader(plain), 0); err != nil || n != int64(len(plain)) {
		t.Fatalf("Put = %d, %v", n, err)
	}
	if got := fake.keys("blobs"); !slices.Equal(got, []string{"ws1/a"}) {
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
	fake, url := newFakeS3(t)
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
	if got := fake.keys("blobs"); !slices.Equal(got, []string{"old"}) {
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
	fake, url := newFakeS3(t)
	fake.refuse = http.StatusForbidden
	_, err := OpenS3(context.Background(), t.TempDir(), S3{Endpoint: url, Bucket: "blobs", AccessKey: "k", SecretKey: "s"}, nil)
	if err == nil || !strings.Contains(err.Error(), `s3 bucket "blobs"`) {
		t.Fatalf("OpenS3 error = %v, want one naming the bucket", err)
	}
}

func TestS3PutThatCannotUploadFailsAndKeepsNothing(t *testing.T) {
	t.Parallel()
	fake, url := newFakeS3(t)
	s := openS3(t, url, t.TempDir(), "")
	fake.mu.Lock()
	fake.refuse = http.StatusForbidden
	fake.mu.Unlock()
	if _, err := s.Put("p1", "a", strings.NewReader("x"), 0); err == nil {
		t.Fatal("Put succeeded though the server refused")
	}
	if _, err := s.Names(""); err == nil {
		t.Error("Names succeeded though the server refused")
	}
	fake.mu.Lock()
	fake.refuse = 0
	fake.mu.Unlock()
	if got := fake.keys("blobs"); len(got) != 0 {
		t.Fatalf("bucket holds %v after a refused upload", got)
	}
}
