package forge

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func threadDiff(app *stack.App, thread string) *pb.ChangedFiles {
	return app.Do(&pb.Request_ThreadDiff{ThreadDiff: &pb.ThreadDiff{Thread: thread}}).GetChangedFiles()
}

// A thread's work is readable before it is a pull request: live from its machine while the agent still works, and as
// of the last saved turn once that machine is off. Files that hold secrets never leave the machine, and one the
// repository has is not shown as deleted for it.
func TestThreadChanges(t *testing.T) {
	gate := filepath.Join(t.TempDir(), "go")
	work := `printf 'one\ntwo\nthree\n' >> README.md && mkdir -p src && printf 'a\nb\n' > src/new.go && git rm -q gone.txt && git mv moved.txt src/kept.txt ` +
		`&& printf '\000\001\002' > logo.bin && printf 'TOKEN=abc\n' > .env && printf 'a "b"\n' > 'src/with space é.txt'`
	worker := fmt.Sprintf(`{"rules":[
 {"match":["start: fix"],"steps":[
   {"tool":"Bash","input":{"command":%q,"description":"Change files"}},
   {"tool":"Bash","input":{"command":"while [ ! -f %s ]; do sleep 0.1; done","description":"Keep working"}},
   {"text":"done"}]},
 {"match":["push it"],"steps":[
   {"tool":"Bash","input":{"command":"git add -A -- . ':!.env' && rm .env && git -c user.name=a -c user.email=a@example.com commit -q -m work && git push -q origin HEAD 2>&1 && git fetch -q origin 2>&1; echo $?","description":"Push"}},
   {"text":"pushed"}]}
]}`, work, gate)
	s := startPulls(t, worker)
	for name, body := range map[string]string{"gone.txt": "bye\n", "moved.txt": "stay\nthe\nsame\nhere\n", ".env.example": "TOKEN=\n"} {
		_ = os.WriteFile(filepath.Join(s.checkout, name), []byte(body), 0o600)
	}
	kit.GitRun(t, s.checkout, "add", ".")
	kit.GitRun(t, s.checkout, "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "more")
	// A thread in the project's repository starts from its integration branch.
	kit.GitRun(t, s.checkout, "push", "-q", filepath.Join(s.gh.Root, "acme", "web.git"), "HEAD:zeus/integration")

	th := kit.StartThread(t, s.app, s.pr.Id, "start: fix")
	// 1. Mid-turn, live.
	var d *pb.ChangedFiles
	stack.Eventually(t, 20*time.Second, "the running thread's changes", func() bool {
		d = threadDiff(s.app, th.Id)
		return d.Source == "live" && d.Total >= 6
	})
	byPath := map[string]*pb.ChangedFile{}
	for _, f := range d.Files {
		byPath[f.Path] = f
	}
	if d.Total != 6 || d.Additions != 6 || d.Deletions != 1 || d.Repo != "acme/web" || d.MachineName != "box" || !d.MachineOnline || d.Pushed || d.Branch != "thread/"+th.Id || d.Base == "" {
		t.Fatalf("changes %+v", d)
	}
	if f := byPath["README.md"]; f == nil || f.Status != "modified" || f.Additions != 3 || !strings.HasPrefix(f.Patch, "@@ ") || !strings.HasSuffix(f.Patch, "+three") {
		t.Fatalf("README %+v", f)
	}
	if f := byPath["src/new.go"]; f == nil || f.Status != "added" || f.Patch != "@@ -0,0 +1,2 @@\n+a\n+b" {
		t.Fatalf("new %+v", f)
	}
	if f := byPath["gone.txt"]; f == nil || f.Status != "removed" || f.Deletions != 1 || f.Patch != "@@ -1 +0,0 @@\n-bye" {
		t.Fatalf("gone %+v", f)
	}
	if f := byPath["src/kept.txt"]; f == nil || f.Status != "renamed" || f.OldPath != "moved.txt" || f.Patch != "" {
		t.Fatalf("moved %+v", f)
	}
	if f := byPath["logo.bin"]; f == nil || !f.Binary || f.Patch != "" {
		t.Fatalf("binary %+v", f)
	}
	if f := byPath["src/with space é.txt"]; f == nil || f.Additions != 1 {
		t.Fatalf("odd name %+v", f)
	}
	if byPath[".env"] != nil {
		t.Fatal("a file that holds secrets left the machine")
	}
	if f := byPath[".env.example"]; f != nil {
		t.Fatalf("a file nobody touched is in the changes: %+v", f)
	}

	// 2. The turn ends: the thread says how much it changes.
	_ = os.WriteFile(gate, nil, 0o600)
	kit.WaitFinished(t, s.app, th.Id, 1)
	var ch *pb.Changes
	stack.Eventually(t, 20*time.Second, "the thread's counts", func() bool {
		for _, ev := range s.app.Events("thread:" + th.Id) {
			if c := ev.GetThreadState().GetThread().GetChanges(); c != nil {
				ch = c
			}
		}
		return ch != nil
	})
	if ch.Files != 6 || ch.Additions != 6 || ch.Deletions != 1 || ch.AsOfMs == 0 {
		t.Fatalf("counts %+v", ch)
	}

	// 3. Pushed work says so.
	s.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "push it"}})
	kit.WaitFinished(t, s.app, th.Id, 2)
	if d = threadDiff(s.app, th.Id); d.Source != "live" || !d.Pushed || d.Total != 6 {
		t.Fatalf("pushed %+v", d)
	}

	// 4. The machine is off: the last saved turn, with when that was.
	s.box.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "the machine is off", func() bool { return !threadDiff(s.app, th.Id).MachineOnline })
	stack.Eventually(t, 20*time.Second, "the saved changes", func() bool {
		d = threadDiff(s.app, th.Id)
		return d.Source == "saved"
	})
	if d.Total != 6 || d.Additions != 6 || d.AsOfMs == 0 || d.MachineName != "box" || len(d.Files) != 6 || d.Files[0].Patch == "" {
		t.Fatalf("saved %+v", d)
	}

	// 5. Off and nothing saved.
	s.b.SQL(`DELETE FROM ` + s.b.StreamSchema("thread:"+th.Id) + `.checkpoints`)
	if d = threadDiff(s.app, th.Id); d.Source != "none" || len(d.Files) != 0 || d.MachineName != "box" {
		t.Fatalf("none %+v", d)
	}
	if _, err := s.app.Try(&pb.Request_ThreadDiff{ThreadDiff: &pb.ThreadDiff{Thread: "th_nope"}}); err == nil {
		t.Fatal("answered for a thread that is not there")
	}
}
