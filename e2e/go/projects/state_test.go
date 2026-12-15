package projects

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const instructionsFile = ".zeus/instructions.md"

func startState(t *testing.T) (*stack.Broker, *stack.App, *pb.Project) {
	t.Helper()
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	_, app := b.Owner()
	pr := app.Do(create(&pb.ProjectCreate{Name: "Web", Repository: "acme/web", Instructions: "Be brief."})).GetProject().GetProject()
	// The project's policy file is its first state commit, written from Settings; the tests count from after it.
	stack.Eventually(t, 15*time.Second, "the policy file on the integration branch", func() bool {
		_, ok := b.GitHub.File("acme/web", "zeus/integration", ".zeus/policy.yaml")
		return ok && projectRow(app, pr.Id).GetStateUnpushed() == 0
	})
	return b, app, pr
}

func setInstructions(app *stack.App, pr *pb.Project, text string) error {
	_, err := app.Try(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{
		Id: pr.Id, Name: pr.Name, Instructions: text, Repos: pr.Repos, Machines: pr.Machines,
	}})
	return err
}

func projectRow(app *stack.App, id string) *pb.Project {
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id == id {
			return p
		}
	}
	return nil
}

// onHost waits for the file on the project's integration branch to say want.
func onHost(t *testing.T, gh *codehost.Host, want string) {
	t.Helper()
	stack.Eventually(t, 15*time.Second, "the instructions on the integration branch", func() bool {
		got, ok := gh.File("acme/web", "zeus/integration", instructionsFile)
		return ok && got == want
	})
}

// The project's state is files in its repository: its instructions are .zeus/instructions.md, committed
// to the integration branch by the broker's GitHub App and pushed, never to the default branch. Each change is a
// commit; nothing waits once it is on the git host.
func TestStateIsCommittedAndPushed(t *testing.T) {
	b, app, pr := startState(t)
	onHost(t, b.GitHub, "Be brief.")
	if author := b.GitHub.Head("acme/web", "zeus/integration", "%an"); author != codehost.Bot || !strings.Contains(b.GitHub.Log("acme/web", "zeus/integration"), "Update the project's instructions") {
		t.Fatalf("the state commits, by %q:\n%s", author, b.GitHub.Log("acme/web", "zeus/integration"))
	}
	if _, ok := b.GitHub.File("acme/web", "main", instructionsFile); ok {
		t.Fatal("state reached the default branch")
	}
	if err := setInstructions(app, pr, "Be brief. Answer in English."); err != nil {
		t.Fatal(err)
	}
	onHost(t, b.GitHub, "Be brief. Answer in English.")
	if n := strings.Count(b.GitHub.Log("acme/web", "zeus/integration"), "Update the project's instructions"); n != 2 {
		t.Fatalf("%d state commits, want 2:\n%s", n, b.GitHub.Log("acme/web", "zeus/integration"))
	}
	stack.Eventually(t, 5*time.Second, "nothing left to push", func() bool { return projectRow(app, pr.Id).GetStateUnpushed() == 0 })
}

// State is committed to git, so a change that holds a secret is refused with secret_in_state and nothing is
// committed or kept.
func TestStateCommitRefusesASecret(t *testing.T) {
	b, app, pr := startState(t)
	onHost(t, b.GitHub, "Be brief.")
	before := b.GitHub.Log("acme/web", "zeus/integration")
	err := setInstructions(app, pr, "Deploy with ghp_abcdefghijklmnopqrstuvwxyz0123")
	if err == nil || !strings.HasPrefix(err.Error(), "secret_in_state") {
		t.Fatalf("a secret in the instructions: %v", err)
	}
	time.Sleep(2 * time.Second)
	if after := b.GitHub.Log("acme/web", "zeus/integration"); after != before {
		t.Fatalf("something was committed:\n%s", after)
	}
	if p := projectRow(app, pr.Id); p.Instructions != "Be brief." || p.StateUnpushed != 0 {
		t.Fatalf("the project after the refusal: %q, %d unpushed", p.Instructions, p.StateUnpushed)
	}
}

// While the git host cannot be reached a change is kept and counted on the project as not pushed; when the host is
// back it is committed and pushed by itself, and the count goes back to zero.
func TestStateWaitsForTheHost(t *testing.T) {
	b, app, pr := startState(t)
	onHost(t, b.GitHub, "Be brief.")
	b.GitHub.Away.Store(true)
	if err := setInstructions(app, pr, "Ship on Fridays."); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 5*time.Second, "the change counted as not pushed", func() bool { return projectRow(app, pr.Id).GetStateUnpushed() == 1 })
	time.Sleep(3 * time.Second)
	if got, _ := b.GitHub.File("acme/web", "zeus/integration", instructionsFile); got != "Be brief." {
		t.Fatalf("pushed while the host was away: %q", got)
	}
	if p := projectRow(app, pr.Id); p.StateUnpushed != 1 || p.Instructions != "Ship on Fridays." {
		t.Fatalf("while away: %q, %d unpushed", p.Instructions, p.StateUnpushed)
	}
	app.Subscribe("projects")
	b.GitHub.Away.Store(false)
	onHost(t, b.GitHub, "Ship on Fridays.")
	stack.Eventually(t, 5*time.Second, "nothing left to push", func() bool { return projectRow(app, pr.Id).GetStateUnpushed() == 0 })
	// The apps hear it: the project's row goes out again with nothing waiting.
	stack.Eventually(t, 5*time.Second, "the row with nothing waiting on the projects stream", func() bool {
		for _, ev := range slices.Backward(app.Events("projects")) {
			if c := ev.GetProjectChanged(); c != nil && c.Project.Id == pr.Id {
				return c.Project.StateUnpushed == 0 && c.Project.Instructions == "Ship on Fridays."
			}
		}
		return false
	})
}
