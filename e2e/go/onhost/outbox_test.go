package onhost

import (
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// senderCoord messages the project whose id you send it, and says what the tool answered.
const senderCoord = `{"rules":[
 {"match":["chat.message","\"text\":\"p_"],"steps":[
   {"mcp":"message_project","args":{"project":"{{env.text}}","text":"Hello while you were away."}},
   {"text":"Asked, held={{last.held}}."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// readerCoord reads a message from another project and does nothing more.
const readerCoord = `{"rules":[
 {"match":["project.message"],"steps":[{"text":"Noted."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// peerTexts are the texts of the messages in a project's chat from the coordinator of the project named.
func peerTexts(app *stack.App, project, name string) []string {
	var out []string
	for _, ev := range app.Events("chat:" + project) {
		if m := ev.GetChatMessage(); m != nil && m.Author == "peer" && m.AuthorName == name {
			out = append(out, m.Text)
		}
	}
	return out
}

// T3.4: a message from one project's coordinator to a project whose computer is away is held on the sender's
// records, and the tool says so; when that computer is back the message arrives, once.
func TestAPeerMessageWaitsForAnAwayProject(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox", "projects")
	host := b.StartCoordinator(senderCoord)
	other := b.Pair(app, stack.MachineOpts{Name: "second", Role: "coordinator", Scenario: readerCoord})
	alpha := onHost(t, app, "Alpha")
	beta := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Beta", CoordinatorMachine: machine(t, app, "second").Id}}).GetProject().GetProject()
	app.Subscribe("chat:" + beta.Id)

	other.Proc.Stop()
	stack.Eventually(t, 30*time.Second, "Beta is away", func() bool { return listed(t, app, beta.Id).GetCoordinatorState() == "away" })
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: alpha.Id, Text: beta.Id}})
	stack.Eventually(t, 60*time.Second, "the tool says the message is held", func() bool {
		return slices.Contains(app.Text("chat:"+alpha.Id), "Asked, held=true.")
	})
	schema := host.RecordsSchema()
	if n := b.Strings(`SELECT count(*)::text FROM `+schema+`.project_outbox WHERE to_project = $1`, beta.Id)[0]; n != "1" {
		t.Fatalf("%s messages wait in Alpha's records, want 1", n)
	}
	if n := b.Strings(`SELECT count(*)::text FROM public.events WHERE body::text LIKE '%Hello while you were away%'`)[0]; n != "0" {
		t.Fatalf("the broker's database has the held message in %s events", n)
	}

	other.Run()
	stack.Eventually(t, 90*time.Second, "the message reaches Beta", func() bool {
		return len(peerTexts(app, beta.Id, "Alpha")) > 0
	})
	time.Sleep(3 * time.Second)
	if got := peerTexts(app, beta.Id, "Alpha"); !slices.Equal(got, []string{"Hello while you were away."}) {
		t.Fatalf("Beta's chat has %q from Alpha, want the message once", got)
	}
	if n := b.Strings(`SELECT count(*)::text FROM ` + schema + `.project_outbox`)[0]; n != "0" {
		t.Fatalf("%s messages still wait after the delivery", n)
	}
}
