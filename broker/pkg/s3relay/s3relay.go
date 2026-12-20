// Package s3relay passes workers' signed S3 requests for the broker's bucket on to its S3 server, as they came and
// Host included, so the server checks the worker's signature. Nothing else goes, so its IAM API stays private
// (docs/product/infrastructure/run-a-broker.md, S3).
package s3relay

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// sigV4 is the signing algorithm every S3 client of the bucket uses.
const sigV4 = "AWS4-HMAC-SHA256"

// reserved are the broker's own first path segments: a bucket named so would hide them.
var reserved = map[string]bool{"v1": true, ".well-known": true, "c": true, "e": true, "lib": true}

// Wrap is next with the S3 requests for bucket answered by the S3 server at endpoint.
func Wrap(next http.Handler, endpoint, bucket string) (http.Handler, error) {
	target, err := url.Parse(endpoint)
	if err != nil || target.Scheme == "" || target.Host == "" {
		return nil, fmt.Errorf("the S3 server's address %q is not a URL", endpoint)
	}
	if bucket == "" || reserved[bucket] || strings.ContainsAny(bucket, "/?#") {
		return nil, fmt.Errorf("the bucket %q cannot be served from the broker's address", bucket)
	}
	proxy := &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) {
		pr.Out.URL.Scheme, pr.Out.URL.Host = target.Scheme, target.Host
		// The worker signed the Host it asked for; the server checks that one.
		pr.Out.Host = pr.In.Host
	}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ForBucket(r, bucket) {
			proxy.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}

// ForBucket says r is an S3 request for bucket: path-style, and signed with SigV4 in its header or its query.
func ForBucket(r *http.Request, bucket string) bool {
	p := r.URL.Path
	if p != "/"+bucket && !strings.HasPrefix(p, "/"+bucket+"/") {
		return false
	}
	return strings.HasPrefix(r.Header.Get("Authorization"), sigV4+" ") || r.URL.Query().Get("X-Amz-Algorithm") == sigV4
}

// SameOrigin says public, the S3 address workers are given, is the broker's own public URL: then the broker
// relays their requests.
func SameOrigin(public, broker string) bool {
	a, errA := url.Parse(strings.TrimRight(public, "/"))
	b, errB := url.Parse(strings.TrimRight(broker, "/"))
	return errA == nil && errB == nil && a.Host != "" && a.Path == "" &&
		strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}
