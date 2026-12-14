package kit

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"example.com/app/e2e/stack"
)

// The OpenBao and SeaweedFS of e2e/compose.yaml, on the loopback ports it publishes, with its
// placeholder secrets.
const (
	s3Endpoint = "http://127.0.0.1:8333"
	s3Access   = "app-dev"
	s3Secret   = "app-dev-secret"
)

// devStack starts services of the dev stack and waits until they are healthy; then runs each of once (a service
// that sets another up and exits).
func devStack(t testing.TB, services, once []string) {
	t.Helper()
	file := filepath.Join(stack.Root, "e2e", "compose.yaml")
	up := append([]string{"compose", "-f", file, "up", "-d", "--wait"}, services...)
	if out, err := exec.Command("docker", up...).CombinedOutput(); err != nil {
		t.Fatalf("start %v: %v\n%s", services, err, out)
	}
	for _, s := range once {
		if out, err := exec.Command("docker", "compose", "-f", file, "up", s).CombinedOutput(); err != nil {
			t.Fatalf("run %s: %v\n%s", s, err, out)
		}
	}
}

// OpenBao returns the broker flags for the dev stack's OpenBao, which every broker the stack starts already has.
func OpenBao(t testing.TB) []string {
	t.Helper()
	stack.Bin(t, "broker")
	return stack.OpenBaoArgs()
}

// BaoSecret reads one secret from the dev stack's OpenBao.
func BaoSecret(t *testing.T, path string) map[string]string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, stack.BaoAddr+"/v1/secret/data/"+path, http.NoBody)
	token, err := os.ReadFile(stack.BaoTokenFile)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Vault-Token", strings.TrimSpace(string(token)))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var body struct {
		Data struct {
			Data map[string]string `json:"data"`
		} `json:"data"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&body) != nil {
		t.Fatalf("OpenBao answered %s for %s", res.Status, path)
	}
	return body.Data.Data
}

// Bucket is a bucket of the dev stack's SeaweedFS, made for one test.
type Bucket struct {
	t    testing.TB
	c    *minio.Client
	Name string
	// Args are the broker flags that keep blobs in the bucket; Env has the keys, which are never flags.
	Args []string
	Env  []string
}

// NewBucket starts the dev stack's SeaweedFS and names a bucket for this test alone. The broker makes it; the
// test's end empties and removes it.
func NewBucket(t testing.TB) *Bucket {
	t.Helper()
	devStack(t, []string{"seaweedfs"}, nil)
	c, err := minio.New("127.0.0.1:8333", &minio.Options{Creds: credentials.NewStaticV4(s3Access, s3Secret, ""), Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	r := make([]byte, 6)
	_, _ = rand.Read(r)
	b := &Bucket{
		t: t, c: c, Name: "e2e-" + hex.EncodeToString(r),
		Env: []string{"BROKER_S3_ACCESS_KEY=" + s3Access, "BROKER_S3_SECRET_KEY=" + s3Secret},
	}
	b.Args = []string{"-s3", s3Endpoint, "-s3-bucket", b.Name}
	t.Cleanup(func() {
		ctx := context.Background()
		for o := range c.ListObjects(ctx, b.Name, minio.ListObjectsOptions{Recursive: true}) {
			_ = c.RemoveObject(ctx, b.Name, o.Key, minio.RemoveObjectOptions{})
		}
		_ = c.RemoveBucket(ctx, b.Name)
	})
	return b
}

// Objects are the bucket's objects: key to bytes, as the server keeps them.
func (b *Bucket) Objects() map[string][]byte {
	b.t.Helper()
	ctx := context.Background()
	out := map[string][]byte{}
	for o := range b.c.ListObjects(ctx, b.Name, minio.ListObjectsOptions{Recursive: true}) {
		if o.Err != nil {
			b.t.Fatalf("list bucket %s: %v", b.Name, o.Err)
		}
		obj, err := b.c.GetObject(ctx, b.Name, o.Key, minio.GetObjectOptions{})
		if err != nil {
			b.t.Fatalf("get %s: %v", o.Key, err)
		}
		body, err := io.ReadAll(obj)
		_ = obj.Close()
		if err != nil {
			b.t.Fatalf("read %s: %v", o.Key, err)
		}
		out[o.Key] = body
	}
	return out
}
