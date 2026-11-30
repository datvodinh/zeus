package chat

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
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Launch", CoordinatorMachine: machine}}).GetProject().GetProject()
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
