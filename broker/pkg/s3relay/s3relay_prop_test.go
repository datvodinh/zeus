package s3relay

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"pgregory.net/rapid"
)

// seen is what the S3 server was asked: the request line, Host, signature, body and any forwarded host.
type seen struct {
	uri, host, auth, body, forwarded string
}

// Bug: the stack gave workers the S3 server's address on its own network, so no worker mounted the projects'
// assets. Property: whatever a worker asks for in the bucket, the server gets the request as the worker signed it
// (path, query, Host, signature, body), and nothing else that reaches the broker gets to the server.
func TestASignedRequestForTheBucketReachesTheServerAsItWasSigned(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var got []seen
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, seen{r.RequestURI, r.Host, r.Header.Get("Authorization"), string(b), r.Header.Get("X-Forwarded-Host")})
		mu.Unlock()
		w.WriteHeader(http.StatusTeapot)
	}))
	t.Cleanup(server.Close)
	h, err := Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }), server.URL, "broker")
	if err != nil {
		t.Fatal(err)
	}
	segment := rapid.StringMatching(`([A-Za-z0-9._~-]|%2[0-9A-F]){1,8}`)
	rapid.Check(t, func(rt *rapid.T) {
		mu.Lock()
		got = nil
		mu.Unlock()
		bucket := rapid.SampledFrom([]string{"broker", "brokers", "other", "v1"}).Draw(rt, "bucket")
		path := "/" + strings.Join(append([]string{bucket}, rapid.SliceOfN(segment, 0, 4).Draw(rt, "key")...), "/")
		query := rapid.SampledFrom([]string{"", "?list-type=2&prefix=w_1%2Fassets%2F&delimiter=%2F", "?uploads", "?partNumber=1&uploadId=x"}).Draw(rt, "query")
		auth := rapid.SampledFrom([]string{"", "AWS4-HMAC-SHA256 Credential=k/x, SignedHeaders=host, Signature=ab", "Basic eDp5"}).Draw(rt, "authorization")
		host := rapid.SampledFrom([]string{"zeus.example.com", "localhost:8080", "Zeus.Example.com:443"}).Draw(rt, "host")
		body := rapid.StringMatching(`[a-z]{0,20}`).Draw(rt, "body")
		r := httptest.NewRequest(rapid.SampledFrom([]string{http.MethodGet, http.MethodPut, http.MethodHead, http.MethodDelete}).Draw(rt, "method"), path+query, strings.NewReader(body))
		r.Host = host
		if auth != "" {
			r.Header.Set("Authorization", auth)
		}
		r.Header.Set("X-Forwarded-Host", "evil.example")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		mu.Lock()
		defer mu.Unlock()
		relayed := bucket == "broker" && strings.HasPrefix(auth, "AWS4-HMAC-SHA256 ")
		if !relayed {
			if len(got) != 0 || w.Code != http.StatusNoContent {
				rt.Fatalf("%s %s with %q reached the server: %+v", r.Method, path+query, auth, got)
			}
			return
		}
		want := seen{path + query, host, auth, body, ""}
		if len(got) != 1 || got[0] != want {
			rt.Fatalf("the server got %+v, want %+v", got, want)
		}
	})
}
