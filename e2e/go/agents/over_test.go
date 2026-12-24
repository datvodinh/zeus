package agents

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
)

const workerMovesOver = `{"rules":[
 {"match":["Who are you now?"],"steps":[{"text":"Another agent."}]},
 {"match":["And a third line."],"steps":[{"text":"Added the third."}]},
 {"match":["And a second line."],"steps":[{"text":"Added the second."}]},
 {"match":["start: rests"],"steps":[{"text":"Wrote the first."},{"tool":"Bash","input":{"command":"echo one line","description":"Show it"}}]},
 {"match":["start: works","Continue where you stopped"],"steps":[{"text":"It is done."}]},
 {"match":["start: works"],"steps":[
   {"text":"I begin."},{"tool":"Bash","input":{"command":"echo half of it","description":"Do half"}},{"sleep_ms":60000},{"text":"never"}]}
]}`

// A project comes to the new core with an update of its computers, in the middle of its work. Each thread goes on in the
// session that it had, and whoever takes over later knows all that was said and done before.
func TestAProjectMovesOverInTheMiddleOfItsWork(t *testing.T) {
	t.Parallel()
	room <- struct{}{}
	t.Cleanup(func() { <-room })
	older, _ := stack.OlderDaemon(t)
	b := stack.StartBroker(t, stack.Options{MoveAfter: time.Minute})
	_, app := b.Owner()
	app.Subscribe("fleet")
	at := func(name, role, scenario string) *stack.Machine {
		return b.Pair(app, stack.MachineOpts{Name: name, Role: role, Scenario: scenario, Daemon: older, ExtraEnv: []string{"AGENT_CORE=0"}})
	}
	home, box := at(stack.CoordinatorName, "coordinator", kit.CoordStart), at("box", "code", workerMovesOver)
	y := &durable{t: t, b: b, app: app, project: kit.NewProject(t, app, "Before").Id, home: home, box: box}
	rests, r := y.starts("start: rests")
	r.waits(1)
	r.sends("And a second line.")
	r.waits(2)
	works, w := y.starts("start: works")
	w.did("half of it")

	for _, m := range []*stack.Machine{box, home} {
		m.Proc.Stop()
		m.SetDaemon(stack.Bin(t, "daemon"))
		m.SetEnv(stack.NewCore)
	}
	home.Run()
	box.Run()
	w.waits(1)
	r.sends("And a third line.")
	r.waits(3)
	since, s := y.starts("start: rests")
	s.waits(1)
	cores := func() []string {
		records := kit.SchemaOf(t, b, y.project)
		return b.Strings(`SELECT string_agg(core::text, ' ' ORDER BY created_at) FROM `+records+`.runs WHERE thread_id = ANY($1) GROUP BY thread_id ORDER BY min(created_at)`, []string{rests.Id, works.Id, since.Id})
	}
	if got := strings.Join(cores(), ", "); got != "0 1, 0 1, 1" {
		t.Errorf("their runs had the cores %q", got)
	}
	starts, all := kit.Calls(box.Calls(), "start"), told(box)
	if len(starts) != 5 || len(all) != 6 {
		t.Fatalf("there were %d programs that were told %d times: %q", len(starts), len(all), all)
	}
	for _, k := range []int{2, 3} {
		if was := starts[3-k]["session"]; starts[k]["resume"] != was {
			t.Errorf("program %d goes on with %v and not with %v", k, starts[k]["resume"], was)
		}
	}
	for _, prompt := range all[3:5] {
		if strings.Contains(prompt, "This is what was said and done") {
			t.Errorf("a session that was there is told the talk:\n%s", prompt)
		}
	}

	r.picks("codex", "")
	r.sends("Who are you now?")
	r.waits(4)
	all = told(box)
	knows(t, "Codex", all[len(all)-1], "start: rests", "[the agent] Wrote the first.", "echo one line", "one line\n", "[the person] And a second line.",
		"[the agent] Added the second.", "[the person] And a third line.", "[the agent] Added the third.", "Who are you now?")
	for _, line := range []string{"[the agent] Wrote the first.", "[the person] And a third line."} {
		if n := strings.Count(all[len(all)-1], line); n != 1 {
			t.Errorf("Codex is told %d times %s:\n%s", n, line, all[len(all)-1])
		}
	}
	y.says(works, 2, "I begin.", "It is done.")
	y.says(rests, 3, "Wrote the first.", "Added the second.", "Added the third.", "Another agent.")
}
