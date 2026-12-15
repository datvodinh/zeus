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
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// worktreeWorker draws a picture into the project's bucket folder through the mount, writes a note under
// .zeus/files/ in its worktree and opens a pull request with it. It fails when it was given a synced folder.
const worktreeWorker = `{"rules":[
 {"match":["start: draw"],"steps":[
   {"tool":"Bash","input":{"command":"test -z \"$PROJECT_FILES\" && test -n \"$PROJECT_ASSETS\" && mkdir -p \"$PROJECT_ASSETS/draw\" && printf 'PNGDATA' > \"$PROJECT_ASSETS/draw/sketch.png\" && git fetch -q origin zeus/integration && git checkout -q -B draw origin/zeus/integration && mkdir -p .zeus/files/notes && printf '# Sketch notes\n' > .zeus/files/notes/sketch.md && git add .zeus/files && git -c user.name=w -c user.email=w@example.com commit -qm 'Sketch notes' && git push -q origin HEAD:draw && echo pushed","description":"Draw"}},
   {"mcp":"open_pull_request","args":{"title":"Sketch notes","head":"draw"}},{"text":"drawn"}]}
]}`

// A run in a worktree on a worker that mounts the bucket has no synced folder: its picture goes to the project's
// bucket folder through the mount and shows in Files, and its note is in its pull request under .zeus/files/.
func TestFilesAreInTheWorktree(t *testing.T) {
	bucket := kit.NewBucket(t)
	// One key for every worker, as with a server that makes no users: SeaweedFS takes up to minutes to honour a
	// key it just made (TestWorkersGetKeysOfTheirOwn covers those).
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
	if body, ok := b.GitHub.File("acme/web", "draw", ".zeus/files/notes/sketch.md"); !ok || body != "# Sketch notes\n" {
		t.Fatalf("the note on the pull request's branch: %q %v", body, ok)
	}
	if _, err := os.Stat(filepath.Join(m.State, "work", "projects", pr.Id)); err == nil {
		t.Fatal("the run was given a synced folder")
	}
}
