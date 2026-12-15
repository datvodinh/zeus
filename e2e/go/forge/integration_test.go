package forge

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// integrationCoord starts threads in the project's repository and merges the pull request a message names.
const integrationCoord = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["chat.message","merge one"],"steps":[{"mcp":"merge_pull_request","args":{"number":1}},
   {"mcp":"post_message","args":{"text":"one: ok={{last.ok}} conflict={{last.conflict}} {{last.error}}"}}]},
 {"match":["chat.message","merge two again"],"steps":[{"mcp":"merge_pull_request","args":{"number":2}},
   {"mcp":"post_message","args":{"text":"again: ok={{last.ok}} conflict={{last.conflict}} {{last.error}}"}}]},
 {"match":["chat.message","merge two"],"steps":[{"mcp":"merge_pull_request","args":{"number":2}},
   {"mcp":"post_message","args":{"text":"two: ok={{last.ok}} conflict={{last.conflict}} {{last.error}}"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// change is a worker step that adds a line to README.md, commits and pushes it as branch.
func change(line, branch string) string {
	return `{"tool":"Bash","input":{"command":"printf '` + line + `\\n' >> README.md && git add -A && git -c user.name=w -c user.email=w@example.com commit -qm ` +
		line + ` && git push -q origin HEAD:` + branch + ` && echo pushed","description":"Commit and push"}}`
}

const integrationWorker = `{"rules":[
 {"match":["start: one"],"steps":[` + `CHANGE_ONE` + `,{"mcp":"open_pull_request","args":{"title":"One","head":"one"}},{"text":"opened"}]},
 {"match":["start: two"],"steps":[` + `CHANGE_TWO` + `,{"mcp":"open_pull_request","args":{"title":"Two","head":"two"}},{"text":"opened"}]},
 {"match":["start: main"],"steps":[` + `CHANGE_MAIN` + `,{"mcp":"open_pull_request","args":{"title":"Straight to main","head":"main-fix","base":"main"}},{"text":"opened"}]},
 {"match":["merge the integration branch"],"steps":[
   {"tool":"Bash","input":{"command":"git fetch -q origin zeus/integration && (git -c user.name=w -c user.email=w@example.com merge -q origin/zeus/integration || (printf '# web\\none\\ntwo\\n' > README.md && git add README.md && git -c user.name=w -c user.email=w@example.com commit -qm Resolve)) && git push -q origin HEAD:two && echo resolved","description":"Merge the integration branch"}},
   {"text":"resolved"}]}
]}`

// lines is a git log, one commit subject a line.
func lines(log string) []string {
	return strings.Split(strings.TrimSpace(log), "\n")
}

type integrationStack struct {
	b   *stack.Broker
	app *stack.App
	pr  *pb.Project
}

func startIntegration(t *testing.T) *integrationStack {
	t.Helper()
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s", "BROKER_PULL_IDLE=1h"}})
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(integrationCoord)
	worker := strings.NewReplacer("CHANGE_ONE", change("one", "one"), "CHANGE_TWO", change("two", "two"), "CHANGE_MAIN", change("main", "main-fix")).Replace(integrationWorker)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})
	return &integrationStack{b: b, app: app, pr: pr}
}

// say sends a message in the project's chat and waits for the coordinator's line that starts with reply.
func (s *integrationStack) say(t *testing.T, text, reply string) string {
	t.Helper()
	s.app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: s.pr.Id, Text: text}})
	return kit.ChatSays(t, s.app, s.pr.Id, reply).GetText()
}

func (s *integrationStack) thread(t *testing.T, goal string) *pb.Thread {
	t.Helper()
	th := kit.StartThread(t, s.app, s.pr.Id, goal)
	kit.WaitFinished(t, s.app, th.Id, 1)
	return th
}

// A project's integration branch is made with it. A thread in the project's repository starts from it and its pull
// request merges into it, and the coordinator merges that pull request by itself: no card, no person. The default
// branch does not move.
func TestCoordinatorMergesIntoIntegration(t *testing.T) {
	s := startIntegration(t)
	if !slices.Contains(s.b.GitHub.Branches, "acme/web zeus/integration") || s.pr.IntegrationBranch != "zeus/integration" {
		t.Fatalf("the integration branch: made %v, project says %q", s.b.GitHub.Branches, s.pr.IntegrationBranch)
	}
	s.thread(t, "start: one")
	p := s.b.GitHub.API.ByID["acme/web#1"]
	if p == nil || p.Base != "zeus/integration" || p.Head != "one" {
		t.Fatalf("the thread's pull request: %+v", p)
	}
	if got := s.say(t, "merge one", "one:"); !strings.HasPrefix(got, "one: ok=true") {
		t.Fatalf("the coordinator's merge: %s", got)
	}
	if log := s.b.GitHub.Log("acme/web", "zeus/integration"); !slices.Contains(lines(log), "one") {
		t.Fatalf("the integration branch:\n%s", log)
	}
	if log := s.b.GitHub.Log("acme/web", "main"); slices.Contains(lines(log), "one") {
		t.Fatalf("main moved:\n%s", log)
	}
	for _, ev := range s.app.Events("inbox") {
		if a := ev.GetApprovalRequested(); a != nil && strings.Contains(a.Approval.Detail, "erge") {
			t.Fatalf("the merge asked: %+v", a.Approval)
		}
	}
	// A thread started now starts from the integration branch: its pull request holds only its own change.
	s.thread(t, "start: two")
	if base := strings.TrimSpace(s.b.GitHub.Log("acme/web", "two")); !strings.HasPrefix(base, "two\n") || !slices.Contains(lines(base), "one") {
		t.Fatalf("the second thread did not start from the integration branch:\n%s", base)
	}
}

// Two threads change the same lines. The first merges; the second conflicts, and the coordinator is told to have
// the thread merge the integration branch into its own and resolve it. Once it has, the coordinator merges it and
// both changes are on the integration branch.
func TestCoordinatorResolvesAConflict(t *testing.T) {
	s := startIntegration(t)
	s.thread(t, "start: one")
	two := s.thread(t, "start: two")
	if got := s.say(t, "merge one", "one:"); !strings.HasPrefix(got, "one: ok=true") {
		t.Fatalf("the first merge: %s", got)
	}
	if got := s.say(t, "merge two", "two:"); !strings.HasPrefix(got, "two: ok=false conflict=true") || !strings.Contains(got, "message_thread") {
		t.Fatalf("the conflict: %s", got)
	}
	s.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: two.Id, Text: "#2 conflicts: merge the integration branch into your branch, resolve and push"}})
	kit.WaitFinished(t, s.app, two.Id, 2)
	if got := s.say(t, "merge two again", "again:"); !strings.HasPrefix(got, "again: ok=true") {
		t.Fatalf("the merge once resolved: %s", got)
	}
	readme := s.b.GitHub.Show("acme/web", "zeus/integration", "README.md")
	if !strings.Contains(readme, "one\n") || !strings.Contains(readme, "two\n") {
		t.Fatalf("README.md on the integration branch:\n%s", readme)
	}
}

// Only a person merges into the default branch: the coordinator's merge of a pull request into main is refused and
// recorded, and main does not move. The person merges the integration branch into main from the app: the project
// says how far ahead it is, opens that pull request, and pr.merge merges it.
func TestDefaultBranchIsYours(t *testing.T) {
	s := startIntegration(t)
	s.thread(t, "start: one")
	s.thread(t, "start: main")
	if p := s.b.GitHub.API.ByID["acme/web#2"]; p == nil || p.Base != "main" {
		t.Fatalf("the pull request into main: %+v", p)
	}
	if got := s.say(t, "merge two", "two:"); !strings.HasPrefix(got, "two: ok=false") || !strings.Contains(got, "only the person merges into the default branch") {
		t.Fatalf("the coordinator's merge into main: %s", got)
	}
	if log := s.b.GitHub.Log("acme/web", "main"); slices.Contains(lines(log), "main") {
		t.Fatalf("main moved:\n%s", log)
	}
	if got := s.say(t, "merge one", "one:"); !strings.HasPrefix(got, "one: ok=true") {
		t.Fatalf("the merge into the integration branch: %s", got)
	}

	// Ahead by the thread's commit, its merge and the project's policy file, which the policy pass writes within a
	// poll of its own.
	var in *pb.Integration
	stack.Eventually(t, 30*time.Second, "the policy file on the integration branch", func() bool {
		in = s.app.Do(&pb.Request_IntegrationGet{IntegrationGet: &pb.IntegrationGet{Project: s.pr.Id}}).GetIntegration()
		return in.Ahead >= 3
	})
	if in.Branch != "zeus/integration" || in.Base != "main" || in.Ahead != 3 || in.PullRequest != nil {
		t.Fatalf("the integration branch: %+v", in)
	}
	in = s.app.Do(&pb.Request_IntegrationPropose{IntegrationPropose: &pb.IntegrationPropose{Project: s.pr.Id}}).GetIntegration()
	p := in.GetPullRequest()
	if p.GetHead() != "zeus/integration" || p.GetBase() != "main" || p.GetState() != "open" {
		t.Fatalf("the pull request into main: %+v", in)
	}
	again := s.app.Do(&pb.Request_IntegrationPropose{IntegrationPropose: &pb.IntegrationPropose{Project: s.pr.Id}}).GetIntegration()
	if again.GetPullRequest().GetNumber() != p.Number {
		t.Fatalf("a second pull request: %d, then %d", p.Number, again.GetPullRequest().GetNumber())
	}
	merged := s.app.Do(&pb.Request_PrMerge{PrMerge: &pb.PrMerge{Project: s.pr.Id, Repo: "acme/web", Number: p.Number, HeadSha: p.HeadSha}}).GetPullRequest()
	if merged.State != "merged" || !slices.Contains(lines(s.b.GitHub.Log("acme/web", "main")), "one") {
		t.Fatalf("after the person's merge: %+v\n%s", merged, s.b.GitHub.Log("acme/web", "main"))
	}
}
