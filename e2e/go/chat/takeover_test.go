package chat

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A project's computer stays away and its standby takes the project over (ADR 0007): the standby opens its copy, the
// project's row says it runs there until the first computer is back, the chat has what was said and answers from the
// standby. When the first computer is back it sets its old rows aside, the project goes back to it with what
// happened meanwhile, and the standby is its standby again.
func TestTheStandbyTakesOverAndGivesBack(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s", "-standby-after=3s"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co := b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)

	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Kept", CoordinatorStandby: lm.Id}})
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	say := func(a *stack.App, text string) {
		t.Helper()
		stack.Eventually(t, 60*time.Second, "send "+text, func() bool {
			_, err := a.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: text}})
			return err == nil
		})
	}
	say(app, "First")
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	// The copy the standby will open has the first exchange: the same mark twice is a project at rest.
	last := ""
	stack.Eventually(t, 60*time.Second, "the standby's copy is current", func() bool {
		now := copyMark(linux, pr.Id)
		settled := now != "" && now == last
		last = now
		return settled
	})

	co.Proc.Stop()
	waitRow(t, app, pr.Id, "the project runs on its standby", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.StandbyFor == cm.Id && p.CoordinatorState == "standby" && p.CoordinatorStandby == ""
	})
	if held := machineNamed(t, app, "linux-1").HostedProjects; !slices.Contains(held, pr.Id) {
		t.Fatalf("the standby lists the project it runs: %v", held)
	}
	if copyMark(linux, pr.Id) != "" {
		t.Fatal("the copy is used up once it is opened")
	}
	there := owner.Open()
	there.Subscribe(chat)
	stack.Eventually(t, 30*time.Second, "the chat on the standby has what was said", func() bool {
		got := there.Text(chat)
		return slices.Contains(got, "First") && slices.Contains(got, "Hello from the coordinator computer.")
	})
	say(there, "Second")
	answered(t, there, pr.Id, "Hello from linux-1.")

	co.Run()
	waitRow(t, app, pr.Id, "the project is back on its computer", func(p *pb.Project) bool {
		return p.CoordinatorMachine == cm.Id && p.StandbyFor == "" && p.CoordinatorStandby == lm.Id && p.CoordinatorState == "ready"
	})
	stack.Eventually(t, 60*time.Second, "its records are back too", func() bool {
		return slices.Contains(machineNamed(t, app, stack.CoordinatorName).HostedProjects, pr.Id) &&
			b.Strings(`SELECT machine_id FROM public.project_homes WHERE project_id = $1`, pr.Id)[0] == cm.Id
	})
	if _, err := os.Stat(filepath.Join(co.State, "project", "copies", "objects", pr.Id+".aside")); err != nil {
		t.Fatalf("the rows the first computer had are set aside: %v", err)
	}
	back := owner.Open()
	back.Subscribe(chat)
	stack.Eventually(t, 30*time.Second, "the chat has what happened on the standby", func() bool {
		got := back.Text(chat)
		return slices.Contains(got, "First") && slices.Contains(got, "Second") && slices.Contains(got, "Hello from linux-1.")
	})
	say(back, "Third")
	stack.Eventually(t, 60*time.Second, "the first computer answers again", func() bool {
		return strings.Contains(co.Calls(), "Third")
	})
	if strings.Contains(linux.Calls(), "Third") {
		t.Fatal("the standby still answers")
	}
	stack.Eventually(t, 60*time.Second, "the standby keeps a copy again", func() bool { return copyMark(linux, pr.Id) != "" })
}
