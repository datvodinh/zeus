package chat

import (
	"encoding/json"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// alphaCoord asks the project whose id you send it, and answers every pong with a ping.
const alphaCoord = `{"rules":[
 {"match":["project.message","pong"],"steps":[{"mcp":"message_project","args":{"project":"{{env.id}}","text":"ping"}}]},
 {"match":["chat.message","\"text\":\"p_"],"steps":[
   {"mcp":"list_projects","args":{}},
   {"mcp":"message_project","args":{"project":"{{env.text}}","text":"ping"}},
   {"text":"Asked."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// betaCoord answers every ping with a pong.
const betaCoord = `{"rules":[
 {"match":["project.message","ping"],"steps":[{"mcp":"message_project","args":{"project":"{{env.id}}","text":"pong"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// from are the texts of the messages in a chat that came from the coordinator of the project named.
func from(app *stack.App, project, name string) []string {
	var out []string
	for _, ev := range app.Events("chat:" + project) {
		if m := ev.GetChatMessage(); m != nil && m.Author == "peer" && m.AuthorName == name {
			out = append(out, m.Text)
		}
	}
	return out
}

// Coordinators of your projects message each other (ADR 0007), each project on a computer of its own: a message
// shows in the other project's chat under the sender's name and wakes its coordinator, which may answer. Two
// coordinators that only answer each other stop after five messages each, until you speak again. A computer
// cannot speak for a project it does not hold.
func TestCoordinatorsMessageEachOther(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(alphaCoord)
	b.Pair(app, stack.MachineOpts{Name: "second", Role: "coordinator", Scenario: betaCoord})
	first, second := machineNamed(t, app, stack.CoordinatorName), machineNamed(t, app, "second")
	alpha := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Alpha", CoordinatorMachine: first.Id}}).GetProject().GetProject()
	beta := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Beta", CoordinatorMachine: second.Id}}).GetProject().GetProject()
	if at := b.Strings(`SELECT machine_id FROM project_homes WHERE project_id = ANY($1) ORDER BY project_id`, []string{alpha.Id, beta.Id}); len(at) != 2 || at[0] == at[1] {
		t.Fatalf("the two projects are on %v", at)
	}
	app.Subscribe("chat:"+alpha.Id, "chat:"+beta.Id)

	// You name Beta in Alpha's chat: Alpha's coordinator asks, Beta's answers, and so on, five times each.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: alpha.Id, Text: beta.Id}})
	stack.Eventually(t, 60*time.Second, "five messages each way", func() bool {
		return len(from(app, beta.Id, "Alpha")) == 5 && len(from(app, alpha.Id, "Beta")) == 5
	})
	time.Sleep(3 * time.Second)
	if in, back := from(app, beta.Id, "Alpha"), from(app, alpha.Id, "Beta"); len(in) != 5 || len(back) != 5 || in[0] != "ping" || back[0] != "pong" {
		t.Fatalf("after the limit: Beta's chat has %v from Alpha, Alpha's has %v from Beta", in, back)
	}

	// You speak again, and they may talk again.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: alpha.Id, Text: beta.Id}})
	stack.Eventually(t, 60*time.Second, "a sixth message after you spoke", func() bool { return len(from(app, beta.Id, "Alpha")) > 5 })

	// A computer that holds neither project cannot send in Alpha's name.
	rogue := b.Pair(app, stack.MachineOpts{Name: "rogue", Role: "code"})
	rogue.Proc.Stop()
	raw := rogue.Raw(b)
	arg, _ := json.Marshal(map[string]string{"from": alpha.Id, "to": beta.Id, "text": "from a stranger"})
	body, _ := json.Marshal(map[string]any{"method": "control.message_project", "args": []json.RawMessage{arg}})
	if f := raw.Control(body); f.ErrorCode != "forbidden" {
		t.Fatalf("a message in another computer's project's name: %q %s", f.ErrorCode, f.Body)
	}
	for _, text := range from(app, beta.Id, "Alpha") {
		if text != "ping" {
			t.Fatalf("Beta's chat got %q", text)
		}
	}
}
