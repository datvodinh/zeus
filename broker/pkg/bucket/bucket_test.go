package bucket

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
)

// fakeIAM answers the IAM actions the service uses and records them.
type fakeIAM struct {
	mu       sync.Mutex
	actions  []string
	users    map[string][]string
	policies map[string]string
	n        int
	// answers is how many calls it still answers, when away.
	away    bool
	answers int
}

func (f *fakeIAM) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	q, _ := url.ParseQuery(string(b))
	if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=admin/") || !strings.Contains(r.Header.Get("Authorization"), "/us-east-1/iam/aws4_request") {
		http.Error(w, "<ErrorResponse><Error><Code>SignatureDoesNotMatch</Code></Error></ErrorResponse>", http.StatusForbidden)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.answers--; f.away && f.answers < 0 {
		http.Error(w, "", http.StatusServiceUnavailable)
		return
	}
	a, u := q.Get("Action"), q.Get("UserName")
	f.actions = append(f.actions, a)
	gone := func() {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, "<ErrorResponse><Error><Code>NoSuchEntity</Code><Message>no user</Message></Error></ErrorResponse>")
	}
	switch a {
	case "CreateUser":
		f.users[u] = nil
	case "PutUserPolicy":
		var doc map[string]any
		if json.Unmarshal([]byte(q.Get("PolicyDocument")), &doc) != nil {
			http.Error(w, "<ErrorResponse><Error><Code>MalformedPolicyDocument</Code></Error></ErrorResponse>", http.StatusBadRequest)
			return
		}
		if _, ok := f.users[u]; !ok {
			gone()
			return
		}
		if f.policies == nil {
			f.policies = map[string]string{}
		}
		f.policies[u] = q.Get("PolicyDocument")
	case "CreateAccessKey":
		f.n++
		id := "AK" + strings.Repeat("x", f.n)
		f.users[u] = append(f.users[u], id)
		_, _ = io.WriteString(w, "<CreateAccessKeyResponse><CreateAccessKeyResult><AccessKey><AccessKeyId>"+id+"</AccessKeyId><SecretAccessKey>s"+id+"</SecretAccessKey></AccessKey></CreateAccessKeyResult></CreateAccessKeyResponse>")
	case "ListAccessKeys":
		keys, ok := f.users[u]
		if !ok {
			gone()
			return
		}
		var out strings.Builder
		out.WriteString("<ListAccessKeysResponse><ListAccessKeysResult><AccessKeyMetadata>")
		for _, k := range keys {
			out.WriteString("<member><AccessKeyId>" + k + "</AccessKeyId></member>")
		}
		out.WriteString("</AccessKeyMetadata></ListAccessKeysResult></ListAccessKeysResponse>")
		_, _ = io.WriteString(w, out.String())
	case "DeleteAccessKey":
		f.users[u] = slices.DeleteFunc(f.users[u], func(k string) bool { return k == q.Get("AccessKeyId") })
	case "DeleteUserPolicy":
	case "DeleteUser":
		delete(f.users, u)
	}
}

func TestAWorkerGetsItsOwnKeyAndAskingAgainEndsTheOldOne(t *testing.T) {
	f := &fakeIAM{users: map[string][]string{}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	s := New(Config{Endpoint: srv.URL, Public: "https://s3.example.com", Bucket: "b", AccessKey: "admin", SecretKey: "secret"}, "w1", slog.Default())
	a, err := s.Access(context.Background(), "m1")
	if err != nil {
		t.Fatal(err)
	}
	if a.Endpoint != "https://s3.example.com" || a.Prefix != "w1/assets/" || a.Bucket != "b" || a.AccessKey == "" || a.Shared {
		t.Fatalf("access %+v", a)
	}
	b, err := s.Access(context.Background(), "m1")
	if err != nil || b.AccessKey == a.AccessKey {
		t.Fatalf("second ask %+v, %v", b, err)
	}
	if keys := f.users["worker-m1"]; len(keys) != 1 || keys[0] != b.AccessKey {
		t.Fatalf("the worker's keys %v, want only the new one", keys)
	}
	s.Drop(context.Background(), []string{"m1"})
	if _, ok := f.users["worker-m1"]; ok {
		t.Fatal("the removed worker's user is still there")
	}
}

// Refreshing puts this version's policy on each worker's user that is there, so a key made before stops writing
// the assets, and skips a worker with no user.
func TestRefreshScopesTheKeysMadeBefore(t *testing.T) {
	f := &fakeIAM{users: map[string][]string{"worker-m1": {"AKold"}}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	s := New(Config{Endpoint: srv.URL, Bucket: "b", AccessKey: "admin", SecretKey: "secret"}, "w1", slog.Default())
	s.Refresh(context.Background(), []string{"m1", "m2"})
	if f.policies["worker-m1"] != Policy("b", "w1", "m1") {
		t.Fatalf("m1's policy %q", f.policies["worker-m1"])
	}
	if _, ok := f.users["worker-m2"]; ok {
		t.Fatal("refreshing made a user")
	}
	if keys := f.users["worker-m1"]; len(keys) != 1 || keys[0] != "AKold" {
		t.Fatalf("refreshing changed m1's keys: %v", keys)
	}
}
