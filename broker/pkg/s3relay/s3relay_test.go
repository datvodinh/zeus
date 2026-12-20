package s3relay

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOnlySignedRequestsForTheBucketAreS3Requests(t *testing.T) {
	t.Parallel()
	signed := "AWS4-HMAC-SHA256 Credential=k/20261220/us-east-1/s3/aws4_request, SignedHeaders=host, Signature=ab"
	cases := []struct {
		name, target, auth string
		want               bool
	}{
		{"a listing of the bucket", "/broker?list-type=2&prefix=w_1%2Fassets%2F", signed, true},
		{"an object", "/broker/w_1/assets/p_1/a.png", signed, true},
		{"a presigned object", "/broker/w_1/a.png?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Signature=ab", "", true},
		{"unsigned", "/broker/w_1/a.png", "", false},
		{"another signature", "/broker/w_1/a.png", "Bearer abc", false},
		{"another bucket", "/brokers/w_1/a.png", signed, false},
		{"the bucket list", "/", signed, false},
		{"the IAM API", "/?Action=CreateUser", signed, false},
		{"an app path", "/v1/health", signed, false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, c.target, nil)
		if c.auth != "" {
			r.Header.Set("Authorization", c.auth)
		}
		if got := ForBucket(r, "broker"); got != c.want {
			t.Errorf("%s: ForBucket = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestTheBrokerRelaysOnlyWhenWorkersAreGivenItsOwnAddress(t *testing.T) {
	t.Parallel()
	cases := []struct {
		public, broker string
		want           bool
	}{
		{"https://zeus.example.com", "https://zeus.example.com", true},
		{"https://Zeus.example.com/", "https://zeus.example.com", true},
		{"http://localhost:8080", "http://localhost:8080", true},
		{"", "https://zeus.example.com", false},
		{"http://seaweedfs:8333", "https://zeus.example.com", false},
		{"https://s3.example.com", "https://zeus.example.com", false},
		{"http://zeus.example.com", "https://zeus.example.com", false},
		{"https://zeus.example.com/s3", "https://zeus.example.com", false},
	}
	for _, c := range cases {
		if got := SameOrigin(c.public, c.broker); got != c.want {
			t.Errorf("SameOrigin(%q, %q) = %v, want %v", c.public, c.broker, got, c.want)
		}
	}
}

func TestABucketThatWouldHideTheBrokersPathsIsRefused(t *testing.T) {
	t.Parallel()
	next := http.NotFoundHandler()
	for _, bucket := range []string{"", "v1", ".well-known", "c", "e", "lib", "a/b"} {
		if _, err := Wrap(next, "http://seaweedfs:8333", bucket); err == nil {
			t.Errorf("the bucket %q was relayed", bucket)
		}
	}
	for _, endpoint := range []string{"", "seaweedfs:8333", "/s3"} {
		if _, err := Wrap(next, endpoint, "broker"); err == nil {
			t.Errorf("the S3 server %q was taken", endpoint)
		}
	}
}
