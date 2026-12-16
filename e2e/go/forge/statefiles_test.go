package forge

import (
	"encoding/json"
	"strings"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const stateFilesCoord = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["chat.message","what does it change"],"steps":[{"mcp":"pull_request_files","args":{"number":1}},
   {"mcp":"post_message","args":{"text":"files: {{last.note}}"}}]},
 {"match":["chat.message","merge it"],"steps":[{"mcp":"merge_pull_request","args":{"number":1}},
   {"mcp":"post_message","args":{"text":"merged: ok={{last.ok}} {{last.error}}"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// stateFilesWorker commits a line of code and a memory file of its own on one branch and opens a pull request.
const stateFilesWorker = `{"rules":[
 {"match":["start: notes"],"steps":[
   {"tool":"Bash","input":{"command":"printf 'notes\\n' >> README.md && mkdir -p .zeus/memory && printf '# Notes\\nDeploy on Fridays.\\n' > .zeus/memory/notes.md && git add -A && git -c user.name=w -c user.email=w@example.com commit -qm Notes && git push -q origin HEAD:notes && echo pushed","description":"Commit and push"}},
   {"mcp":"open_pull_request","args":{"title":"Notes","head":"notes"}},{"text":"opened"}]}
]}`

// single-writer: merges carry code only. pull_request_files shows the coordinator what a thread's pull request
// changes, with the project's own files marked, and its merge of one that touches .zeus/ is refused with what to do
// instead: the integration branch gets neither the code nor the memory file.
func TestMergeRefusesStateFiles(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s", "BROKER_PULL_IDLE=1h"}})
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	c := b.StartCoordinator(stateFilesCoord)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: stateFilesWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})
	s := &integrationStack{b: b, app: app, pr: pr}
	s.thread(t, "start: notes")

	if got := s.say(t, "what does it change", "files:"); !strings.Contains(got, "propose") {
		t.Fatalf("pull_request_files said nothing of .zeus/: %s", got)
	}
	marked := map[string]bool{}
	for _, call := range kit.Calls(c.Calls(), "mcp") {
		if call["tool"] != "pull_request_files" {
			continue
		}
		var out struct {
			Files []struct {
				Path  string `json:"path"`
				State bool   `json:"project_state"`
			} `json:"files"`
		}
		_ = json.Unmarshal([]byte(call["result"].(string)), &out)
		for _, f := range out.Files {
			marked[f.Path] = f.State
		}
	}
	if len(marked) != 2 || marked["README.md"] || !marked[".zeus/memory/notes.md"] {
		t.Fatalf("pull_request_files: %v", marked)
	}

	got := s.say(t, "merge it", "merged:")
	if !strings.HasPrefix(got, "merged: ok=false") || !strings.Contains(got, ".zeus/memory/notes.md") || !strings.Contains(got, "memory_propose") {
		t.Fatalf("the coordinator's merge: %s", got)
	}
	if _, ok := b.GitHub.File("acme/web", "zeus/integration", ".zeus/memory/notes.md"); ok {
		t.Fatal("the memory file reached the integration branch")
	}
	if readme := b.GitHub.Show("acme/web", "zeus/integration", "README.md"); strings.Contains(readme, "notes") {
		t.Fatalf("the pull request merged:\n%s", readme)
	}
}
