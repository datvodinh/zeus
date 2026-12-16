package onhost

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// single-writer: the broker writes a project's repository only for the computer that holds the project. That
// computer commits the project's state; another computer of yours, speaking for itself, is refused a commit, a
// branch, a pull request, a merge and a permit to push, and the repository stays as the project's computer left it.
func TestWritesOnlyFromTheProjectsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	_, app := b.Owner()
	app.Subscribe("fleet")
	b.StartCoordinator(`{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}`)
	on := machine(t, app, stack.CoordinatorName)
	repo := stack.NewRepository("writes")
	app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Writes", Repository: repo, MakeRepository: true, CoordinatorMachine: on.Id}})
	stack.Eventually(t, 15*time.Second, "the policy file the project's computer committed", func() bool {
		_, ok := b.GitHub.File(repo, "zeus/integration", ".zeus/policy.yaml")
		return ok
	})
	head := b.GitHub.Head(repo, "zeus/integration", "%H")

	rogue := b.Pair(app, stack.MachineOpts{Name: "rogue", Role: "code"})
	rogueID := machine(t, app, "rogue").Id
	rogue.Proc.Stop()
	raw := rogue.Raw(b)
	change := []map[string]any{{"path": ".zeus/memory/rogue.md", "body": []byte("Written by another computer.\n")}}
	pull := map[string]any{"Title": "Rogue", "Head": "rogue", "Base": "main"}
	for _, q := range []struct {
		what string
		body []byte
	}{
		{"a commit", raw.Question("github.repo.commit", "", false, repo, "token", "zeus/integration", "Rogue", change)},
		{"a branch", raw.Question("github.repo.branch", "", false, strings.ToUpper(repo), "token", "rogue")},
		{"a pull request", raw.Question("github.repo.open", "", false, repo, "token", pull)},
		{"a merge", raw.Question("github.repo.merge", "", false, repo, "token", 1, "")},
		{"a permit to push", raw.Question("github.push_permit", rogueID, true, repo, []string{"refs/heads/thread/rogue"})},
	} {
		if f := raw.Control(q.body); f.ErrorCode != "forbidden" || !strings.Contains(f.ErrorMessage, "only that computer writes") {
			t.Fatalf("%s from another computer: %q %q %s", q.what, f.ErrorCode, f.ErrorMessage, f.Body)
		}
	}
	if now := b.GitHub.Head(repo, "zeus/integration", "%H"); now != head || b.GitHub.HasBranch(repo, "rogue") {
		t.Fatalf("the repository changed: head %s (was %s), branches %v", now, head, b.GitHub.Repos())
	}
	if _, ok := b.GitHub.File(repo, "zeus/integration", ".zeus/memory/rogue.md"); ok {
		t.Fatal("another computer's commit is on the integration branch")
	}
}
