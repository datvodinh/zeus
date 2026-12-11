package onhost

import (
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Before a broker drops its project tables, the release before it carries every project the broker still holds to
// a computer: one made before any computer, one whose computer was removed, and an archived one. Then the broker's
// project tables are empty and each project answers from the computer, its chat as it was.
func TestEveryHeldProjectIsCarried(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	br, app := b.Owner()
	app.Subscribe("fleet", "projects")
	create := func(name, machine string) *pb.Project {
		return app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{
			Repository: stack.NewRepository("project"), MakeRepository: true, Name: name, CoordinatorMachine: machine,
		}}).GetProject().GetProject()
	}
	early := create("Early", "")
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: early.Id, Text: "Written before any computer"}})

	b.Pair(app, stack.MachineOpts{Name: "old-box", Role: "coordinator", Scenario: coordBasic})
	old := machine(t, app, "old-box").Id
	gone := create("Gone", old)
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: old, Decision: "revoke"}})

	b.StartCoordinator(coordBasic)
	host := machine(t, app, stack.CoordinatorName).Id
	archived := create("Archived", host)
	yes := true
	app.Do(&pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: archived.Id, Archived: &yes}})
	if held := b.Strings(`SELECT count(*)::text FROM public.projects`); held[0] != "3" {
		t.Fatalf("projects the broker holds before the release that carries them: %s", held[0])
	}

	b.RestartWith("-records-on-host")
	stack.Eventually(t, 120*time.Second, "the broker holds no project", func() bool {
		return b.Strings(`SELECT count(*)::text FROM public.projects`)[0] == "0"
	})
	app = br.Open()
	for _, pr := range []*pb.Project{early, gone, archived} {
		if home := b.Strings(`SELECT machine_id FROM project_homes WHERE project_id = $1`, pr.Id); len(home) != 1 || home[0] != host {
			t.Fatalf("%s is on %v, want %s", pr.Name, home, host)
		}
	}
	after := app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects()
	ids := func(ps []*pb.Project) []string {
		var out []string
		for _, p := range ps {
			if p.CoordinatorMachine == host {
				out = append(out, p.Id)
			}
		}
		return out
	}
	if got := ids(after); !slices.Contains(got, early.Id) || !slices.Contains(got, gone.Id) {
		t.Fatalf("the projects on %s: %v, want %s and %s", host, got, early.Id, gone.Id)
	}
	old2 := app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{Archived: true}}).GetProjects().GetProjects()
	if !slices.Contains(ids(old2), archived.Id) {
		t.Fatalf("the archived list: %v, want %s on %s", old2, archived.Id, host)
	}
	chat := "chat:" + early.Id
	app.Subscribe(chat)
	app.Wait(chat, 30*time.Second, "the message written before the move", func(ev *pb.StreamEvent) bool {
		return ev.GetChatMessage().GetText() == "Written before any computer"
	})
}
