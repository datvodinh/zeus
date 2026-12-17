package projects

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// schemaOf is the schema of the records that hold a project: the broker's, or a computer's.
func schemaOf(t *testing.T, b *stack.Broker, project string) string {
	t.Helper()
	for _, s := range b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_name = 'projects' AND (table_schema = 'public' OR table_schema LIKE 'records\_%')`) {
		if len(b.Strings(`SELECT id FROM `+s+`.projects WHERE id = $1`, project)) == 1 {
			return s
		}
	}
	t.Fatalf("no records hold %s", project)
	return ""
}

// memoryFile waits for a file under .zeus/memory/ on the integration branch of repo whose text has want.
func memoryFile(t *testing.T, b *stack.Broker, repo, want string) string {
	t.Helper()
	var found string
	stack.Eventually(t, 40*time.Second, "a memory file saying "+want, func() bool {
		for _, p := range b.GitHub.Tree(repo, "zeus/integration", ".zeus/memory/") {
			if body, ok := b.GitHub.File(repo, "zeus/integration", p); ok && strings.Contains(body, want) {
				found = p
				return true
			}
		}
		return false
	})
	return found
}

// Memory moves to files: every entry a project had is a file in its repository,
// .zeus/memory/<kind>/<slug>.md, and a workspace entry is copied into each project, then kept as moved.
func TestMemoryMovesToFiles(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	b.GitHub.NewRepo("api")
	web := app.Do(create(&pb.ProjectCreate{Name: "Web", Repository: "acme/web"})).GetProject().GetProject()
	api := app.Do(create(&pb.ProjectCreate{Name: "API", Repository: "acme/api"})).GetProject().GetProject()
	s := schemaOf(t, b, web.Id)
	b.SQL(`INSERT INTO `+s+`.memory_entries (id, project_id, kind, subject, body, pinned, actor, trust) VALUES
	  ('mem_webcheckout1', $1, 'fact', 'checkout', 'Checkout totals round once, at the end.', true, 'coordinator', 'coordinator'),
	  ('mem_wsdeploy0001', NULL, 'decision', 'deploys', 'Deploys go through staging first.', false, 'human', 'principal')`, web.Id)

	p := memoryFile(t, b, "acme/web", "Checkout totals round once")
	if !strings.HasPrefix(p, ".zeus/memory/fact/checkout-") {
		t.Fatalf("the entry's file: %s", p)
	}
	body, _ := b.GitHub.File("acme/web", "zeus/integration", p)
	for _, want := range []string{"---\nid: mem_webcheckout1\nkind: fact\nsubject: \"checkout\"\npinned: true\n", "\n---\n\nCheckout totals round once, at the end.\n"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the file has no %q:\n%s", want, body)
		}
	}
	for _, repo := range []string{"acme/web", "acme/api"} {
		if p := memoryFile(t, b, repo, "Deploys go through staging first."); !strings.HasPrefix(p, ".zeus/memory/decision/deploys-") {
			t.Fatalf("the workspace entry in %s: %s", repo, p)
		}
	}
	if st := b.Strings(`SELECT status FROM ` + s + `.memory_entries WHERE id = 'mem_wsdeploy0001'`); !slices.Equal(st, []string{"moved"}) {
		t.Fatalf("the workspace entry after the move: %v", st)
	}
	if n := len(b.Strings(`SELECT id FROM `+s+`.memory_entries WHERE copied_from = 'mem_wsdeploy0001' AND project_id = ANY($1)`, []string{web.Id, api.Id})); n != 2 {
		t.Fatalf("%d copies of the workspace entry, want one a project", n)
	}
}

const memoryWorker = `{"rules":[
 {"match":["start: recall"],"steps":[
   {"mcp":"memory_search","args":{"query":"staging"}},
   {"text":"recalled"}]},
 {"match":["start: propose"],"steps":[
   {"mcp":"memory_propose","args":{"kind":"fact","subject":"payments","text":"Refunds over 100 EUR need a second look."}},
   {"mcp":"memory_propose","args":{"kind":"fact","subject":"payments","text":"Refunds are instant."}},
   {"text":"proposed"}]}
]}`

func mcpResult(t *testing.T, box *stack.Machine, tool string) []string {
	t.Helper()
	var out []string
	for _, c := range kit.Calls(box.Calls(), "mcp") {
		if c["tool"] == tool {
			r, _ := c["result"].(string)
			out = append(out, r)
		}
	}
	return out
}

func startMemory(t *testing.T) (*stack.Broker, *stack.App, *stack.Machine, *stack.Machine, *pb.Project) {
	t.Helper()
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := app.Do(create(&pb.ProjectCreate{Name: "Web", Repository: "acme/web"})).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet")
	coord := b.StartCoordinator(briefCoord)
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: memoryWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})
	return b, app, coord, box, pr
}

// reviewCoord is briefCoord that also answers a memory.changed wake: shows the change, then keeps it (accept) or puts
// it back (reject), and says so in the chat.
func reviewCoord(action string) string {
	return `{"rules":[
 {"match":["memory.changed"],"steps":[
   {"mcp":"memory_review","args":{"id":"{{env.id}}","action":"show"}},
   {"mcp":"memory_review","args":{"id":"{{env.id}}","action":"` + action + `"}},
   {"mcp":"post_message","args":{"text":"reviewed the memory change: ` + action + `"}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`
}

// outsideMemory waits until the writer has taken the branch as it was, then adds a memory file on it as a person on
// GitHub would.
func outsideMemory(t *testing.T, b *stack.Broker, path string) {
	t.Helper()
	stack.Eventually(t, 15*time.Second, "the policy file on the integration branch", func() bool {
		_, ok := b.GitHub.File("acme/web", "zeus/integration", ".zeus/policy.yaml")
		return ok
	})
	b.GitHub.PutFile("acme/web", "zeus/integration", path,
		"---\nsubject: \"deploys\"\npinned: true\n---\n\nDeploys go through staging first.\n", "Remember how we deploy")
}

// noMemoryCard fails when the Inbox got a card about a change to project memory.
func noMemoryCard(t *testing.T, app *stack.App) {
	t.Helper()
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "repository_change" {
			t.Fatalf("a change to memory reached the Inbox: %s", a.Detail)
		}
	}
}

// single-writer, then the owner 2026-12-17: a memory file added on the branch outside the app is the coordinator's to
// review, never a card in your Inbox; once it keeps it, it is memory: the next brief says it and search finds it.
func TestAMemoryFileAddedOnTheBranchIsMemoryOnceTheCoordinatorKeepsIt(t *testing.T) {
	b, app, coord, box, pr := startMemory(t)
	app.Subscribe("inbox")
	coord.SetScenario(reviewCoord("accept"))
	const path = ".zeus/memory/decision/deploys.md"
	outsideMemory(t, b, path)
	kit.ChatSays(t, app, pr.Id, "reviewed the memory change: accept")
	shown := mcpResult(t, coord, "memory_review")
	if len(shown) != 2 || !strings.Contains(shown[0], path) || !strings.Contains(shown[0], "Deploys go through staging first.") || !strings.Contains(shown[0], `"change":"added"`) {
		t.Fatalf("the coordinator's review: %v", shown)
	}
	s := schemaOf(t, b, pr.Id)
	stack.Eventually(t, 15*time.Second, "the kept file is an entry", func() bool {
		return len(b.Strings(`SELECT id FROM `+s+`.memory_entries WHERE project_id = $1 AND status = 'active' AND actor = 'coordinator' AND body = 'Deploys go through staging first.'`, pr.Id)) == 1
	})
	th := kit.StartThread(t, app, pr.Id, "start: recall")
	kit.WaitFinished(t, app, th.Id, 1)
	var system string
	for _, c := range kit.Calls(box.Calls(), "start") {
		system, _ = c["system"].(string)
	}
	if !strings.Contains(system, "Deploys go through staging first.") {
		t.Fatalf("the run's brief:\n%s", system)
	}
	found := mcpResult(t, box, "memory_search")
	var res struct {
		Count   int              `json:"count"`
		Entries []map[string]any `json:"entries"`
	}
	if len(found) != 1 || json.Unmarshal([]byte(found[0]), &res) != nil || res.Count != 1 || res.Entries[0]["subject"] != "deploys" || res.Entries[0]["kind"] != "decision" {
		t.Fatalf("the search: %v", found)
	}
	noMemoryCard(t, app)
}

// The owner 2026-12-17: a memory file added on the branch outside the app that the coordinator rejects is put back,
// is never memory, and never reaches your Inbox.
func TestAMemoryFileTheCoordinatorRejectsIsPutBack(t *testing.T) {
	b, app, coord, _, pr := startMemory(t)
	app.Subscribe("inbox")
	coord.SetScenario(reviewCoord("reject"))
	const path = ".zeus/memory/decision/deploys.md"
	outsideMemory(t, b, path)
	kit.ChatSays(t, app, pr.Id, "reviewed the memory change: reject")
	stack.Eventually(t, 20*time.Second, "the file put back", func() bool {
		_, ok := b.GitHub.File("acme/web", "zeus/integration", path)
		return !ok
	})
	s := schemaOf(t, b, pr.Id)
	if n := len(b.Strings(`SELECT id FROM `+s+`.memory_entries WHERE project_id = $1 AND body = 'Deploys go through staging first.'`, pr.Id)); n != 0 {
		t.Fatalf("%d entries from a change the coordinator put back", n)
	}
	noMemoryCard(t, app)
}

// single-writer: a worker's proposed memory is a row the coordinator reviews, never a pull request. Accepted, the
// entry is memory and the writer commits its file; rejected, nothing reaches the branch.
func TestProposedMemoryWaitsForTheCoordinator(t *testing.T) {
	b, app, coord, box, pr := startMemory(t)
	th := kit.StartThread(t, app, pr.Id, "start: propose")
	kit.WaitFinished(t, app, th.Id, 1)
	var ids []string
	for _, r := range mcpResult(t, box, "memory_propose") {
		var p struct {
			ID     string `json:"id"`
			Status string `json:"status"`
			Pull   int    `json:"pull_request"`
		}
		if json.Unmarshal([]byte(r), &p) != nil || p.Status != "proposed" || p.Pull != 0 {
			t.Fatalf("the proposal: %s", r)
		}
		ids = append(ids, p.ID)
	}
	if len(ids) != 2 {
		t.Fatalf("%d proposals", len(ids))
	}
	coord.SetScenario(`{"rules":[
 {"match":["chat.message","review"],"steps":[
   {"mcp":"memory_review","args":{"id":"` + ids[0] + `","action":"accept"}},
   {"mcp":"memory_review","args":{"id":"` + ids[1] + `","action":"reject"}},
   {"mcp":"post_message","args":{"text":"reviewed"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "review"}})
	kit.ChatSays(t, app, pr.Id, "reviewed")
	memoryFile(t, b, "acme/web", "Refunds over 100 EUR need a second look.")
	for _, p := range b.GitHub.Tree("acme/web", "zeus/integration", ".zeus/memory/") {
		if body, _ := b.GitHub.File("acme/web", "zeus/integration", p); strings.Contains(body, "instant") {
			t.Fatalf("the rejected proposal is on the branch: %s", p)
		}
	}
	b.GitHub.API.Mu.Lock()
	defer b.GitHub.API.Mu.Unlock()
	for _, f := range b.GitHub.API.ByID {
		if strings.HasPrefix(f.Head, "memory/") {
			t.Fatalf("a proposal opened a pull request: %+v", f)
		}
	}
}
