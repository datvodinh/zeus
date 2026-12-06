package onhost

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// You make a project and name no computer (ADR 0007): it starts on the computer its coordinator would take, so the
// broker holds nothing of it, not even for the time before its first message. The project says which computer that
// is, and its chat runs there.
func TestANewProjectWithNoComputerNamedStartsOnOne(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	b.StartCoordinator(coordStreaming)
	host := machine(t, app, stack.CoordinatorName)

	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Launch"}}).GetProject().GetProject()
	if pr.GetId() == "" || pr.CoordinatorMachine != host.Id {
		t.Fatalf("the new project is on the coordinator's computer %s: %v", host.Id, pr)
	}
	if ours := b.Strings(`SELECT count(*)::text FROM public.projects`); ours[0] != "0" {
		t.Fatalf("projects in the broker: %s", ours[0])
	}
	if held := machine(t, app, stack.CoordinatorName).HostedProjects; !slices.Contains(held, pr.Id) {
		t.Fatalf("the computer lists the project it holds: %v", held)
	}

	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Plan the launch"}})
	app.Wait(chat, 60*time.Second, "coordinator idle", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
	})
	ours := b.Strings(`SELECT ((SELECT count(*) FROM public.events WHERE stream = $1) + (SELECT count(*) FROM public.projects) + (SELECT count(*) FROM public.wakes))::text`, chat)
	if ours[0] != "0" {
		t.Fatalf("the project's rows in the broker after a turn: %s", ours[0])
	}
}

// A project made while none of your computers could take it is held by the broker. When a computer that can run
// its coordinator connects, the project takes it and its records go there, with no message from you: the broker
// holds a project only for want of a computer.
func TestAProjectMadeBeforeAnyComputerGoesToTheFirstOne(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("projects")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Early"}}).GetProject().GetProject()
	if pr.CoordinatorMachine != "" || pr.CoordinatorState != "no_host" {
		t.Fatalf("a project with no computer to take: %q %q", pr.CoordinatorMachine, pr.CoordinatorState)
	}
	if ours := b.Strings(`SELECT count(*)::text FROM public.projects`); ours[0] != "1" {
		t.Fatalf("projects in the broker before a computer: %s", ours[0])
	}

	b.StartCoordinator(coordStreaming)
	host := machine(t, app, stack.CoordinatorName)
	app.Wait("projects", 30*time.Second, "the project takes the computer", func(ev *pb.StreamEvent) bool {
		p := ev.GetProjectChanged().GetProject()
		return p != nil && p.Id == pr.Id && p.CoordinatorMachine == host.Id && p.CoordinatorState == "ready"
	})
	stack.Eventually(t, 60*time.Second, "the broker holds no project", func() bool {
		return b.Strings(`SELECT count(*)::text FROM public.projects`)[0] == "0" && slices.Contains(machine(t, app, stack.CoordinatorName).HostedProjects, pr.Id)
	})

	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Plan the launch"}})
	app.Wait(chat, 60*time.Second, "coordinator idle", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
	})
}
