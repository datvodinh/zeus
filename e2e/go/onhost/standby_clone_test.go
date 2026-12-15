package onhost

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project's standby keeps the project's clone beside its copy, with the project's own credential, so a project
// it takes over has its repository and its .zeus/ before its first turn there. Each copy it keeps fetches again.
func TestStandbyHasTheRepository(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s"}})
	_, app := b.Owner()
	app.Subscribe("fleet", "projects")
	b.StartCoordinator(echoCoord)
	standby := b.Pair(app, stack.MachineOpts{Name: "second", Role: "coordinator", Scenario: echoCoord})
	machines := map[string]string{}
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		machines[mc.Name] = mc.Id
	}
	repo := stack.NewRepository("standby")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{
		Repository: repo, MakeRepository: true, Name: "Standby", CoordinatorMachine: machines[stack.CoordinatorName],
	}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: pr.Name, CoordinatorStandby: machines["second"]}})

	clone := filepath.Join(standby.State, "project", "repos", pr.Id)
	git := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", clone}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, _ := cmd.Output()
		return string(out)
	}
	stack.Eventually(t, 90*time.Second, "the standby's clone", func() bool {
		return git("log", "--format=%s", "origin/main") == b.GitHub.Log(repo, "main")
	})
	cfg, err := os.ReadFile(filepath.Join(clone, ".git", "config"))
	if err != nil || strings.Contains(strings.ToLower(string(cfg)), "authorization") {
		t.Fatalf("the standby's clone keeps a credential (%v):\n%s", err, cfg)
	}

	// The project changes, the standby keeps a new copy, and the clone fetches what reached GitHub meanwhile.
	b.GitHub.Commit(repo, "Later")
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "a change to copy"}})
	stack.Eventually(t, 90*time.Second, "the standby's fetch", func() bool {
		return strings.HasPrefix(git("log", "--format=%s", "origin/main"), "Later\n")
	})
}
