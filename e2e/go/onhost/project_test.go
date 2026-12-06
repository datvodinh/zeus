package onhost

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// With -records-on-host, a new project's records are kept on the computer chosen for its coordinator (ADR 0007):
// the broker passes the app's requests there, passes that computer's coordinator turn back and forth, and passes
// the chat's events to the app. Nothing of the conversation is in the broker's database.
func TestAProjectLivesOnItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	owner, app := b.Owner()
	b.StartCoordinator(coordStreaming)
	var machine string
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == stack.CoordinatorName {
			machine = m.Id
		}
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Launch", CoordinatorMachine: machine}}).GetProject().GetProject()
	if pr.GetId() == "" || pr.CoordinatorMachine != machine {
		t.Fatalf("the new project: %v", pr)
	}
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Plan the launch"}})
	app.Wait(chat, 60*time.Second, "coordinator idle", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
	})
	const reply = "Here is the plan: ship the site on Monday, then send the email on Tuesday, then watch the numbers all week."
	if !slices.Contains(app.Text(chat), reply) {
		t.Fatalf("the reply in the chat: %q", app.Text(chat))
	}

	// The project is in the list, and an app that opens later reads the whole chat.
	var listed bool
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		listed = listed || p.Id == pr.Id
	}
	if !listed {
		t.Fatal("the project is missing from the list")
	}
	later := owner.Open()
	later.Subscribe(chat)
	if got := later.Text(chat); !slices.Contains(got, "Plan the launch") || !slices.Contains(got, reply) {
		t.Fatalf("the chat read again from the start: %q", got)
	}

	// Where the records are: on the computer, and not in the broker's database.
	schema := b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_schema LIKE 'records\_%' AND table_name = 'projects'`)
	if len(schema) != 1 {
		t.Fatalf("one computer keeps records: %v", schema)
	}
	theirs := b.Strings(`SELECT count(*)::text FROM `+schema[0]+`.events WHERE stream = $1`, chat)
	ours := b.Strings(`SELECT (SELECT count(*) FROM public.events WHERE stream = $1)::text || ' ' || (SELECT count(*) FROM public.projects WHERE id = $2)::text || ' ' || (SELECT count(*) FROM public.wakes)::text`, chat, pr.Id)
	if theirs[0] == "0" || ours[0] != "0 0 0" {
		t.Fatalf("the chat's events: %s on the computer; in the broker (events, project, wakes): %s", theirs[0], ours[0])
	}
}

// The computer that holds a project is turned off: the project stays in the list, marked away, with its row as
// that computer last sent it, and a message for it is refused with the reason. When the computer is back the
// project is ready again and its chat is all there.
func TestAProjectWhoseComputerIsOff(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	owner, app := b.Owner()
	app.Subscribe("projects")
	host := b.StartCoordinator(coordStreaming)
	var machine string
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == stack.CoordinatorName {
			machine = m.Id
		}
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Launch", CoordinatorMachine: machine}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Plan the launch"}})
	app.Wait(chat, 60*time.Second, "coordinator idle", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
	})
	listed := func() *pb.Project {
		for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
			if p.Id == pr.Id {
				return p
			}
		}
		return nil
	}
	stack.Eventually(t, 20*time.Second, "the project's row with its last message", func() bool {
		p := listed()
		return p != nil && p.CoordinatorState == "ready" && p.GetLastMessage().GetAtMs() > 0
	})

	// What the broker stores of the row has none of the words said in the project.
	for _, words := range []string{"Plan the launch", "Here is the plan"} {
		if n := b.Strings(`SELECT count(*)::text FROM project_homes WHERE position(convert_to($1, 'UTF8') in project) > 0`, words); n[0] != "0" {
			t.Fatalf("%q is in the row the broker stores", words)
		}
	}

	host.Proc.Stop()
	app.Wait("projects", 20*time.Second, "the project is away", func(ev *pb.StreamEvent) bool {
		p := ev.GetProjectChanged().GetProject()
		return p != nil && p.Id == pr.Id && p.CoordinatorState == "away"
	})
	if p := listed(); p == nil || p.CoordinatorState != "away" || p.Name != "Launch" || p.GetLastMessage().GetAtMs() == 0 {
		t.Fatalf("the project while its computer is off: %v", p)
	}
	if _, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Still there?"}}); err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatalf("a message while the computer is off: %v", err)
	}

	host.Run()
	stack.Eventually(t, 30*time.Second, "the project is ready again", func() bool {
		p := listed()
		return p != nil && p.CoordinatorState == "ready"
	})
	// The computer sends the row again when it is back, so an app that only follows the list sees it too.
	stack.Eventually(t, 20*time.Second, "the row sent again", func() bool {
		evs := app.Events("projects")
		last := evs[len(evs)-1].GetProjectChanged().GetProject()
		return last != nil && last.Id == pr.Id && last.CoordinatorState == "ready"
	})
	later := owner.Open()
	later.Subscribe(chat)
	if got := later.Text(chat); !slices.Contains(got, "Plan the launch") {
		t.Fatalf("the chat once the computer is back: %q", got)
	}
}
