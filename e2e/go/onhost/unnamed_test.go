package onhost

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// You make a project and name no computer: it starts on the computer its coordinator would take, so the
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
