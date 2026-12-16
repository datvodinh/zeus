// Package blobtest is a bucket for the tests of what keeps blobs in S3: the little of the S3 API the store uses,
// kept in memory.
package blobtest

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// S3 is an S3 server in memory.
type S3 struct {
	mu      sync.Mutex
	buckets map[string]map[string][]byte
	refuse  int
	fail    func(method, key string) bool
}

// New starts a server for the test and gives its URL.
func New(t testing.TB) (*S3, string) {
	t.Helper()
	f := &S3{buckets: map[string]map[string][]byte{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, srv.URL
}

// Refuse answers every call with status (403, say); 0 answers them again.
func (f *S3) Refuse(status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refuse = status
}

// Fail refuses a call on an object (403, which the client does not retry) when fail says so; nil fails none.
func (f *S3) Fail(fail func(method, key string) bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail = fail
}

// Keys are the bucket's object keys in order.
func (f *S3) Keys(bucket string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for k := range f.buckets[bucket] {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Set puts bytes as an object, as another writer of the bucket would.
func (f *S3) Set(bucket, key string, body []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.buckets[bucket] == nil {
		f.buckets[bucket] = map[string][]byte{}
	}
	f.buckets[bucket][key] = body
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

func (f *S3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.refuse != 0 {
		s3Error(w, f.refuse, "AccessDenied")
		return
	}
	bucket, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if key != "" && f.fail != nil && f.fail(r.Method, key) {
		s3Error(w, http.StatusForbidden, "AccessDenied")
		return
	}
	objs, ok := f.buckets[bucket]
	switch {
	case key == "" && r.Method == http.MethodPut:
		f.buckets[bucket] = map[string][]byte{}
	case !ok:
		s3Error(w, http.StatusNotFound, "NoSuchBucket")
	case key == "" && r.Method == http.MethodHead:
	case key == "" && r.Method == http.MethodGet:
		list(w, objs, r.URL.Query().Get("prefix"))
	case r.Method == http.MethodPut && r.Header.Get("X-Amz-Copy-Source") != "":
		f.copyObject(w, r, objs, key)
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

func list(w http.ResponseWriter, objs map[string][]byte, prefix string) {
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

// copyObject is a server-side copy (CopyObject) from another key of a bucket.
func (f *S3) copyObject(w http.ResponseWriter, r *http.Request, objs map[string][]byte, key string) {
	src, err := url.PathUnescape(r.Header.Get("X-Amz-Copy-Source"))
	if err != nil {
		s3Error(w, http.StatusBadRequest, "InvalidArgument")
		return
	}
	bucket, from, _ := strings.Cut(strings.TrimPrefix(src, "/"), "/")
	b, ok := f.buckets[bucket][from]
	if !ok {
		s3Error(w, http.StatusNotFound, "NoSuchKey")
		return
	}
	objs[key] = bytes.Clone(b)
	w.Header().Set("Content-Type", "application/xml")
	_, _ = io.WriteString(w, `<CopyObjectResult><ETag>"etag"</ETag><LastModified>2026-01-01T00:00:00.000Z</LastModified></CopyObjectResult>`)
}
