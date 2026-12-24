package chat

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const awareScript = `{"rules":[
 {"match":["machine.gone"],"steps":[{"mcp":"fleet"},{"mcp":"list_threads"},{"text":"The first one is gone, the second has it."}]},
 {"match":["chat.message","make the report"],"steps":[{"mcp":"start_thread","args":{"title":"Write the report","goal":"write the report"}},{"text":"On its way."}]},
 {"match":["chat.message","how is it going"],"steps":[{"text":"It is at it."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}]}`

// A machine goes and does not come back while a thread works there. The coordinator is told how things stand with your
// words, and hears that the machine is gone and what goes on where.
func TestTheCoordinatorHearsThatAMachineIsGone(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	co := b.StartCoordinator(awareScript, stack.NewCore)
	worker := func(name string) *stack.Machine {
		return b.Pair(app, stack.MachineOpts{Name: name, Role: "code", Scenario: `{"rules":[{"steps":[{"text":"I begin."},{"sleep_ms":120000}]}]}`, ExtraEnv: []string{stack.NewCore}})
	}
	first := worker("first")
	pr := kit.NewProject(t, app, "Trip")
	say(t, app, pr.Id, "make the report")
	th := app.Wait("chat:"+pr.Id, 30*time.Second, "the thread", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil }).GetThreadStarted().Thread.Id
	app.Subscribe("thread:" + th)
	app.Wait("thread:"+th, 30*time.Second, "its agent at work", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage().GetText() == "I begin." })
	worker("second")
	has := func(kind, key, of string, want ...string) {
		t.Helper()
		var all []string
		for _, c := range kit.Calls(co.Calls(), kind) {
			if text, _ := c[key].(string); of == c["tool"] || c["tool"] == nil && strings.Contains(text, of) {
				all = append(all, text)
			}
		}
		for _, w := range want {
			if !strings.Contains(strings.Join(all, "\n"), w) {
				t.Errorf("%s does not say %s:\n%s", of, w, all)
			}
		}
	}

	say(t, app, pr.Id, "how is it going")
	answered(t, app, pr.Id, "It is at it.")
	has("turn", "prompt", "how is it going", "- first (linux, code): connected, 1 running", "- second (linux, code): connected, 0 running",
		fmt.Sprintf("- %s \"Write the report\" [working] alive: yes, claude-code on first", th))

	first.PowerCut()
	answered(t, app, pr.Id, "The first one is gone, the second has it.")
	has("mcp", "result", "fleet", `"name":"first","os":"linux","access":"always","online":false,"away_for":"`, `"running":1,"room":3,"threads":["Write the report"]`)
	has("mcp", "result", "list_threads", `"state":"working","agent":"claude-code","machine":"second","alive":"`)
}
