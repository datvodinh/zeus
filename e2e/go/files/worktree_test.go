package files

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const worktreeCoord = `{"rules":[
 {"match":["thread.idle"],"steps":[
   {"mcp":"files_review","args":{"ids":"{{env.file_proposals}}","action":"accept"}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// worktreeWorker draws a picture into its staging folder, writes a note under .zeus/files/ in its worktree and
// proposes it. It fails when it was given a synced folder.
const worktreeWorker = `{"rules":[
 {"match":["start: draw"],"steps":[
   {"tool":"Bash","input":{"command":"test -z \"$PROJECT_FILES\" && test -n \"$PROJECT_ASSETS\" && mkdir -p \"$PROJECT_STAGING/draw\" && printf 'PNGDATA' > \"$PROJECT_STAGING/draw/sketch.png\" && git fetch -q origin zeus/integration && git checkout -q -B draw origin/zeus/integration && mkdir -p .zeus/files/notes && printf '# Sketch notes\n' > .zeus/files/notes/sketch.md && echo written","description":"Draw"}},
   {"mcp":"file_propose","args":{"path":"notes/sketch.md"}},{"text":"drawn"}]}
]}`

// A run in a worktree on a worker that mounts the bucket has no synced folder: the picture it leaves in its staging
// folder and the note it proposes from its worktree are proposals, and once the coordinator accepts them the picture
// is in the project's bucket folder and in Files and the note on the integration branch (single-writer).
func TestFilesAreInTheWorktree(t *testing.T) {
	bucket := kit.NewBucket(t)
	// One key for every worker, as with a server that makes no users (TestAssetsGoThroughStaging covers keys of
	// their own).
	env := append(append(bucket.Env, "BROKER_PULL_POLL=1s"), bucket.SharedKey()...)
	b := stack.StartBroker(t, stack.Options{Args: bucket.Args, Env: env})
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Site"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(worktreeCoord)
	m := b.Pair(app, stack.MachineOpts{
		Name: "box", Role: "code", Scenario: worktreeWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")},
		ExtraEnv: []string{"DAEMON_RCLONE="},
	})
	mnt := filepath.Join(m.State, "assets")
	t.Cleanup(func() { _ = exec.Command("umount", mnt).Run() })
	stack.Eventually(t, 3*time.Minute, "the worker mounts the bucket", func() bool {
		out, _ := exec.Command("mount").Output()
		return bytes.Contains(out, []byte(mnt))
	})

	th := kit.StartThread(t, app, pr.Id, "start: draw")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	listed := func() []string {
		var out []string
		for _, e := range app.Do(&pb.Request_FilesList{FilesList: &pb.FilesList{Project: pr.Id, Recursive: true}}).GetFiles().GetFiles() {
			out = append(out, e.Path)
		}
		return out
	}
	stack.Eventually(t, 90*time.Second, "the picture in Files", func() bool { return slices.Contains(listed(), "draw/sketch.png") })
	var found bool
	for k, v := range bucket.Objects() {
		if strings.HasSuffix(k, "/assets/"+pr.Id+"/draw/sketch.png") && string(v) == "PNGDATA" {
			found = true
		}
	}
	if !found {
		t.Fatal("the picture is not in the project's bucket folder")
	}
	stack.Eventually(t, 60*time.Second, "the accepted note on the integration branch", func() bool {
		body, _ := b.GitHub.File("acme/web", "zeus/integration", ".zeus/files/notes/sketch.md")
		return body == "# Sketch notes\n"
	})
	stack.Eventually(t, 30*time.Second, "the note in Files", func() bool { return slices.Contains(listed(), "notes/sketch.md") })
	if _, err := os.Stat(filepath.Join(m.State, "work", "projects", pr.Id)); err == nil {
		t.Fatal("the run was given a synced folder")
	}
}
