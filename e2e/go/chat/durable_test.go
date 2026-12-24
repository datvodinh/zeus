package chat

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// theNewCore has the projects that a computer gets from then on run on it (docs/projects/durable-core).
const theNewCore = "AGENT_CORE=1"

// The project's computer restarts in the middle of a coordinator's turn. The turn goes on, and what was said and done
// before is there once.
func TestACoordinatorsTurnOutlivesItsDaemon(t *testing.T) {
	for _, c := range []struct {
		name string
		end  func(m *stack.Machine)
	}{
		{"its daemon is stopped", func(m *stack.Machine) { m.Proc.Stop() }},
		{"its daemon is killed", func(m *stack.Machine) { m.Proc.Kill() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := stack.StartBroker(t, stack.Options{NoAutoHost: true})
			owner, app := b.Owner()
			app.Subscribe("fleet")
			m := b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code", Scenario: fmt.Sprintf(droppedScript, 3000), ExtraEnv: []string{theNewCore}})
			pr := onSolo(t, app)
			say(t, app, pr.Id, "make the report")
			app.Wait("chat:"+pr.Id, 30*time.Second, "the thread", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil })
			c.end(m)
			m.Run()

			later := owner.Open()
			say(t, later, pr.Id, "are you there?")
			later.Subscribe("chat:" + pr.Id)
			answered(t, later, pr.Id, "Yes, here.")
			answeredOnce(t, later, m, pr.Id)
		})
	}
}

const busyScript = `{"rules":[
 {"match":["chat.message","are you there"],"steps":[{"text":"Yes, here."}]},
 {"match":["chat.message","make the report"],"steps":[
   {"mcp":"start_thread","args":{"title":"Write the report","goal":"write the report"}},
   {"tool":"Bash","input":{"command":"until [ -e go ]; do sleep 0.1; done","description":"Wait"}},
   {"text":"It is on its way."}]},
 {"match":["thread.idle"],"steps":[{"text":"The report is done."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}]}`

// A thread is done while the coordinator is busy, and then you write. You are answered before it looks at the thread.
func TestYourWordsComeFirst(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	co := b.StartCoordinator(busyScript, theNewCore)
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: `{"rules":[{"match":["write the report"],"steps":[{"text":"Written."}]}]}`})
	pr := kit.NewProject(t, app, "First")
	say(t, app, pr.Id, "make the report")
	records := kit.SchemaOf(t, b, pr.Id)
	stack.Eventually(t, 30*time.Second, "news that waits", func() bool {
		return len(b.Strings(`SELECT id FROM `+records+`.wakes WHERE kind = 'thread.idle' AND state = 'queued'`)) == 1
	})
	say(t, app, pr.Id, "are you there?")
	if err := os.WriteFile(filepath.Join(co.CoordinatorHome(), "work", "go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	answered(t, app, pr.Id, "The report is done.")
	want := []string{"make the report", "are you there?", "It is on its way.", "Yes, here.", "The report is done."}
	if got := spoken(app, pr.Id); !slices.Equal(got, want) {
		t.Errorf("the chat has %q, not %q", got, want)
	}
}

// The coordinator's call has started a thread, and its computer dies while the answer is on its way. The call is sent
// again, and there is still one thread, which the coordinator hears of.
func TestOneThreadForOneCall(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{NoAutoHost: true})
	owner, app := b.Owner()
	app.Subscribe("fleet")
	m := b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code", Scenario: fmt.Sprintf(droppedScript, 10), ExtraEnv: []string{theNewCore}})
	line := m.Behind(b)
	pr := onSolo(t, app)
	records := kit.SchemaOf(t, b, pr.Id)
	line.Far(500 * time.Millisecond)
	say(t, app, pr.Id, "make the report")
	stack.Eventually(t, 60*time.Second, "the call to be carried out", func() bool {
		return len(b.Strings(`SELECT id FROM `+records+`.agent_calls WHERE answer IS NOT NULL`)) == 1
	})
	m.Proc.Kill()
	if res := kit.McpResults(t, m.Calls(), "start_thread"); len(res) != 0 {
		t.Fatalf("the answer was there already: %v", res)
	}
	line.Far(0)
	m.Run()

	later := owner.Open()
	say(t, later, pr.Id, "are you there?")
	later.Subscribe("chat:" + pr.Id)
	answered(t, later, pr.Id, "Yes, here.")
	answeredOnce(t, later, m, pr.Id)
	res := kit.McpResults(t, m.Calls(), "start_thread")
	if len(res) != 1 || res[0]["is_error"] == true || res[0]["thread"] != started(later, pr.Id)[0] {
		t.Errorf("the coordinator heard %v of the thread", res)
	}
}

const tripScript = `{"rules":[
 {"match":["You take over","plan the trip"],"steps":[{"text":"The trip is being planned."}]},
 {"match":["chat.message","plan the trip"],"steps":[
   {"text":"I look for somebody."},
   {"mcp":"start_thread","args":{"title":"Plan the trip","goal":"plan it"}},
   {"limit":true}]},
 {"match":["chat.message","400"],"steps":[{"text":"Noted, 400 it is."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}]}`

// The coordinator's harness is at its limit in the middle of a turn. The next one in your order goes on with it: it knows
// the talk so far and what was done, and nothing is done twice.
func TestAnotherHarnessForTheCoordinator(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	co := b.StartCoordinator(tripScript, theNewCore, "FAKE_RESET_S=600")
	pr := kit.NewProject(t, app, "Trip")
	st := app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
	st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "claude-code", Model: "opus"}, {Harness: "codex", Model: "gpt-5"}}
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
	say(t, app, pr.Id, "we have 400 euros")
	answered(t, app, pr.Id, "Noted, 400 it is.")
	say(t, app, pr.Id, "plan the trip")
	answered(t, app, pr.Id, "The trip is being planned.")

	want := []string{"we have 400 euros", "Noted, 400 it is.", "plan the trip", "I look for somebody.", "The trip is being planned."}
	if got := spoken(app, pr.Id); !slices.Equal(got, want) {
		t.Errorf("the chat has %q, not %q", got, want)
	}
	if n := len(started(app, pr.Id)); n != 1 {
		t.Errorf("%d threads started, want 1", n)
	}
	turns := kit.Calls(co.Calls(), "cx_turn")
	if len(turns) != 1 {
		t.Fatalf("Codex had %d turns, want 1", len(turns))
	}
	told := fmt.Sprint(turns[0]["input"])
	for _, words := range []string{"we have 400 euros", "Noted, 400 it is.", "I look for somebody.", "Start a thread: Plan the trip", started(app, pr.Id)[0]} {
		if !strings.Contains(told, words) {
			t.Errorf("Codex does not know %q:\n%s", words, told)
		}
	}
}
