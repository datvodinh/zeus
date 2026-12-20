package forge

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A computer paired as it is installed, with no -repo, still gives a thread in the project's repository a worktree
// of it: the daemon clones the repository with the run's credential, the thread starts from the integration branch,
// and its pull request carries its change into it.
func TestAComputerWithNoCheckoutClonesTheProjectsRepository(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(integrationCoord)
	worker := strings.NewReplacer("CHANGE_ONE", change("one"), "CHANGE_TWO", change("two"), "CHANGE_MAIN", change("main")).Replace(integrationWorker)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker})

	th := kit.StartThread(t, app, pr.Id, "start: one")
	kit.WaitFinished(t, app, th.Id, 1)
	p := b.GitHub.API.ByID["acme/web#1"]
	if p == nil || p.Base != "zeus/integration" || p.Head != "thread/"+th.Id {
		t.Fatalf("the thread's pull request: %+v", p)
	}
	if log := lines(b.GitHub.Log("acme/web", "thread/"+th.Id)); len(log) < 2 || log[0] != "one" || !slices.Contains(log, "first") {
		t.Fatalf("the thread's branch is not the repository's history with its change on top:\n%s", strings.Join(log, "\n"))
	}
}
