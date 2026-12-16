package artifacts

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// reviewCoord starts threads, decides each proposal by its note (shown, then accepted; two made on the same version,
// both accepted, the first only once the second is in; one rejected) and retracts the plan when asked.
const reviewCoord = `{"rules":[
 {"match":["chat.message","start: "],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["chat.message","retract: "],"steps":[
   {"mcp":"artifact_retract","args":{"artifact":"q4-plan","reason":"{{env.text}}"}}]},
 {"match":["Tuesday first","Thursday second"],"once":true,"capture":{"first":"Tuesday first\\. Look at it with artifact_review proposal=(\\S+) action","second":"Thursday second\\. Look at it with artifact_review proposal=(\\S+) action"},"steps":[
   {"mcp":"artifact_review","args":{"proposal":"{{var.first}}","action":"accept"}},
   {"mcp":"artifact_review","args":{"proposal":"{{var.second}}","action":"accept"}}]},
 {"match":["Tuesday first"],"once":true,"capture":{"first":"Tuesday first\\. Look at it with artifact_review proposal=(\\S+) action"},"steps":[
   {"sleep_ms":3000},
   {"mcp":"artifact_review","args":{"proposal":"{{var.first}}","action":"accept"}}]},
 {"match":["Thursday second"],"once":true,"capture":{"second":"Thursday second\\. Look at it with artifact_review proposal=(\\S+) action"},"steps":[
   {"mcp":"artifact_review","args":{"proposal":"{{var.second}}","action":"accept"}}]},
 {"match":["Wednesday maybe"],"once":true,"capture":{"p":"Wednesday maybe\\. Look at it with artifact_review proposal=(\\S+) action"},"steps":[
   {"mcp":"artifact_review","args":{"proposal":"{{var.p}}","action":"reject","note":"We keep Tuesday."}}]},
 {"match":["Monday now"],"once":true,"capture":{"p":"Monday now\\. Look at it with artifact_review proposal=(\\S+) action"},"steps":[
   {"mcp":"artifact_review","args":{"proposal":"{{var.p}}","action":"show"}},
   {"mcp":"artifact_review","args":{"proposal":"{{var.p}}","action":"accept"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// proposeWorker: the plan thread publishes the plan; other threads publish versions of it, which are proposals.
const proposeWorker = `{"rules":[
 {"match":["start: plan"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '# Q4 plan\\n\\nShip on Friday.\\n' > artifacts/q4-plan/index.md","description":"Draft"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","title":"Q4 plan"}},
   {"text":"Published the plan."}]},
 {"match":["start: edit"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '# Q4 plan\\n\\nShip on Monday.\\n' > artifacts/q4-plan/index.md","description":"Edit"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","artifact":"q4-plan","base":1,"note":"Monday now"}},
   {"text":"Proposed Monday."}]},
 {"match":["start: race"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '# Q4 plan\\n\\nShip on Tuesday.\\n' > artifacts/q4-plan/index.md","description":"Edit"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","artifact":"q4-plan","base":2,"note":"Tuesday first"}},
   {"tool":"Bash","input":{"command":"printf '# Q4 plan\\n\\nShip on Thursday.\\n' > artifacts/q4-plan/index.md","description":"Edit"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","artifact":"q4-plan","base":2,"note":"Thursday second"}},
   {"text":"Proposed two days."}]},
 {"match":["start: wednesday"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '# Q4 plan\\n\\nShip on Wednesday.\\n' > artifacts/q4-plan/index.md","description":"Edit"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","artifact":"q4-plan","base":3,"note":"Wednesday maybe"}},
   {"text":"Proposed Wednesday."}]}
]}`

// T2.6: another thread's version of the plan is a proposal the coordinator reviews: show compares, accept makes the
// next version, of two made on one version only the first is accepted, reject says why, and each thread hears it.
// Retract takes the plan off every app and out of the repository, whose history keeps it.
func TestAProposalIsReviewedByTheCoordinator(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	b.GitHub.Git = true
	br, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Site"}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat, "fleet", "inbox")
	co := b.StartCoordinator(reviewCoord)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: proposeWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})

	live := func(version int32, what string) *pb.Artifact {
		t.Helper()
		var a *pb.Artifact
		app.Wait(chat, 90*time.Second, what, func(ev *pb.StreamEvent) bool {
			if x := ev.GetArtifactChanged().GetArtifact(); x.GetName() == "q4-plan" && x.GetVersion() == version {
				a = x
				return true
			}
			return false
		})
		return a
	}
	heard := func(what string) {
		t.Helper()
		stack.Eventually(t, 60*time.Second, "a thread told "+what, func() bool {
			for _, turn := range kit.Calls(m.Calls(), "turn") {
				if p, _ := turn["prompt"].(string); strings.Contains(p, what) {
					return true
				}
			}
			return false
		})
	}
	inGit := func(want string) {
		t.Helper()
		stack.Eventually(t, 30*time.Second, "the plan in git says "+want, func() bool {
			page, _ := b.GitHub.File("acme/web", "zeus/integration", ".zeus/artifacts/q4-plan/index.md")
			return strings.Contains(page, want)
		})
	}

	plan := kit.StartThread(t, app, pr.Id, "start: plan")
	if a := live(1, "the plan"); a.GetThread() != plan.Id {
		t.Fatalf("the plan is %v", a)
	}

	kit.StartThread(t, app, pr.Id, "start: edit")
	if a := live(2, "the accepted proposal"); a.GetNote() != "Monday now" {
		t.Fatalf("v2 is %v", a)
	}
	heard("The coordinator accepted your proposal")
	inGit("Ship on Monday.")
	var shown string
	for _, c := range kit.Calls(co.Calls(), "mcp") {
		if c["tool"] == "artifact_review" && strings.Contains(c["result"].(string), "Ship on Monday") {
			shown, _ = c["result"].(string)
			break
		}
	}
	if !strings.Contains(shown, "-Ship on Friday.") || !strings.Contains(shown, "+Ship on Monday.") {
		t.Fatalf("show compared it with the live version as %q", shown)
	}
	for _, c := range mcpCalls(m, "artifact_publish") {
		args, _ := c["args"].(map[string]any)
		if res, _ := c["result"].(string); args["note"] == "Monday now" && (c["is_error"] == true || !strings.Contains(res, `"status":"proposed"`)) {
			t.Fatalf("the edit's publish answered %v", c)
		}
	}

	kit.StartThread(t, app, pr.Id, "start: race")
	if a := live(3, "the first of two proposals"); a.GetNote() != "Tuesday first" {
		t.Fatalf("v3 is %v", a)
	}
	heard("is stale: it was made on v2 and v3 is live")
	inGit("Ship on Tuesday.")

	kit.StartThread(t, app, pr.Id, "start: wednesday")
	heard("The coordinator rejected your proposal")
	heard("We keep Tuesday.")
	for _, ev := range app.Events(chat) {
		if a := ev.GetArtifactChanged().GetArtifact(); a.GetName() == "q4-plan" && a.GetVersion() > 3 {
			t.Fatalf("a stale or rejected proposal became %v", a)
		}
	}

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "retract: q4-plan, it was a draft"}})
	app.Wait(chat, 60*time.Second, "the plan retracted", func(ev *pb.StreamEvent) bool {
		a := ev.GetArtifactChanged().GetArtifact()
		return a.GetName() == "q4-plan" && a.GetRetracted()
	})
	stack.Eventually(t, 30*time.Second, "the plan's folder deleted from git", func() bool {
		_, ok := b.GitHub.File("acme/web", "zeus/integration", ".zeus/artifacts/q4-plan/index.md")
		return !ok
	})
	if log := b.GitHub.Log("acme/web", "zeus/integration"); !strings.Contains(log, "Retract Q4 plan") {
		t.Fatalf("the integration branch's history:\n%s", log)
	}
	if st, _, _ := get(t, br, b.URL+"/v1/artifacts/"+pr.Id+"/q4-plan/raw"); st != http.StatusNotFound {
		t.Fatalf("a retracted plan still reads: %d", st)
	}
}
