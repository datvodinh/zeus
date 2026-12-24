package agents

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

// durable is a project of the new core with one computer for its threads (docs/projects/durable-core, part 4).
type durable struct {
	t       *testing.T
	b       *stack.Broker
	br      *stack.Browser
	app     *stack.App
	project string
	home    *stack.Coordinator // has the project
	box     *stack.Machine     // has the agents
}

func newDurable(t *testing.T, o stack.MachineOpts) *durable {
	t.Helper()
	return newDurableFor(t, time.Minute, o)
}

const theNewCore = "AGENT_CORE=1"

// room lets as many of these tests run beside each other as the test Postgres has connections for.
var room = make(chan struct{}, 4)

// newDurableFor moves a thread to another computer when its own has been away for so long.
func newDurableFor(t *testing.T, moveAfter time.Duration, o stack.MachineOpts) *durable {
	t.Helper()
	return newDurableWith(t, stack.Options{MoveAfter: moveAfter}, o)
}

func newDurableWith(t *testing.T, broker stack.Options, o stack.MachineOpts) *durable {
	t.Helper()
	t.Parallel()
	room <- struct{}{}
	t.Cleanup(func() { <-room })
	b := stack.StartBroker(t, broker)
	br, app := b.Owner()
	home := b.StartCoordinator(kit.CoordStart, theNewCore) // before the project, which is on the core that it has then
	pr := kit.NewProject(t, app, "Durable")
	o.Name, o.Role, o.ExtraEnv = "box", "code", append(o.ExtraEnv, theNewCore)
	return &durable{t: t, b: b, br: br, app: app, project: pr.Id, home: home, box: b.Pair(app, o)}
}

// starts is a thread of the project, and the person who started it.
func (y *durable) starts(title string) (*pb.Thread, *person) {
	y.t.Helper()
	th := kit.StartThread(y.t, y.app, y.project, title)
	return th, &person{y.t, y.app, y.project, th.Id}
}

// one is that its thread ran once, and says these things in this order.
func (y *durable) one(app *stack.App, th *pb.Thread, says ...string) {
	y.t.Helper()
	if got := app.Text("thread:" + th.Id); !slices.Equal(got, says) {
		y.t.Errorf("it says %q, not %q", got, says)
	}
	if runs := kit.RunsOf(y.t, app, th.Id); len(runs) != 1 {
		y.t.Errorf("it ran %d times", len(runs))
	}
	kit.SeqsHold(y.t, y.b, "thread:"+th.Id, app.Events("thread:"+th.Id))
}

// prompts are what the harness was told, in order.
func (y *durable) prompts() (all []string) {
	for _, c := range kit.Calls(y.box.Calls(), "turn") {
		all = append(all, fmt.Sprint(c["prompt"]))
	}
	return all
}

const workerCommand = `{"rules":[{"match":["start: command"],"steps":[
 {"text":"I run it."},
 {"tool":"Bash","input":{"command":"echo began >> ran.txt; sleep 2; echo ended >> ran.txt","description":"Run it"}},
 {"text":"It ran."}]}]}`

// The daemon of an agent's computer is stopped or killed while the agent runs a command, and comes back before the
// command ended or after. The command runs once, and nobody can tell from the thread that anything happened.
func TestARestartInTheMiddleOfACommand(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerCommand})
	var undisturbed []string
	for _, c := range []struct {
		what string
		end  func()
		away time.Duration
	}{
		{"nothing happens", nil, 0},
		{"stopped", func() { y.box.Proc.Stop() }, time.Second / 2},
		{"killed", func() { y.box.Proc.Kill() }, 3 * time.Second},
	} {
		th := kit.StartThread(t, y.app, y.project, "start: command")
		ran := func() string {
			b, _ := os.ReadFile(filepath.Join(y.box.State, "work", th.Id, "ran.txt"))
			return string(b)
		}
		stack.Eventually(t, 20*time.Second, "the command runs", func() bool { return ran() == "began\n" })
		if c.end != nil {
			c.end()
			time.Sleep(c.away)
			y.box.Run()
		}
		y.app.Wait("thread:"+th.Id, 60*time.Second, "what it changed", func(ev *pb.StreamEvent) bool { return ev.GetThreadState().GetThread().GetChanges() != nil })
		y.one(y.app, th, "I run it.", "It ran.")
		if ran() != "began\nended\n" {
			t.Errorf("%s: the command wrote %q", c.what, ran())
		}
		shows := seen(y.app.Events("thread:" + th.Id))
		if undisturbed == nil {
			undisturbed = shows
		}
		if !slices.Equal(shows, undisturbed) {
			t.Errorf("%s: the thread shows\n%s\nand not\n%s", c.what, strings.Join(shows, "\n"), strings.Join(undisturbed, "\n"))
		}
	}
}

const workerDies = `{"rules":[
 {"match":["start: dies","stopped"],"steps":[{"text":"It went on."}]},
 {"match":["start: dies"],"steps":[
   {"text":"I begin."},{"tool":"Bash","input":{"command":"kill -9 $PPID","description":"Die"}},{"text":"never"}]}
]}`

// An agent's program is killed in the middle of a turn: another one goes on, in the same session, and knows why.
func TestAHarnessThatDies(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerDies})
	th := kit.StartThread(t, y.app, y.project, "start: dies")
	kit.WaitFinished(t, y.app, th.Id, 1)
	y.one(y.app, th, "I begin.", "It went on.")
	if tc := kit.ToolBy(y.app, th.Id, "Bash"); tc.GetStatus() != "failed" {
		t.Errorf("the step that it died of is %q", tc.GetStatus())
	}
	if last := y.prompts()[1]; !strings.Contains(last, "because the program stopped (") {
		t.Errorf("the next one is told %q", last)
	}
	starts := kit.Calls(y.box.Calls(), "start")
	if len(starts) != 2 || starts[1]["resume"] != starts[0]["session"] {
		t.Fatalf("it was started %d times: %v", len(starts), starts)
	}
	// It is told once and for all who can tell it such things, before anything else.
	if system := fmt.Sprint(starts[0]["system"]); !strings.HasPrefix(system, "In a note between <app-note> and </app-note> the app that runs you tells you") {
		t.Errorf("it begins with %.200q", system)
	}
}

const workerCut = `{"rules":[
 {"match":["start: cut","stopped"],"steps":[{"text":"It went on."}]},
 {"match":["start: cut"],"steps":[
   {"text":"I begin."},{"tool":"Bash","input":{"command":"echo began > ran.txt; sleep 60","description":"Run it"}},{"text":"never"}]}
]}`

// The computer loses its power in the middle of a command. When it is back the agent goes on from its journal.
func TestAPowerCut(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerCut})
	th := kit.StartThread(t, y.app, y.project, "start: cut")
	stack.Eventually(t, 20*time.Second, "the command runs", func() bool {
		b, _ := os.ReadFile(filepath.Join(y.box.State, "work", th.Id, "ran.txt"))
		return string(b) == "began\n"
	})
	y.box.PowerCut()
	y.box.Run()
	kit.WaitFinished(t, y.app, th.Id, 1)
	y.one(y.app, th, "I begin.", "It went on.")
	last := y.prompts()[1]
	for _, part := range []string{"I begin.", "sleep 60", "start: cut"} {
		if !strings.Contains(last, part) {
			t.Errorf("the next one is not told %q: %q", part, last)
		}
	}
	if tc := kit.ToolBy(y.app, th.Id, "Bash"); tc.GetStatus() != "failed" {
		t.Errorf("the command that was cut off is %q", tc.GetStatus())
	}
}

const workerAlone = `{"rules":[
 {"match":["one more thing"],"steps":[{"text":"Did the one more thing."}]},
 {"match":["start: alone"],"steps":[
   {"text":"Step one."},{"tool":"Bash","input":{"command":"echo one","description":"First"}},{"sleep_ms":1500},
   {"text":"Nobody hears this now."},{"tool":"Bash","input":{"command":"echo two","description":"Second"}},{"text":"All done."}]}
]}`

// alone has an agent work while the project's side is away, from right after a message was sent until after the agent
// has come to a step that needs it. The step waits, and everything arrives once.
func alone(t *testing.T, end, back func(y *durable)) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerAlone})
	th := kit.StartThread(t, y.app, y.project, "start: alone")
	y.app.Wait("thread:"+th.Id, 20*time.Second, "first step", func(ev *pb.StreamEvent) bool { return ev.GetToolCall().GetStatus() == "completed" })
	y.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "one more thing"}})
	end(y)
	stack.Eventually(t, 20*time.Second, "its second step", func() bool { return len(kit.Calls(y.box.Calls(), "asks")) == 2 })
	time.Sleep(time.Second)
	back(y)
	app := y.br.Open()
	stack.Eventually(t, 30*time.Second, "the project answers again", func() bool {
		_, err := app.Try(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}})
		return err == nil
	})
	app.Subscribe("thread:" + th.Id)
	kit.WaitFinished(t, app, th.Id, 1)
	y.one(app, th, "Step one.", "Nobody hears this now.", "All done.", "Did the one more thing.")
	for _, c := range kit.Calls(y.box.Calls(), "hook") {
		if c["decision"] != "allow" {
			t.Errorf("a step was refused: %v", c["reason"])
		}
	}
}

func TestTheBrokerGoesAway(t *testing.T) {
	alone(t, func(y *durable) { y.b.Stop() }, func(y *durable) { y.b.Start() })
}

func TestTheProjectsComputerGoesAway(t *testing.T) {
	alone(t, func(y *durable) { y.home.Proc.Stop() }, func(y *durable) { y.home.Run() })
}
