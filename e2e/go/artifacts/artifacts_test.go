// Package artifacts holds the end-to-end tests of what worker threads publish for people to look at
// (docs/product/artifacts.md): the publish, the gates that refuse a secret, and the page that runs only in its
// sandbox on the content host.
package artifacts

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const startCoord = `{"rules":[
 {"match":["chat.message","start: "],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["thread.idle"],"steps":[
   {"mcp":"post_message","args":{"text":"The plan is up.","thread_refs":["{{env.id}}"],"artifacts":["Q4 Plan"]}},
   {"text":"I showed the plan above."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// planWorker drafts a doc in its worktree and publishes it, lists and fetches it, publishes its next version on
// the live one, and is refused a third publish made from the first.
const planWorker = `{"rules":[
 {"match":["start: plan"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '# Q4 plan\\n\\nShip on Friday.\\n' > artifacts/q4-plan/index.md && git status --porcelain --untracked-files=all | grep -c artifacts/ || echo drafts-left-out","description":"Draft"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","title":"Q4 plan","note":"first cut"}},
   {"mcp":"artifact_list","args":{}},
   {"mcp":"artifact_get","args":{"artifact":"q4-plan"}},
   {"tool":"Bash","input":{"command":"printf '# Q4 plan\\n\\nShip on Monday.\\n' > artifacts/q4-plan/index.md","description":"Edit"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","artifact":"q4-plan","base":1,"note":"Monday now"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","artifact":"q4-plan","base":"v1","note":"again"}},
   {"text":"Published the plan."}]}
]}`

func mcpCalls(m *stack.Machine, tool string) []map[string]any {
	var out []map[string]any
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		if c["tool"] == tool {
			out = append(out, c)
		}
	}
	return out
}

// get is a signed-in GET of the app's own HTTP.
func get(t *testing.T, br *stack.Browser, url string) (int, http.Header, string) {
	t.Helper()
	res, err := br.HTTP.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, string(b)
}

// T1.6: a worker publishes a doc and its next version; every app has the artifact's record, the thread shows where
// it published, the app reads each version, the coordinator shows it under its message, git keeps its source, and
// a publish made from a version that is no longer live is refused with what to do.
func TestAWorkerPublishesADocEveryAppShows(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	b.GitHub.Git = true
	br, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Site"}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat, "fleet", "inbox")
	b.StartCoordinator(startCoord)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: planWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})

	th := kit.StartThread(t, app, pr.Id, "start: plan")
	app.Subscribe("thread:" + th.Id)
	card := app.Wait(chat, 90*time.Second, "the coordinator's message with the artifact", func(ev *pb.StreamEvent) bool {
		return len(ev.GetChatMessage().GetArtifacts()) > 0
	}).GetChatMessage().Artifacts[0]
	if card.Name != "q4-plan" || card.Version != 2 || card.Title != "Q4 plan" || card.Kind != "doc" {
		t.Fatalf("the card shows %v", card)
	}
	// The card is named by its title and its thread, as a real host does, and is the turn's one reply.
	stack.Eventually(t, 30*time.Second, "the turn that showed the card to end", func() bool {
		shown := false
		for _, ev := range app.Events(chat) {
			shown = shown || len(ev.GetChatMessage().GetArtifacts()) > 0
			if shown && ev.GetTurnEnd() != nil {
				return true
			}
		}
		return false
	})
	for _, ev := range app.Events(chat) {
		if strings.Contains(ev.GetChatMessage().GetText(), "I showed the plan") {
			t.Fatalf("the coordinator answered twice: %v", ev)
		}
	}

	rec := app.Latest(chat, func(ev *pb.StreamEvent) bool { return ev.GetArtifactChanged() != nil })["art:q4-plan"].GetArtifactChanged().GetArtifact()
	if rec.GetVersion() != 2 || rec.Note != "Monday now" || rec.Thread != th.Id || rec.ThreadTitle != th.Title || rec.Entry != "index.md" || rec.Excerpt != "# Q4 plan\n\nShip on Monday." {
		t.Fatalf("the project's record is %v", rec)
	}
	marks := app.Latest("thread:"+th.Id, func(ev *pb.StreamEvent) bool { return ev.GetArtifactChanged() != nil })
	if len(marks) != 2 || marks["art:q4-plan@1"] == nil || marks["art:q4-plan@2"] == nil {
		t.Fatalf("the thread marks %v", marks)
	}

	raw := b.URL + "/v1/artifacts/" + pr.Id + "/q4-plan/raw"
	if st, h, body := get(t, br, raw); st != http.StatusOK || body != "# Q4 plan\n\nShip on Monday.\n" || h.Get("X-Artifact-Version") != "2" || !strings.HasPrefix(h.Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("the live version: %d %q %v", st, body, h)
	}
	if st, _, body := get(t, br, raw+"?version=1"); st != http.StatusOK || body != "# Q4 plan\n\nShip on Friday.\n" {
		t.Fatalf("v1: %d %q", st, body)
	}
	if st, _ := b.NewBrowser().Get("/v1/artifacts/" + pr.Id + "/q4-plan/raw"); st != http.StatusUnauthorized {
		t.Fatalf("signed out: %d", st)
	}

	stack.Eventually(t, 30*time.Second, "the source in git", func() bool {
		page, _ := b.GitHub.File("acme/web", "zeus/integration", ".zeus/artifacts/q4-plan/index.md")
		manifest, _ := b.GitHub.File("acme/web", "zeus/integration", ".zeus/artifacts/q4-plan/artifact.yaml")
		return page == "# Q4 plan\n\nShip on Monday.\n" && strings.Contains(manifest, "version: 2\n")
	})

	publishes := mcpCalls(m, "artifact_publish")
	if len(publishes) != 3 || publishes[0]["is_error"] == true || publishes[1]["is_error"] == true {
		t.Fatalf("publishes %v", publishes)
	}
	if res, _ := publishes[2]["result"].(string); publishes[2]["is_error"] != true || !strings.Contains(res, "live is 2 (Monday now), not 1") || !strings.Contains(res, "artifact_get") {
		t.Fatalf("a publish from v1 answered %v", publishes[2])
	}
	if l := mcpCalls(m, "artifact_list"); len(l) != 1 || !strings.Contains(l[0]["result"].(string), `"yours":true`) {
		t.Fatalf("artifact_list answered %v", l)
	}
	if g := mcpCalls(m, "artifact_get"); len(g) != 1 || !strings.Contains(g[0]["result"].(string), "base 1") {
		t.Fatalf("artifact_get answered %v", g)
	}
	var shown strings.Builder
	for _, ev := range app.Events("thread:" + th.Id) {
		shown.WriteString(ev.String())
	}
	if !strings.Contains(shown.String(), "drafts-left-out") {
		t.Fatalf("the drafts under artifacts/ showed in git status: %.2000s", shown.String())
	}
}
