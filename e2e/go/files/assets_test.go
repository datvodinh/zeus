package files

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// picture is the start of a picture: a binary, which git does not keep.
var picture = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01")

type assetStack struct {
	b      *stack.Broker
	br     *stack.Browser
	app    *stack.App
	pr     *pb.Project
	bucket *kit.Bucket
}

// startAssets is a broker with a bucket and a project with a repository on a coordinator that does nothing.
func startAssets(t *testing.T) *assetStack {
	t.Helper()
	bucket := kit.NewBucket(t)
	b := stack.StartBroker(t, stack.Options{Args: bucket.Args, Env: append(bucket.Env, "BROKER_PULL_POLL=1s")})
	br, app := b.Owner()
	b.StartCoordinator(`{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}`)
	pr := kit.NewProject(t, app, "Assets")
	return &assetStack{b: b, br: br, app: app, pr: pr, bucket: bucket}
}

func (s *assetStack) upload(t *testing.T, name string, body []byte) string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, s.b.URL+"/v1/files/"+s.pr.Id+"/upload?name="+url.QueryEscape(name), bytes.NewReader(body))
	req.Header.Set("Origin", s.b.URL)
	res, err := s.br.HTTP.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("upload %s: %d %v", name, res.StatusCode, out)
	}
	p, _ := out["path"].(string)
	return p
}

func (s *assetStack) raw(t *testing.T, p string) []byte {
	t.Helper()
	res, err := s.br.HTTP.Get(s.b.URL + "/v1/files/" + s.pr.Id + "/raw?path=" + url.QueryEscape(p))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("raw %s: %d %s", p, res.StatusCode, b)
	}
	return b
}

func (s *assetStack) onBranch(p string) (string, bool) {
	return s.b.GitHub.File(s.pr.Repository, integration, ".zeus/files/"+p)
}

// object is the asset at p of the project in the bucket, by its key under the workspace's assets folder.
func (s *assetStack) object(p string) ([]byte, bool) {
	for k, v := range s.bucket.Objects() {
		if strings.HasSuffix(k, "/assets/"+s.pr.Id+"/"+p) {
			return v, true
		}
	}
	return nil, false
}

// folder is the project's folder in the bucket, found by the key of a picture uploaded to it.
func (s *assetStack) folder(t *testing.T) string {
	t.Helper()
	p := s.upload(t, "seed.png", picture)
	for k := range s.bucket.Objects() {
		if strings.HasSuffix(k, "/assets/"+s.pr.Id+"/"+p) {
			return strings.TrimSuffix(k, p)
		}
	}
	t.Fatal("the uploaded picture is not in the bucket")
	return ""
}

func (s *assetStack) listed() []string {
	var out []string
	for _, e := range s.app.Do(&pb.Request_FilesList{FilesList: &pb.FilesList{Project: s.pr.Id, Recursive: true}}).GetFiles().GetFiles() {
		out = append(out, e.Path)
	}
	return out
}

// A binary uploaded to a project with a repository is an object in its bucket folder, stored as it is, with a
// reference file in git; a document is in git and not in the bucket. Both read back through raw, and the folder
// lists the object.
func TestBigFilesGoToTheBucket(t *testing.T) {
	s := startAssets(t)
	pic := s.upload(t, "shots/home.png", picture)
	doc := s.upload(t, "brief.md", []byte("# Brief\n"))

	var ref string
	stack.Eventually(t, 30*time.Second, "the picture's reference file on the integration branch", func() bool {
		var ok bool
		ref, ok = s.onBranch(pic + ".ref.yaml")
		return ok
	})
	for _, want := range []string{"object: " + pic, "size: " + strconv.Itoa(len(picture)), "type: image/png", "sha256: "} {
		if !strings.Contains(ref, want) {
			t.Fatalf("the reference file has no %q:\n%s", want, ref)
		}
	}
	if got, ok := s.object(pic); !ok || !bytes.Equal(got, picture) {
		t.Fatalf("the picture in the bucket, as it is: %q %v", got, ok)
	}
	if _, ok := s.onBranch(pic); ok {
		t.Fatal("the picture itself reached git")
	}
	stack.Eventually(t, 30*time.Second, "the document in git", func() bool { _, ok := s.onBranch(doc); return ok })
	if _, ok := s.object(doc); ok {
		t.Fatal("the document reached the bucket")
	}
	if got := s.raw(t, pic); !bytes.Equal(got, picture) {
		t.Fatalf("raw picture: %q", got)
	}
	as := s.app.Do(&pb.Request_AssetList{AssetList: &pb.AssetList{Project: s.pr.Id}}).GetAssets().GetAssets()
	if len(as) != 1 || as[0].Path != pic || as[0].Size != int64(len(picture)) {
		t.Fatalf("the bucket folder lists the picture: %v", as)
	}
}

// What the bucket's owner puts in the project's bucket folder by hand, with keys of their own, shows in Files with a
// reference file in git, and what they remove leaves them. A worker's keys write no such thing (TestAssetsGoThroughStaging).
func TestProjectBucketFolder(t *testing.T) {
	s := startAssets(t)
	key := s.folder(t) + "renders/frame.png"
	s.bucket.Put(t, key, picture)
	stack.Eventually(t, 60*time.Second, "the written object in Files", func() bool { return slices.Contains(s.listed(), "renders/frame.png") })
	stack.Eventually(t, 30*time.Second, "its reference file on the integration branch", func() bool {
		_, ok := s.onBranch("renders/frame.png.ref.yaml")
		return ok
	})
	s.bucket.Remove(t, key)
	stack.Eventually(t, 60*time.Second, "the removed object gone from Files", func() bool { return !slices.Contains(s.listed(), "renders/frame.png") })
	stack.Eventually(t, 30*time.Second, "its reference file gone", func() bool {
		_, ok := s.onBranch("renders/frame.png.ref.yaml")
		return !ok
	})
}

// A project with a repository keeps its history in git: kept versions, Recently Deleted and conflict copies are
// refused, a change made on the branch is read once you keep it, and deleting a file removes it from the branch at once.
func TestFileRequestsReadTheRepository(t *testing.T) {
	s := startAssets(t)
	doc := s.upload(t, "plan.md", []byte("# Plan v1\n"))
	stack.Eventually(t, 30*time.Second, "the plan on the branch", func() bool { _, ok := s.onBranch(doc); return ok })
	s.b.GitHub.PutFile(s.pr.Repository, integration, ".zeus/files/"+doc, "# Plan v2\n", "Edit the plan by hand")
	card := kit.HeldChange(t, s.app, ".zeus/files/"+doc)
	if got := string(s.raw(t, doc)); got != "# Plan v1\n" {
		t.Fatalf("raw reads %q before anyone kept the change", got)
	}
	kit.Keep(t, s.app, card, true)
	stack.Eventually(t, 60*time.Second, "raw reads the kept version", func() bool { return string(s.raw(t, doc)) == "# Plan v2\n" })
	hits := s.app.Do(&pb.Request_FilesSearch{FilesSearch: &pb.FilesSearch{Project: s.pr.Id, Query: "Plan v2"}}).GetFileSearch().GetLines()
	if len(hits) == 0 {
		t.Fatal("search finds nothing in the repository's file")
	}
	for name, req := range map[string]any{
		"versions": &pb.Request_FileVersions{FileVersions: &pb.FileVersions{Project: s.pr.Id, Path: doc}},
		"restore":  &pb.Request_FileRestore{FileRestore: &pb.FileRestore{Project: s.pr.Id, Path: doc}},
	} {
		if _, err := s.app.Try(req); err == nil || !strings.Contains(err.Error(), "history in git") {
			t.Fatalf("%s: %v, want a refusal that names git", name, err)
		}
	}
	pic := s.upload(t, "logo.png", picture)
	stack.Eventually(t, 30*time.Second, "the logo's reference", func() bool { _, ok := s.onBranch(pic + ".ref.yaml"); return ok })
	s.app.Do(&pb.Request_FileDelete{FileDelete: &pb.FileDelete{Project: s.pr.Id, Path: pic}})
	s.app.Do(&pb.Request_FileDelete{FileDelete: &pb.FileDelete{Project: s.pr.Id, Path: doc}})
	stack.Eventually(t, 30*time.Second, "both gone from the branch", func() bool {
		_, a := s.onBranch(pic + ".ref.yaml")
		_, b := s.onBranch(doc)
		return !a && !b
	})
	if _, ok := s.object(pic); ok {
		t.Fatal("the deleted logo is still in the bucket")
	}
	if l := s.listed(); slices.ContainsFunc(l, func(p string) bool { return strings.HasPrefix(p, ".trash/") }) {
		t.Fatalf("Recently Deleted holds files of a project with a repository: %v", l)
	}
}
