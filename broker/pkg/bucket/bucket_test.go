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
	s.Revoke(context.Background(), "m1")
	if _, ok := f.users["worker-m1"]; ok {
		t.Fatal("the removed worker's user is still there")
	}
}

func TestASharedKeyMakesNoUser(t *testing.T) {
	s := New(Config{Endpoint: "http://127.0.0.1:1", Bucket: "b", WorkerKey: Key{AccessKey: "shared", SecretKey: "s"}}, "w1", slog.Default())
	a, err := s.Access(context.Background(), "m1")
	if err != nil || a.AccessKey != "shared" || !a.Shared || a.Region != "us-east-1" {
		t.Fatalf("%+v, %v", a, err)
	}
	s.Revoke(context.Background(), "m1")
}

func TestNoBucketNoKeys(t *testing.T) {
	if _, err := New(Config{}, "w1", slog.Default()).Access(context.Background(), "m1"); err == nil || !strings.Contains(err.Error(), "-s3") {
		t.Fatalf("err %v", err)
	}
}

// A worker's policy reads the workspace's assets and writes only its own staging folder: the broker writes the
// assets.
func TestAWorkerReadsTheAssetsAndWritesOnlyItsStagingFolder(t *testing.T) {
	var doc struct {
		Statement []struct {
			Action    []string
			Resource  []string
			Condition map[string]map[string][]string
		}
	}
	if err := json.Unmarshal([]byte(Policy("b", "w1", "m1")), &doc); err != nil {
		t.Fatal(err)
	}
	writes := map[string]bool{}
	for _, st := range doc.Statement {
		for _, a := range st.Action {
			if a == "s3:PutObject" || a == "s3:DeleteObject" {
				for _, r := range st.Resource {
					writes[r] = true
				}
			}
		}
	}
	if len(writes) != 1 || !writes["arn:aws:s3:::b/w1/staging/m1/*"] {
		t.Fatalf("the worker writes %v", writes)
	}
	reads := doc.Statement[0]
	if len(reads.Action) != 1 || reads.Action[0] != "s3:GetObject" || reads.Resource[0] != "arn:aws:s3:::b/w1/assets/*" {
		t.Fatalf("the worker reads %+v", reads)
	}
	if got := doc.Statement[2].Condition["StringLike"]["s3:prefix"]; !slices.Equal(got, []string{"w1/assets/*", "w1/staging/m1/*"}) {
		t.Fatalf("the worker lists %v", got)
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
