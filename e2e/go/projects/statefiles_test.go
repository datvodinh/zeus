package projects

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const briefCoord = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const briefWorker = `{"rules":[{"match":["start:"],"steps":[{"text":"Fixed the total; it rounds once, at the end."}]}]}`

// startBriefs is a project in acme/web with a coordinator and a worker that answers every thread in one line.
func startBriefs(t *testing.T) (*stack.Broker, *stack.App, *stack.Machine, *pb.Project) {
	t.Helper()
	b, app, pr := startState(t)
	app.Subscribe("chat:"+pr.Id, "fleet")
	b.StartCoordinator(briefCoord)
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: briefWorker, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})
	onHost(t, b.GitHub, "Be brief.")
	return b, app, box, pr
}

// Instructions edited in the repository, as a person or a pull request would, are what the next run's brief says:
// the brief reads .zeus/instructions.md at the integration branch's head, and the project's row follows it.
func TestBriefReadsInstructionsFile(t *testing.T) {
	b, app, box, pr := startBriefs(t)
	b.GitHub.PutFile("acme/web", "zeus/integration", instructionsFile, "Write tests first.\n", "Edit the instructions by hand")
	th := kit.StartThread(t, app, pr.Id, "start: one")
	kit.WaitFinished(t, app, th.Id, 1)
	var system string
	for _, c := range kit.Calls(box.Calls(), "start") {
		system, _ = c["system"].(string)
	}
	if !strings.Contains(system, "Project instructions:\nWrite tests first.") || strings.Contains(system, "Be brief.") {
		t.Fatalf("the run's brief:\n%s", system)
	}
	stack.Eventually(t, 5*time.Second, "the project's row follows the file", func() bool {
		return projectRow(app, pr.Id).GetInstructions() == "Write tests first.\n"
	})
}

// A thread that resolves leaves its summary in the repository: .zeus/threads/<id>.md, YAML front matter with the
// thread, its title and when it started and resolved, then what its last run said.
func TestResolvedThreadLeavesASummary(t *testing.T) {
	b, app, _, pr := startBriefs(t)
	th := kit.StartThread(t, app, pr.Id, "start: fix the total")
	kit.WaitFinished(t, app, th.Id, 1)
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resolve"}})
	path := ".zeus/threads/" + th.Id + ".md"
	var body string
	stack.Eventually(t, 15*time.Second, "the thread's summary on the integration branch", func() bool {
		var ok bool
		body, ok = b.GitHub.File("acme/web", "zeus/integration", path)
		return ok
	})
	head, rest, ok := strings.Cut(strings.TrimPrefix(body, "---\n"), "\n---\n")
	if !strings.HasPrefix(body, "---\n") || !ok {
		t.Fatalf("no front matter:\n%s", body)
	}
	for _, want := range []string{"thread: " + th.Id, `title: "start: fix the total"`, "started: ", "resolved: "} {
		if !strings.Contains(head, want) {
			t.Fatalf("front matter has no %q:\n%s", want, head)
		}
	}
	if strings.TrimSpace(rest) != "Fixed the total; it rounds once, at the end." {
		t.Fatalf("the summary:\n%s", rest)
	}
	if !strings.HasPrefix(b.GitHub.Head("acme/web", "zeus/integration", "%s"), "Summary of the thread start: fix the total") {
		t.Fatalf("the commit: %s", b.GitHub.Head("acme/web", "zeus/integration", "%s"))
	}
}

// A project from before its instructions were a file has them in its records only. Its next brief still says them,
// and they are written out to .zeus/instructions.md rather than lost.
func TestInstructionsFromBeforeAreKept(t *testing.T) {
	b, app, box, pr := startBriefs(t)
	b.GitHub.RemoveFile("acme/web", "zeus/integration", instructionsFile, "Remove the instructions file")
	for _, schema := range b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_name = 'projects' AND (table_schema = 'public' OR table_schema LIKE 'records\_%')`) {
		b.SQL(`UPDATE `+schema+`.projects SET instructions = 'Keep the changelog.' WHERE id = $1`, pr.Id)
	}
	th := kit.StartThread(t, app, pr.Id, "start: one")
	kit.WaitFinished(t, app, th.Id, 1)
	var system string
	for _, c := range kit.Calls(box.Calls(), "start") {
		system, _ = c["system"].(string)
	}
	if !strings.Contains(system, "Project instructions:\nKeep the changelog.") {
		t.Fatalf("the run's brief:\n%s", system)
	}
	onHost(t, b.GitHub, "Keep the changelog.")
}
