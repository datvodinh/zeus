package onhost

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const echoCoord = `{"rules":[
 {"match":["chat.message"],"steps":[{"mcp":"post_message","args":{"text":"Heard: {{env.text}}"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// The computer that runs a project's coordinator keeps a clone of the project's one repository (ADR 0009): made at
// its first turn and fetched at each one after, with a token the broker's GitHub App mints for that repository
// alone. The token reaches git as a header in its environment: the clone's config has none of it. When the project
// moves to another computer, the clone is made there at its next turn. The same whether the project is held on its
// computer or by the broker.
func TestCloneFollowsTheCoordinator(t *testing.T) {
	t.Run("on its computer", func(t *testing.T) { cloneFollows(t, true) })
	t.Run("held by the broker", func(t *testing.T) { cloneFollows(t, false) })
}

func cloneFollows(t *testing.T, onHost bool) {
	b := stack.StartBroker(t, stack.Options{Args: []string{fmt.Sprintf("-records-on-host=%t", onHost)}})
	_, app := b.Owner()
	app.Subscribe("fleet")
	co := b.StartCoordinator(echoCoord)
	other := b.Pair(app, stack.MachineOpts{Name: "second", Role: "coordinator", Scenario: echoCoord})
	machines := map[string]string{}
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		machines[mc.Name] = mc.Id
	}
	on := machines[stack.CoordinatorName]
	repo := stack.NewRepository("clone")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: repo, MakeRepository: true, Name: "Clone", CoordinatorMachine: on}}).GetProject().GetProject()
	if pr.Repository != repo {
		t.Fatalf("the project's repository is %q, not %q", pr.Repository, repo)
	}
	app.Subscribe("chat:" + pr.Id)

	clone := filepath.Join(co.State, "project", "repos", pr.Id)
	origin := func(dir string) string {
		cmd := exec.Command("git", "-C", dir, "log", "--format=%s", "origin/main")
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, _ := cmd.Output()
		return string(out)
	}
	say := func(text string) {
		t.Helper()
		stack.Eventually(t, 60*time.Second, "send "+text, func() bool {
			_, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: text}})
			return err == nil
		})
		kit.ChatSays(t, app, pr.Id, "Heard: "+text)
	}

	say("first")
	stack.Eventually(t, 60*time.Second, "the clone", func() bool { return origin(clone) == b.GitHub.Log(repo, "main") })
	cfg, err := os.ReadFile(filepath.Join(clone, ".git", "config"))
	if err != nil || strings.Contains(strings.ToLower(string(cfg)), "authorization") || strings.Contains(string(cfg), "ghs_") {
		t.Fatalf("the clone's config holds a credential (%v):\n%s", err, cfg)
	}

	// A change on GitHub reaches the clone at the next turn.
	b.GitHub.Commit(repo, "Second")
	say("second")
	stack.Eventually(t, 60*time.Second, "the fetch", func() bool { return strings.HasPrefix(origin(clone), "Second\n") })

	// The project moves to the other computer, and its next turn makes the clone there.
	upd := &pb.ProjectUpdate{Id: pr.Id, Name: pr.Name, Env: pr.Env, SessionVisibility: pr.SessionVisibility, CoordinatorMachine: machines["second"]}
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: upd})
	if onHost {
		stack.Eventually(t, 90*time.Second, "the project on the other computer", func() bool {
			at := b.Strings(`SELECT machine_id FROM project_homes WHERE project_id = $1`, pr.Id)
			return len(at) == 1 && at[0] == machines["second"]
		})
	}
	say("third")
	moved := filepath.Join(other.State, "project", "repos", pr.Id)
	stack.Eventually(t, 60*time.Second, "the clone on the other computer", func() bool { return strings.HasPrefix(origin(moved), "Second\n") })
}
