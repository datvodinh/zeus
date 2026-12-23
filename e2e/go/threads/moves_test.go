package threads

import (
	"fmt"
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

const workerMoves = `{"rules":[
 {"match":["could not be restored"],"steps":[{"tool":"Bash","input":{"command":"ls; git log --format=%s -1","description":"Look around"}},{"text":"Starting over from the base."}]},
 {"match":["You are continuing on another computer"],"steps":[
   {"tool":"Bash","input":{"command":"cat feature.txt; git log --format=%s -1; git status --porcelain | sort | tr '\\n' ';'; ls -a | tr '\\n' ' '","description":"Look at the work"}},
   {"text":"Picked up on the new computer."}]},
 {"match":["continue the tests"],"steps":[{"text":"Testing now."},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["ping"],"steps":[{"text":"pong"}]},
 {"match":["start: build"],"steps":[
   {"mcp":"post_progress","args":{"checklist":[{"text":"Write the feature","state":"done"},{"text":"Test it","state":"now"},{"text":"Ship it","state":"todo"}]}},
   {"tool":"Bash","input":{"command":"echo 'line two' >> README.md && git add README.md && git -c user.name=agent -c user.email=agent@example.com commit -q -m 'Readme line' && echo 'new feature' > feature.txt && echo 'local edit' >> README.md && printf 'TOKEN=abc\\n' > .env && echo 'key sk-ant-api03-abcdefghijklmnop' > notes.txt && mkdir -p build && echo bin > build/out.bin && echo written","description":"Write the feature"}},
   {"text":"Feature written; tests next."}]},
 {"match":["start: big"],"steps":[
   {"tool":"Bash","input":{"command":"head -c 300000 /dev/urandom > big.bin && echo made","description":"Make a big file"}},
   {"text":"Made a big file."}]}
]}`

// blobFiles are the sealed objects in the broker's blob store.
// blobFiles are the blobs the project's computer keeps.
func blobFiles(t *testing.T, host *stack.Coordinator) []string {
	t.Helper()
	dir := filepath.Join(host.State, "project", "blobs", "objects")
	ents, _ := os.ReadDir(dir)
	var out []string
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), ".") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

func lastToolOutput(app *stack.App, thread string) string {
	if tc := kit.ToolBy(app, thread, "Bash"); tc != nil {
		return tc.Output
	}
	return ""
}

// A thread moves at a checkpoint: each turn end saves the work (the branch's commits plus uncommitted and untracked
// files, never ignored files or secrets) sealed with the project's key; when its computer dies mid-turn, the new
// computer gets the work back exactly as it was, with the checklist and summary. A thread keeps 3 checkpoints, and
// they go some time after it is resolved.
func TestMoveCarriesTheWork(t *testing.T) {
	_, co := kit.Origin(t, "a", "b")
	// How long checkpoints are kept is the broker's flag, which the project's computer takes from its mirror.
	b := stack.StartBroker(t, stack.Options{MoveAfter: 2 * time.Second, Env: []string{"BROKER_CHECKPOINT_KEEP=3s"}})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	host := b.StartCoordinator(kit.CoordRepo)
	alpha := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerMoves, Repos: map[string]string{"acme/web": co["a"]}})

	th := kit.StartThread(t, app, pr.Id, "start: build")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	if !strings.Contains(lastToolOutput(app, th.Id), "written") {
		t.Fatalf("worker did not write: %q", lastToolOutput(app, th.Id))
	}
	stack.Eventually(t, 20*time.Second, "first checkpoint", func() bool { return len(blobFiles(t, host)) == 1 })
	raw, _ := os.ReadFile(blobFiles(t, host)[0])
	if !strings.HasPrefix(string(raw), "BLB1") || strings.Contains(string(raw), "new feature") || strings.Contains(string(raw), "Readme line") {
		t.Fatal("the checkpoint is not sealed")
	}

	// alpha dies mid-turn; beta, with its own checkout, carries on.
	beta := b.Pair(app, stack.MachineOpts{Name: "beta", Role: "code", Scenario: workerMoves, Repos: map[string]string{"acme/web": co["b"]}})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "continue the tests"}})
	app.Wait("thread:"+th.Id, 30*time.Second, "second turn", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Testing now."
	})
	alpha.Proc.Kill()
	mv := app.Wait("thread:"+th.Id, 30*time.Second, "run moved", func(ev *pb.StreamEvent) bool { return ev.GetRunMoved() != nil }).GetRunMoved()
	if mv.From.MachineName != "alpha" || mv.To.MachineName != "beta" {
		t.Fatalf("moved %v", mv)
	}
	stack.Eventually(t, 60*time.Second, "picked up on beta", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Picked up on the new computer."
	})
	turns := kit.Calls(beta.Calls(), "turn")
	p := turns[0]["prompt"].(string)
	for _, want := range []string{"You are continuing on another computer.", "Where the last one stopped: Testing now.", "- [done] Write the feature", "- [now] Test it", "- [todo] Ship it"} {
		if !strings.Contains(p, want) {
			t.Fatalf("resume prompt lacks %q:\n%s", want, p)
		}
	}
	// The commit, the uncommitted edit and the untracked file came back; the ignored build output and the secrets
	// (.env by its name, notes.txt by its content) stayed on alpha.
	out := lastToolOutput(app, th.Id)
	for _, want := range []string{"new feature", "Readme line", " M README.md;", "?? feature.txt;"} {
		if !strings.Contains(out, want) {
			t.Fatalf("work on beta lacks %q:\n%s", want, out)
		}
	}
	for _, not := range []string{".env", "notes.txt", "build"} {
		if strings.Contains(out, not) {
			t.Fatalf("%s reached beta:\n%s", not, out)
		}
	}
	dir := filepath.Join(beta.State, "work", th.Id)
	if br := strings.TrimSpace(kit.GitOut(t, dir, "rev-parse", "--abbrev-ref", "HEAD")); br != "thread/"+th.Id {
		t.Fatalf("beta's branch %q", br)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "README.md")); string(b) != "web\nline two\nlocal edit\n" {
		t.Fatalf("README on beta %q", b)
	}

	// Three checkpoints are kept, however many turns end.
	kit.WaitIdle(t, app, pr.Id, th.Id)
	for range 3 {
		n := len(kit.Calls(beta.Calls(), "turn"))
		app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "ping"}})
		stack.Eventually(t, 30*time.Second, "pong", func() bool { return len(kit.Calls(beta.Calls(), "turn")) > n })
		kit.WaitIdle(t, app, pr.Id, th.Id)
	}
	time.Sleep(2 * time.Second)
	if n := len(blobFiles(t, host)); n != 3 {
		t.Fatalf("%d checkpoints kept", n)
	}
	// Resolved, its checkpoints go once the keep time has passed.
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resolve"}})
	stack.Eventually(t, 30*time.Second, "checkpoints deleted after resolve", func() bool { return len(blobFiles(t, host)) == 0 })
}

// Work over the size a move carries is pushed as the thread's own work branch, with a quiet line and no card; a move
// fetches it from origin. When a restore fails, the run starts from origin's base branch with the checklist and summary and says so.
func TestMoveTooBigPushesAndFailedRestoreStartsFresh(t *testing.T) {
	bare, co := kit.Origin(t, "a", "b", "c")
	// The size a move carries is the broker's flag, which the project's computer takes from its mirror.
	b := stack.StartBroker(t, stack.Options{MoveAfter: 2 * time.Second, Env: []string{"BROKER_CHECKPOINT_MAX_BYTES=65536"}})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	host := b.StartCoordinator(kit.CoordRepo)
	alpha := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerMoves, Repos: map[string]string{"acme/web": co["a"]}})

	th := kit.StartThread(t, app, pr.Id, "start: big")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	app.Wait("thread:"+th.Id, 30*time.Second, "work branch line", func(ev *pb.StreamEvent) bool {
		q := ev.GetQuietLine()
		return q != nil && strings.Contains(q.Text, "64 KB") && strings.Contains(q.Text, "thread/"+th.Id)
	})
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == th.Id {
			t.Fatalf("asked: %+v", a.Approval)
		}
	}
	stack.Eventually(t, 30*time.Second, "work branch on origin", func() bool {
		return gitOutOK(bare, "rev-parse", "--verify", "-q", "refs/heads/thread/"+th.Id)
	})
	stack.Eventually(t, 20*time.Second, "pointer checkpoint", func() bool { return len(blobFiles(t, host)) == 1 })

	beta := b.Pair(app, stack.MachineOpts{Name: "beta", Role: "code", Scenario: workerMoves, Repos: map[string]string{"acme/web": co["b"]}})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "continue the tests"}})
	app.Wait("thread:"+th.Id, 30*time.Second, "second turn", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Testing now."
	})
	alpha.Proc.Kill()
	stack.Eventually(t, 60*time.Second, "picked up on beta", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Picked up on the new computer."
	})
	if st, err := os.Stat(filepath.Join(beta.State, "work", th.Id, "big.bin")); err != nil || st.Size() != 300000 {
		t.Fatalf("big.bin on beta: %v %v", st, err)
	}

	// The saved work is lost (the blob is gone) and beta dies between turns: gamma starts from origin's main.
	kit.WaitIdle(t, app, pr.Id, th.Id)
	stack.Eventually(t, 20*time.Second, "beta's checkpoint", func() bool { return len(blobFiles(t, host)) >= 1 })
	time.Sleep(time.Second)
	for _, f := range blobFiles(t, host) {
		_ = os.Remove(f)
	}
	gamma := b.Pair(app, stack.MachineOpts{Name: "gamma", Role: "code", Scenario: workerMoves, Repos: map[string]string{"acme/web": co["c"]}})
	beta.Proc.Kill()
	stack.Eventually(t, 30*time.Second, "beta's run closed", func() bool {
		for _, r := range kit.RunsOf(t, app, th.Id) {
			if r.MachineName == "beta" && r.State != "finished" && r.State != "failed" {
				return false
			}
		}
		return true
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "ping"}})
	stack.Eventually(t, 60*time.Second, "started over on gamma", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Starting over from the base."
	})
	p := kit.Calls(gamma.Calls(), "turn")[0]["prompt"].(string)
	if !strings.Contains(p, "could not be restored") || !strings.Contains(p, "Earlier in this thread: Picked up on the new computer.") {
		t.Fatalf("gamma prompt %q", p)
	}
	var noted bool
	for _, ev := range app.Events("thread:" + th.Id) {
		if q := ev.GetQuietLine(); q != nil && strings.Contains(q.Text, "could not be restored") {
			noted = true
		}
	}
	if !noted {
		t.Fatal("no note in the thread about the failed restore")
	}
	dir := filepath.Join(gamma.State, "work", th.Id)
	if out := lastToolOutput(app, th.Id); strings.Contains(out, "big.bin") || !strings.Contains(out, "First") {
		t.Fatalf("gamma's folder %q", out)
	}
	if br := strings.TrimSpace(kit.GitOut(t, dir, "rev-parse", "--abbrev-ref", "HEAD")); br != "thread/"+th.Id {
		t.Fatalf("gamma's branch %q", br)
	}
}

const folderWorker = `{"rules":[
 {"match":["You are continuing on another computer"],"steps":[
   {"tool":"Bash","input":{"command":"ls *.txt | wc -l; git status --porcelain; cat feature.md","description":"Look at the work"}},
   {"text":"Picked up on the new computer."}]},
 {"match":["wait here"],"steps":[{"text":"Waiting."},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["start: build"],"steps":[
   {"tool":"Bash","input":{"command":"ls *.txt | wc -l; git status --porcelain; echo 'new feature' > feature.md","description":"Write the feature"}},
   {"text":"Feature written."}]}
]}`

// A computer that loses its power while git makes a thread's folder leaves some of the files, and git's locks. The thread
// goes on in a whole folder once the computer is back: a new one, and one that gets the work of another computer.
func TestAFolderThatWasNotFinishedIsMadeAgain(t *testing.T) {
	bare, co := kit.Origin(t, "more", "a", "b")
	for i := range 40 {
		if err := os.WriteFile(filepath.Join(co["more"], fmt.Sprintf("f%02d.txt", i)), []byte("a line\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(co["more"], ".gitattributes"), []byte("*.txt filter=slow\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	kit.GitRun(t, co["more"], "add", ".")
	kit.GitRun(t, co["more"], "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "Forty files")
	kit.GitRun(t, co["more"], "push", "-q", bare, "main")
	// Each checkout writes f20.txt only when the file stop beside it is gone, so a folder stays half made for as long.
	for _, c := range []string{"a", "b"} {
		kit.GitRun(t, co[c], "pull", "-q")
		kit.GitRun(t, co[c], "config", "filter.slow.clean", "cat")
		kit.GitRun(t, co[c], "config", "filter.slow.smudge", "case %f in *f20.txt) while [ -e '"+co[c]+".stop' ]; do sleep 0.05; done;; esac; cat")
		if err := os.WriteFile(co[c]+".stop", nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	b := stack.StartBroker(t, stack.Options{MoveAfter: 2 * time.Second})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(kit.CoordRepo)
	alpha := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: folderWorker, Repos: map[string]string{"acme/web": co["a"]}})
	th := kit.StartThread(t, app, pr.Id, "start: build")
	cutPower := func(m *stack.Machine, checkout string) {
		t.Helper()
		dir := filepath.Join(m.State, "work", th.Id)
		stack.Eventually(t, 60*time.Second, "half a folder on "+m.Name, func() bool { _, err := os.Stat(filepath.Join(dir, "f19.txt")); return err == nil })
		m.Proc.PowerCut()
		if _, err := os.Stat(filepath.Join(dir, "f21.txt")); err == nil {
			t.Fatal("the folder was whole already")
		}
		_ = os.Remove(checkout + ".stop")
		m.Run()
	}

	cutPower(alpha, co["a"])
	stack.Eventually(t, 90*time.Second, "the feature", func() bool { return strings.HasPrefix(lastToolOutput(app, th.Id), "4") })
	if out := lastToolOutput(app, th.Id); strings.TrimSpace(out) != "40" {
		t.Fatalf("alpha's folder: %q, want 40 files and no change", out)
	}
	kit.WaitIdle(t, app, pr.Id, th.Id)

	beta := b.Pair(app, stack.MachineOpts{Name: "beta", Role: "code", Scenario: folderWorker, Repos: map[string]string{"acme/web": co["b"]}})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "wait here"}})
	stack.Eventually(t, 30*time.Second, "the next turn", func() bool { return slices.Contains(app.Text("thread:"+th.Id), "Waiting.") })
	alpha.Proc.PowerCut()
	cutPower(beta, co["b"])
	stack.Eventually(t, 90*time.Second, "picked up on beta", func() bool { return slices.Contains(app.Text("thread:"+th.Id), "Picked up on the new computer.") })
	if out := lastToolOutput(app, th.Id); strings.Join(strings.Fields(out), " ") != "40 ?? feature.md new feature" {
		t.Fatalf("beta's folder: %q, want 40 files and the feature", out)
	}
}

func gitOutOK(dir string, args ...string) bool {
	cmd := exec.Command("git", append([]string{"--git-dir", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	return cmd.Run() == nil
}
