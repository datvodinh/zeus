package server

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/broker/internal/worker/backup"
	"example.com/app/project/blob"
	"example.com/app/project/blob/blobtest"
)

// The broker's blob store keeps backups as backup.Store wants, on disk and in a bucket: an older broker's files
// move in, the download reads them whole and in ranges, and a move the bucket refuses keeps the file.
func TestBackupsLiveInTheBlobStoreOnDiskAndInABucket(t *testing.T) {
	t.Parallel()
	fake, url := blobtest.New(t)
	disk, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bucket, err := blob.OpenS3(t.Context(), t.TempDir(), blob.S3{Endpoint: url, Bucket: "blobs", AccessKey: "k", SecretKey: "s", Prefix: "w1/"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("0123456789", 250_000)
	for name, store := range map[string]*blob.Store{"disk": disk, "bucket": bucket} {
		s := backup.New(nil, nil, store, time.Minute, 0, backup.Hooks{}, slog.New(slog.DiscardHandler))
		dir := filepath.Join(t.TempDir(), "backups")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for p, body := range map[string]string{"p1": "sealed", "p2": big} {
			if err := os.WriteFile(filepath.Join(dir, p), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if moved, err := s.MoveFrom(dir); moved != 2 || err != nil {
			t.Fatalf("%s: MoveFrom = %d, %v", name, moved, err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("%s: the folder is still there: %v", name, err)
		}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /v1/backups/{project}", s.Download)
		get := func(project, rng string) *httptest.ResponseRecorder {
			r := httptest.NewRequest(http.MethodGet, "/v1/backups/"+project, http.NoBody)
			if rng != "" {
				r.Header.Set("Range", rng)
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			return w
		}
		if w := get("p1", ""); w.Code != http.StatusOK || w.Body.String() != "sealed" {
			t.Fatalf("%s: p1 = %d %q", name, w.Code, w.Body.String())
		}
		if w := get("p2", "bytes=2000000-2000009"); w.Code != http.StatusPartialContent || w.Body.String() != big[2000000:2000010] {
			t.Fatalf("%s: a range of p2 = %d %q", name, w.Code, w.Body.String())
		}
		if w := get("p3", ""); w.Code != http.StatusNotFound {
			t.Fatalf("%s: no backup = %d, want 404", name, w.Code)
		}
	}
	if got := fake.Keys("blobs"); len(got) != 2 || got[0] != "w1/backup-p1" {
		t.Fatalf("the bucket holds %v, want the two backups under the workspace", got)
	}

	s := backup.New(nil, nil, bucket, time.Minute, 0, backup.Hooks{}, slog.New(slog.DiscardHandler))
	dir := filepath.Join(t.TempDir(), "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "p9"), []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	fake.Fail(func(method, key string) bool { return method == http.MethodPut && key == "w1/backup-p9" })
	if moved, err := s.MoveFrom(dir); moved != 0 || err == nil {
		t.Fatalf("a move the bucket refuses: MoveFrom = %d, %v", moved, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "p9")); err != nil || string(got) != "kept" {
		t.Fatalf("the file after a refused move: %q, %v", got, err)
	}
}
