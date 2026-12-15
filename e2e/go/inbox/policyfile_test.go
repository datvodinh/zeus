package inbox

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const policyPath = ".zeus/policy.yaml"

// policyCoord starts threads in the project's repository and merges pull request #1 when asked.
const policyCoord = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["chat.message","merge again"],"steps":[{"mcp":"merge_pull_request","args":{"number":1}},
   {"mcp":"post_message","args":{"text":"again: ok={{last.ok}} {{last.error}}"}}]},
 {"match":["chat.message","merge it"],"steps":[{"mcp":"merge_pull_request","args":{"number":1}},
   {"mcp":"post_message","args":{"text":"first: ok={{last.ok}} {{last.error}}"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// policyWorker builds, or changes the policy file to ask every step on a branch of its own and opens a pull request.
const policyWorker = `{"rules":[
 {"match":["start: tighten"],"steps":[
   {"tool":"Bash","input":{"command":"git fetch -q origin zeus/integration && git checkout -q -B tighten origin/zeus/integration && sed 's/^mode: .*/mode: ask_every/' .zeus/policy.yaml > p.tmp && mv p.tmp .zeus/policy.yaml && git -c user.name=w -c user.email=w@example.com commit -qam Tighten && git push -q origin HEAD:tighten && echo pushed","description":"Tighten the policy"}},
   {"mcp":"open_pull_request","args":{"title":"Ask every step","head":"tighten"}},{"text":"opened"}]},
 {"match":["build"],"steps":[
   {"tool":"Bash","input":{"command":"echo built > out.txt && echo built","description":"Build"}},
   {"text":"build step done"}]}
]}`

type policyStack struct {
	b   *stack.Broker
	app *stack.App
	pr  *pb.Project
}

func startPolicy(t *testing.T) *policyStack {
	t.Helper()
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s", "BROKER_PULL_IDLE=1h"}})
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(policyCoord)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: policyWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})
	return &policyStack{b: b, app: app, pr: pr}
}

// policyFile waits for the policy file on the integration branch to hold want.
func (s *policyStack) policyFile(t *testing.T, what, want string) string {
	t.Helper()
	var body string
	stack.Eventually(t, 20*time.Second, what, func() bool {
		var ok bool
		body, ok = s.b.GitHub.File("acme/web", "zeus/integration", policyPath)
		return ok && strings.Contains(body, want)
	})
	return body
}

// say sends a message in the project's chat and waits for the coordinator's line that holds reply.
func (s *policyStack) say(t *testing.T, text, reply string) *pb.ChatMessage {
	t.Helper()
	s.app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: s.pr.Id, Text: text}})
	return kit.ChatSays(t, s.app, s.pr.Id, reply)
}

// build starts a thread whose one step is a build and says whether it asked.
func (s *policyStack) build(t *testing.T, title string) *pb.Approval {
	t.Helper()
	th := kit.StartThread(t, s.app, s.pr.Id, "start: build "+title)
	ap := kit.AskedFor(t, s.app, th)
	if ap != nil {
		if err := kit.Resolve(s.app, ap.Id, "allow", "once", nil); err != nil {
			t.Fatal(err)
		}
	}
	kit.WaitFinished(t, s.app, th.Id, 1)
	return ap
}

// The project's policy is .zeus/policy.yaml on its integration branch: written from Settings, rewritten when they
// change, and what the policy check reads. A change pushed straight to the branch, not through a pull request you
// allowed, is not trusted: the file is put back and the policy stays as it was.
func TestPolicyReadsItsFile(t *testing.T) {
	s := startPolicy(t)
	body := s.policyFile(t, "the policy file", "mode: auto")
	if !strings.Contains(body, "only_listed_hosts: false") {
		t.Fatalf("the policy file:\n%s", body)
	}
	if ap := s.build(t, "one"); ap != nil {
		t.Fatalf("auto asked: %+v", ap)
	}

	kit.SaveSettings(s.app, func(st *pb.Settings) { st.AgentMode = "ask_every" })
	s.policyFile(t, "the file follows Settings", "mode: ask_every")
	if ap := s.build(t, "two"); ap == nil {
		t.Fatal("ask every step did not ask")
	}
	kit.SaveSettings(s.app, func(st *pb.Settings) { st.AgentMode = "auto" })
	auto := s.policyFile(t, "the file follows Settings back", "mode: auto")

	// Pushed straight to the branch by someone: put back, and the policy is unchanged.
	s.b.GitHub.PutFile("acme/web", "zeus/integration", policyPath, strings.Replace(auto, "mode: auto", "mode: ask_every", 1), "Ask every step")
	stack.Eventually(t, 20*time.Second, "the untrusted change is put back", func() bool {
		got, _ := s.b.GitHub.File("acme/web", "zeus/integration", policyPath)
		return got == auto
	})
	if ap := s.build(t, "three"); ap != nil {
		t.Fatalf("the untrusted file decided: %+v", ap)
	}
}

// A pull request that changes the policy file waits for you: the coordinator's merge is refused and a card asks in
// the Inbox. Once you allow, the coordinator merges it and the file is the project's policy.
func TestPolicyChangeAsksYou(t *testing.T) {
	s := startPolicy(t)
	s.policyFile(t, "the policy file", "mode: auto")
	th := kit.StartThread(t, s.app, s.pr.Id, "start: tighten")
	kit.WaitFinished(t, s.app, th.Id, 1)

	got := s.say(t, "merge it", "first:").GetText()
	if !strings.HasPrefix(got, "first: ok=false") || !strings.Contains(got, "policy") {
		t.Fatalf("the coordinator's merge of a policy change: %s", got)
	}
	if body, _ := s.b.GitHub.File("acme/web", "zeus/integration", policyPath); !strings.Contains(body, "mode: auto") {
		t.Fatalf("the policy change merged before you allowed it:\n%s", body)
	}
	var card *pb.Approval
	stack.Eventually(t, 20*time.Second, "the policy change's card", func() bool {
		for _, ev := range s.app.Events("inbox") {
			if a := ev.GetApprovalRequested(); a != nil && a.Approval.Action == "policy_change" {
				card = a.Approval
			}
		}
		return card != nil
	})
	if !strings.Contains(card.Detail, "#1") || card.Project != s.pr.Id {
		t.Fatalf("the card: %+v", card)
	}
	if err := kit.Resolve(s.app, card.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	if got := s.say(t, "merge again", "again:").GetText(); !strings.HasPrefix(got, "again: ok=true") {
		t.Fatalf("the merge once allowed: %s", got)
	}
	s.policyFile(t, "the merged policy", "mode: ask_every")
	stack.Eventually(t, 20*time.Second, "the merged file stays", func() bool {
		body, _ := s.b.GitHub.File("acme/web", "zeus/integration", policyPath)
		return strings.Contains(body, "mode: ask_every")
	})
	if ap := s.build(t, "after"); ap == nil {
		t.Fatal("the allowed policy file did not decide: the build did not ask")
	}
}
