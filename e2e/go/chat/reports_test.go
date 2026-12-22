package chat

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A thread's report wakes the coordinator, whose brief has it tell the person the news itself, blocker and need
// included, since the iPhone shows the report only as a line under that answer. The report stays in the chat for
// the apps that still draw it.
func TestCoordinatorTellsWhatAThreadReported(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Deploys")
	chat := "chat:" + pr.Id
	c := b.StartCoordinator(`{"rules":[
	 {"match":["chat.message","start:"],"steps":[
	   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
	 {"match":["thread.message","staging key expired"],"steps":[
	   {"text":"The deploy is blocked: the staging key expired. It needs a new key in Connections."}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`)
	b.Pair(app, stack.MachineOpts{Name: "builder", Role: "code", Scenario: `{"rules":[
	 {"match":["start: deploy"],"steps":[
	   {"mcp":"message_coordinator","args":{"text":"Blocked: the staging key expired."}},
	   {"text":"Waiting for a key."}]}
	]}`})

	th := kit.StartThread(t, app, pr.Id, "start: deploy")
	report := app.Wait(chat, 60*time.Second, "the thread's report", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Author == "thread" && m.Thread == th.Id
	})
	answer := app.Wait(chat, 60*time.Second, "the coordinator's own words", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Author == "coordinator" && strings.Contains(m.Text, "staging key expired")
	})
	if answer.Seq <= report.Seq {
		t.Fatalf("the answer (seq %d) came before the report (seq %d)", answer.Seq, report.Seq)
	}
	starts := kit.Calls(c.Calls(), "start")
	if len(starts) == 0 {
		t.Fatal("the coordinator never started")
	}
	system, _ := starts[0]["system"].(string)
	for _, want := range []string{"short and complete", "what it needs", "Stay silent only for noise"} {
		if !strings.Contains(system, want) {
			t.Fatalf("the brief lacks %q:\n%s", want, system)
		}
	}
}
