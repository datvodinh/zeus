package files

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// stagingWorker renders a frame into its staging folder, after it finds the project's assets read only.
const stagingWorker = `{"rules":[
 {"match":["start: render"],"steps":[
   {"tool":"Bash","input":{"command":"test -z \"$PROJECT_FILES\" && test -n \"$PROJECT_STAGING\" && test -n \"$PROJECT_ASSETS\" && ! mkdir -p \"$PROJECT_ASSETS/renders\" 2>/dev/null && mkdir -p \"$PROJECT_STAGING/renders\" && printf 'FRAMEDATA' > \"$PROJECT_STAGING/renders/frame.png\" && echo staged","description":"Render"}},
   {"text":"rendered"}]}
]}`

// workerKeys are the keys a worker keeps in its state folder.
type workerKeys struct {
	Endpoint  string `json:"endpoint"`
	Bucket    string `json:"bucket"`
	Prefix    string `json:"prefix"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
}

func keysOf(t *testing.T, m *stack.Machine) (workerKeys, *minio.Client) {
	t.Helper()
	var k workerKeys
	raw, err := os.ReadFile(filepath.Join(m.State, "bucket.json"))
	if err != nil || json.Unmarshal(raw, &k) != nil || k.AccessKey == "" {
		t.Fatalf("the worker's keys: %v %s", err, raw)
	}
	u, err := url.Parse(k.Endpoint)
	if err != nil {
		t.Fatal(err)
	}
	c, err := minio.New(u.Host, &minio.Options{Creds: credentials.NewStaticV4(k.AccessKey, k.SecretKey, ""), Secure: u.Scheme == "https", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	return k, c
}

// T3.1 (single-writer): a worker's own keys and read-only mount write only its staging folder. What a run leaves in
// $PROJECT_STAGING is proposed at turn end; accepted, the broker copies it into the project's folder, where it shows
// in Files with a reference file on the integration branch, and nothing stays staged.
func TestAssetsGoThroughStaging(t *testing.T) {
	bucket := kit.NewBucket(t)
	b := stack.StartBroker(t, stack.Options{Args: bucket.Args, Env: append(bucket.Env, "BROKER_PULL_POLL=1s")})
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Site"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(worktreeCoord)
	m := b.Pair(app, stack.MachineOpts{
		Name: "box", Role: "code", Scenario: stagingWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")},
		ExtraEnv: []string{"DAEMON_RCLONE="},
	})
	mnt := filepath.Join(m.State, "assets")
	t.Cleanup(func() { _ = exec.Command("umount", mnt).Run() })
	stack.Eventually(t, 3*time.Minute, "the worker mounts the bucket", func() bool {
		out, _ := exec.Command("mount").Output()
		return bytes.Contains(out, []byte(mnt))
	})

	th := kit.StartThread(t, app, pr.Id, "start: render")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	execs := kit.Calls(m.Calls(), "exec")
	if len(execs) == 0 {
		t.Fatal("the run ran no command")
	}
	for _, c := range execs {
		if ok, _ := c["ok"].(bool); !ok {
			t.Fatalf("the run found a writable mount or no staging folder: %v", c["command"])
		}
	}
	listed := func() []string {
		var out []string
		for _, e := range app.Do(&pb.Request_FilesList{FilesList: &pb.FilesList{Project: pr.Id, Recursive: true}}).GetFiles().GetFiles() {
			out = append(out, e.Path)
		}
		return out
	}
	stack.Eventually(t, 90*time.Second, "the accepted frame in Files", func() bool { return slices.Contains(listed(), "renders/frame.png") })
	stack.Eventually(t, 30*time.Second, "its reference file on the integration branch", func() bool {
		_, ok := b.GitHub.File("acme/web", integration, ".zeus/files/renders/frame.png.ref.yaml")
		return ok
	})
	var landed bool
	for k, v := range bucket.Objects() {
		switch {
		case strings.HasSuffix(k, "/assets/"+pr.Id+"/renders/frame.png"):
			landed = string(v) == "FRAMEDATA"
		case strings.Contains(k, "/staging/"):
			t.Fatalf("left in the bucket: %s", k)
		}
	}
	if !landed {
		t.Fatal("the frame is not in the project's bucket folder")
	}
	stack.Eventually(t, time.Minute, "the frame in the worker's mount", func() bool {
		got, err := os.ReadFile(filepath.Join(mnt, pr.Id, "renders", "frame.png"))
		return err == nil && string(got) == "FRAMEDATA"
	})

	keys, own := keysOf(t, m)
	ctx := context.Background()
	var id string
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "box" {
			id = mc.Id
		}
	}
	ws := strings.TrimSuffix(keys.Prefix, "assets/")
	put := func(key string) error {
		_, err := own.PutObject(ctx, keys.Bucket, key, bytes.NewReader([]byte("x")), 1, minio.PutObjectOptions{})
		return err
	}
	if err := put(keys.Prefix + pr.Id + "/forged.png"); err == nil {
		t.Fatal("the worker's keys wrote the project's assets")
	}
	if err := put(ws + "staging/m_other/" + pr.Id + "/" + th.Id + "/x.png"); err == nil {
		t.Fatal("the worker's keys wrote another computer's staging folder")
	}
	if err := put(ws + "staging/" + id + "/" + pr.Id + "/" + th.Id + "/x.png"); err != nil {
		t.Fatalf("the worker's keys cannot write its own staging folder: %v", err)
	}
	lists := func(prefix string) bool {
		for o := range own.ListObjects(ctx, keys.Bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
			if o.Err != nil {
				return false
			}
		}
		return true
	}
	for _, prefix := range []string{"", ws, ws + "staging/", ws + "promoting/"} {
		if lists(prefix) {
			t.Fatalf("the worker's keys list %q", prefix)
		}
	}
	if !lists(keys.Prefix) || !lists(ws+"staging/"+id+"/") {
		t.Fatal("the worker's keys cannot list the assets or its own staging folder")
	}
	o, err := own.GetObject(ctx, keys.Bucket, keys.Prefix+pr.Id+"/renders/frame.png", minio.GetObjectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(o)
	_ = o.Close()
	if err != nil || string(got) != "FRAMEDATA" {
		t.Fatalf("the worker's keys read the frame as %q: %v", got, err)
	}
}
