package files

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
)

// A broker that kept its blobs in its data folder is given an S3 bucket: the blobs it had move there, new ones
// go straight there, every one under its workspace's prefix and sealed (the bucket never sees a file's bytes),
// and the files read back as they were.
func TestBlobsInABucket(t *testing.T) {
	bucket := kit.NewBucket(t)
	// The broker holds the project itself, so its files are the broker's blobs.
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}, Env: bucket.Env})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")

	upload := func(name, body string) string {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost, b.URL+"/v1/files/"+pr.Id+"/upload?name="+url.QueryEscape(name), strings.NewReader(body))
		req.Header.Set("Origin", b.URL)
		res, err := br.HTTP.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("upload %s: %d %v", name, res.StatusCode, out)
		}
		return out["path"].(string)
	}
	read := func(path string) string {
		t.Helper()
		st, body := br.Get("/v1/files/" + pr.Id + "/raw?path=" + url.QueryEscape(path))
		if st != http.StatusOK {
			t.Fatalf("read %s: %d %s", path, st, body)
		}
		return string(body)
	}
	onDisk := func() int {
		t.Helper()
		entries, err := os.ReadDir(filepath.Join(b.DataDir, "blobs", "objects"))
		if err != nil {
			t.Fatal(err)
		}
		return len(entries)
	}

	const before = "the launch plan, written while blobs were on disk"
	planA := upload("plan-a.txt", before)
	had := onDisk()
	if had == 0 || read(planA) != before {
		t.Fatalf("on disk first: %d blobs", had)
	}

	b.RestartWith(bucket.Args...)
	if n := onDisk(); n != 0 {
		t.Fatalf("%d blobs stayed on disk", n)
	}
	if got := len(bucket.Objects()); got != had {
		t.Fatalf("the bucket has %d blobs, the disk had %d", got, had)
	}
	if read(planA) != before {
		t.Fatal("a file that moved to the bucket reads differently")
	}

	const after = "the pricing page, uploaded with the bucket in place"
	planB := upload("plan-b.txt", after)
	if onDisk() != 0 || read(planB) != after {
		t.Fatal("a new blob did not go to the bucket alone")
	}
	workspace := b.Strings(`SELECT id FROM workspaces`)[0]
	objs := bucket.Objects()
	if len(objs) <= had {
		t.Fatalf("the upload added nothing to the bucket: %d blobs", len(objs))
	}
	for key, sealed := range objs {
		if !strings.HasPrefix(key, workspace+"/") {
			t.Fatalf("blob %s is outside its workspace's prefix %s/", key, workspace)
		}
		if bytes.Contains(sealed, []byte(before)) || bytes.Contains(sealed, []byte(after)) {
			t.Fatalf("blob %s is in the bucket unsealed", key)
		}
	}

	// A restart finds them again.
	b.Restart()
	if read(planA) != before || read(planB) != after {
		t.Fatal("files read differently after a restart")
	}
}
