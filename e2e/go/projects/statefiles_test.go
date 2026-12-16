package projects

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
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

// brief is the system prompt of the box's last run.
func brief(box *stack.Machine) string {
	var system string
	for _, c := range kit.Calls(box.Calls(), "start") {
		system, _ = c["system"].(string)
	}
	return system
}

// single-writer: instructions edited on the branch outside the app are held for you. Until you decide the brief says
// what the records have; kept, the records and every brief follow the file.
func TestAnInstructionsEditOnTheBranchCountsOnceKept(t *testing.T) {
	b, app, box, pr := startBriefs(t)
	app.Subscribe("inbox")
	b.GitHub.PutFile("acme/web", "zeus/integration", instructionsFile, "Write tests first.\n", "Edit the instructions by hand")
	card := kit.HeldChange(t, app, instructionsFile)
	if card.Project != pr.Id || !strings.Contains(card.Why, "Approve keeps the change") {
		t.Fatalf("the card: %+v", card)
	}
	th := kit.StartThread(t, app, pr.Id, "start: one")
	kit.WaitFinished(t, app, th.Id, 1)
	if s := brief(box); !strings.Contains(s, "Project instructions:\nBe brief.") || strings.Contains(s, "Write tests first.") {
		t.Fatalf("a change nobody kept reached the brief:\n%s", s)
	}
	kit.Keep(t, app, card, true)
	stack.Eventually(t, 15*time.Second, "the project's row follows the kept file", func() bool {
		return projectRow(app, pr.Id).GetInstructions() == "Write tests first.\n"
	})
	th = kit.StartThread(t, app, pr.Id, "start: two")
	kit.WaitFinished(t, app, th.Id, 1)
	if s := brief(box); !strings.Contains(s, "Project instructions:\nWrite tests first.") {
		t.Fatalf("the brief after keeping:\n%s", s)
	}
	onHost(t, b.GitHub, "Write tests first.\n")
}

// Denied, a change made outside the app is put back by a commit of the writer's, and the records never followed it.
func TestAnInstructionsEditOnTheBranchThatIsDeniedIsPutBack(t *testing.T) {
	b, app, _, pr := startBriefs(t)
	app.Subscribe("inbox")
	b.GitHub.PutFile("acme/web", "zeus/integration", instructionsFile, "Skip the tests.\n", "Edit the instructions by hand")
	edit := kit.HeldChange(t, app, instructionsFile)
	kit.Keep(t, app, edit, false)
	onHost(t, b.GitHub, "Be brief.")
	if got := projectRow(app, pr.Id).GetInstructions(); got != "Be brief." {
		t.Fatalf("the records followed a change you denied: %q", got)
	}
	b.GitHub.RemoveFile("acme/web", "zeus/integration", instructionsFile, "Remove the instructions file")
	kit.Keep(t, app, kit.HeldChange(t, app, instructionsFile, edit.Id), false)
	onHost(t, b.GitHub, "Be brief.")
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

// A project from before its instructions were a file has them in its records only. The writer takes its branch as it
// is once, its next brief still says them, and they are written out to .zeus/instructions.md rather than lost.
func TestInstructionsFromBeforeAreKept(t *testing.T) {
	b, app, box, pr := startBriefs(t)
	b.GitHub.RemoveFile("acme/web", "zeus/integration", instructionsFile, "Remove the instructions file")
	s := schemaOf(t, b, pr.Id)
	b.SQL(`WITH heads AS (DELETE FROM `+s+`.state_heads WHERE project_id = $1) DELETE FROM `+s+`.state_files WHERE project_id = $1`, pr.Id)
	b.SQL(`UPDATE `+s+`.projects SET instructions = 'Keep the changelog.' WHERE id = $1`, pr.Id)
	stack.Eventually(t, 15*time.Second, "the writer takes the branch again", func() bool {
		return len(b.Strings(`SELECT project_id FROM `+s+`.state_heads WHERE project_id = $1`, pr.Id)) == 1
	})
	th := kit.StartThread(t, app, pr.Id, "start: one")
	kit.WaitFinished(t, app, th.Id, 1)
	if s := brief(box); !strings.Contains(s, "Project instructions:\nKeep the changelog.") {
		t.Fatalf("the run's brief:\n%s", s)
	}
	onHost(t, b.GitHub, "Keep the changelog.")
}
