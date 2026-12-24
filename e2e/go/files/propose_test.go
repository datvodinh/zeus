package files

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const proposeCoord = `{"rules":[
 {"match":["thread.idle"],"steps":[
   {"mcp":"files_review","args":{"ids":"{{env.file_proposals}}","action":"accept"}}]},
 {"match":["write the sketch v2"],"steps":[
   {"mcp":"files_write","args":{"path":"notes/sketch.md","text":"# Sketch v2\n"}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// proposeWorker proposes a note from its worktree; then, on a branch the project's note moved on from, proposes an
// edit, is refused, rebases and proposes it again.
const proposeWorker = `{"rules":[
 {"match":["start: edit"],"steps":[
   {"tool":"Bash","input":{"command":"git fetch -q origin zeus/integration && git checkout -q -B edit origin/zeus/integration && echo ready","description":"Branch"}},
   {"mcp":"message_coordinator","args":{"text":"write the sketch v2"}},
   {"tool":"Bash","input":{"command":"for i in $(seq 1 150); do git fetch -q origin zeus/integration && git show origin/zeus/integration:.zeus/files/notes/sketch.md | grep -q v2 && break; sleep 0.2; done; printf '# Sketch notes, edited\n' > .zeus/files/notes/sketch.md","description":"Edit"}},
   {"mcp":"file_propose","args":{"path":"notes/sketch.md"}},
   {"tool":"Bash","input":{"command":"git checkout -q -- .zeus && git rebase -q origin/zeus/integration && printf '# Sketch v2, edited\n' > .zeus/files/notes/sketch.md","description":"Rebase"}},
   {"mcp":"file_propose","args":{"path":"notes/sketch.md"}},{"text":"edited"}]},
 {"match":["start: write"],"steps":[
   {"tool":"Bash","input":{"command":"test -n \"$PROJECT_FILES\" && git fetch -q origin zeus/integration && git checkout -q -B write origin/zeus/integration && mkdir -p .zeus/files/notes && printf '# Sketch notes\n' > .zeus/files/notes/sketch.md && echo written","description":"Write"}},
   {"mcp":"file_propose","args":{"path":"notes/sketch.md"}},{"text":"written"}]}
]}`

// A run in a worktree proposes a document from it even with a synced folder beside it. The proposal is made from the
// version its branch started from: once the project's file moved on it is refused with what to do, and proposed
// again after a rebase, the coordinator accepts it onto the integration branch (single-writer).
func TestFileProposeFromTheWorktree(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Site"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	c := b.StartCoordinator(proposeCoord)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: proposeWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})
	note := func() string {
		body, _ := b.GitHub.File("acme/web", "zeus/integration", ".zeus/files/notes/sketch.md")
		return body
	}

	kit.StartThread(t, app, pr.Id, "start: write")
	stack.Eventually(t, 60*time.Second, "the accepted note on the integration branch", func() bool { return note() == "# Sketch notes\n" })
	kit.StartThread(t, app, pr.Id, "start: edit")
	stack.Eventually(t, 90*time.Second, "the rebased edit on the integration branch", func() bool { return note() == "# Sketch v2, edited\n" })

	var proposals []map[string]any
	for _, call := range kit.Calls(m.Calls(), "mcp") {
		if call["tool"] == "file_propose" {
			proposals = append(proposals, call)
		}
	}
	if len(proposals) != 3 || proposals[0]["is_error"] == true || proposals[2]["is_error"] == true ||
		proposals[1]["is_error"] != true || !strings.Contains(proposals[1]["result"].(string), "rebase onto the integration branch") {
		t.Fatalf("file_propose calls %v", proposals)
	}
	stack.Eventually(t, 10*time.Second, "the coordinator to have accepted two", func() bool {
		accepted := 0
		for _, call := range kit.Calls(c.Calls(), "mcp") {
			if call["tool"] == "files_review" {
				accepted += strings.Count(call["result"].(string), `"status":"accepted"`)
			}
		}
		return accepted == 2
	})
}
