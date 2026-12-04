package onhost

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const pullCoord = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const pullWorker = `{"rules":[
 {"match":["start: fix"],"steps":[
   {"tool":"Bash","input":{"command":"printf 'one\\n' >> README.md","description":"Change a file"}},
   {"mcp":"open_pull_request","args":{"title":"Fix the total","head":"fix-total"}},
   {"text":"opened"}]}
]}`

// Git for a project on its computer: the thread opens a pull request through the broker's GitHub App (the project's
// computer asks the broker, which is the one that reaches GitHub), the app reads it and the thread's changes, and
// merges it. The changes are read from the computer that ran the thread and answered by the one that holds it.
func TestAPullRequestOfAProjectOnItsComputer(t *testing.T) {
	gh := codehost.Start(t, "acme", "web")
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}, Env: append(gh.Env(), "BROKER_PULL_POLL=1s", "BROKER_PULL_IDLE=1h")})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(pullCoord)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: pullWorker, Repos: map[string]string{"acme/web": gh.Checkout("acme/web")}})
	var on string
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == stack.CoordinatorName {
			on = mc.Id
		}
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repos: []string{"acme/web"}, CoordinatorMachine: on}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)

	th := kit.StartThread(t, app, pr.Id, "start: fix")
	kit.WaitFinished(t, app, th.Id, 1)
	var p *pb.PullRequest
	stack.Eventually(t, 20*time.Second, "the thread's pull request", func() bool {
		for _, ev := range app.Events("thread:" + th.Id) {
			if c := ev.GetPullRequestChanged().GetPullRequest(); c != nil && c.Number == 1 {
				p = c
			}
		}
		return p != nil && p.State == "open"
	})
	if p.Repo != "acme/web" || p.Title != "Fix the total" || p.Thread != th.Id || !strings.HasSuffix(p.Url, "/acme/web/pull/1") {
		t.Fatalf("pull request %+v", p)
	}
	got := app.Do(&pb.Request_PrGet{PrGet: &pb.PrGet{Project: pr.Id, Repo: "acme/web", Number: 1}}).GetPullRequest()
	if got.GetTitle() != "Fix the total" || got.GetHeadSha() == "" {
		t.Fatalf("read again: %+v", got)
	}
	d := app.Do(&pb.Request_ThreadDiff{ThreadDiff: &pb.ThreadDiff{Thread: th.Id}}).GetChangedFiles()
	if d.GetTotal() != 1 || d.GetFiles()[0].GetPath() != "README.md" || d.GetMachineName() != "box" {
		t.Fatalf("the thread's changes: %+v", d)
	}
	// It changes on GitHub while the app shows the thread: the project's computer hears from the broker that someone
	// is looking and asks GitHub at the broker's faster pace, not once an hour.
	gh.API.Change("acme/web#1", func(f *codehost.Pull) { f.Draft = true })
	app.Wait("thread:"+th.Id, 20*time.Second, "the pull request turns draft", func(ev *pb.StreamEvent) bool {
		return ev.GetPullRequestChanged().GetPullRequest().GetState() == "draft"
	})
	gh.API.Change("acme/web#1", func(f *codehost.Pull) { f.Draft = false })
	merged := app.Do(&pb.Request_PrMerge{PrMerge: &pb.PrMerge{Project: pr.Id, Repo: "acme/web", Number: 1, HeadSha: got.GetHeadSha()}}).GetPullRequest()
	if merged.GetState() != "merged" {
		t.Fatalf("merged: %+v", merged)
	}
	if ours := b.Strings(`SELECT count(*)::text FROM public.pull_requests`); ours[0] != "0" {
		t.Fatalf("%s pull requests in the broker", ours[0])
	}
}
