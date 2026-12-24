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

// did waits until the agent has done a step that said this.
func (p *person) did(output string) {
	p.t.Helper()
	p.app.Wait("thread:"+p.thread, 40*time.Second, "a step that says "+output, func(ev *pb.StreamEvent) bool {
		return ev.GetToolCall().GetStatus() == "completed" && strings.Contains(ev.GetToolCall().GetOutput(), output)
	})
}

// told is what the harness on a computer was given in its turns, in order.
func told(m *stack.Machine) (all []string) {
	for _, c := range append(kit.Calls(m.Calls(), "turn"), kit.Calls(m.Calls(), "cx_turn")...) {
		if c["kind"] == "turn" {
			all = append(all, fmt.Sprint(c["prompt"]))
		} else {
			all = append(all, fmt.Sprint(c["input"]))
		}
	}
	return all
}

// knows checks that an agent was told these words.
func knows(t *testing.T, who, prompt string, words ...string) {
	t.Helper()
	for _, w := range words {
		if !strings.Contains(prompt, w) {
			t.Errorf("%s is not told %q:\n%s", who, w, prompt)
		}
	}
}

// says is what the thread shows of its agents' words, on how many runs that began, with a whole stream. A run that was
// given to a computer in the moment it left never begins.
func (y *durable) says(th *pb.Thread, runs int, words ...string) {
	y.t.Helper()
	evs, began := y.app.Events("thread:"+th.Id), map[string]bool{}
	for _, ev := range evs {
		if r := ev.GetRunPlaced().GetRun(); r.GetState() == "running" || r.GetState() == "finished" {
			began[r.Id] = true
		}
	}
	if len(began) != runs {
		y.t.Errorf("it had %d runs, not %d", len(began), runs)
	}
	if got := y.app.Text("thread:" + th.Id); !slices.Equal(got, words) {
		y.t.Errorf("it says %q, not %q", got, words)
	}
	kit.SeqsHold(y.t, y.b, "thread:"+th.Id, evs)
}

// other is a second computer for the project's agents.
func (y *durable) other(scenario string) *stack.Machine {
	y.t.Helper()
	return y.b.Pair(y.app, stack.MachineOpts{Name: "other", Role: "code", Scenario: scenario, ExtraEnv: []string{stack.NewCore}})
}

// saved waits until the project has so many saves of its threads' work.
func (y *durable) saved(n int) {
	y.t.Helper()
	stack.Eventually(y.t, 30*time.Second, "saved work", func() bool { return len(kit.Blobs(y.home)) >= n })
}

// savedSince waits for so many saves that were not there yet.
func (y *durable) savedSince(n int) {
	y.t.Helper()
	seen := map[string]bool{}
	look := func() int {
		for _, f := range kit.Blobs(y.home) {
			seen[f] = true
		}
		return len(seen)
	}
	all := look() + n
	stack.Eventually(y.t, 30*time.Second, "newer saves", func() bool { return look() >= all })
}

// has is a file of the thread's folder on a computer, or "" when it is not there.
func has(m *stack.Machine, th *pb.Thread, name string) string {
	b, _ := os.ReadFile(filepath.Join(m.State, "work", th.Id, name))
	return string(b)
}

const workerSwitches = `{"rules":[
 {"match":["back to you"],"steps":[{"text":"Claude is back."}]},
 {"match":["start: switch","another agent"],"steps":[
   {"text":"Codex did this."},{"cmd":"echo said by codex"},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["start: switch"],"steps":[
   {"text":"Claude begins."},{"tool":"Bash","input":{"command":"echo said by claude","description":"Say it"}},
   {"sleep_ms":60000},{"text":"never"}]}
]}`

// Another agent takes over in the middle of a turn, and the first one does so again. Each knows what was said and done
// meanwhile, and answers what nobody has answered.
func TestASwitchInTheMiddleOfATurn(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerSwitches})
	kit.WaitModels(t, y.app, "codex")
	th, p := y.starts("start: switch")
	p.did("said by claude")
	p.sends("a word in between")
	p.picks("codex", "")
	p.did("said by codex")
	p.sends("back to you")
	p.picks("claude-code", "")
	p.waits(1)
	y.says(th, 3, "Claude begins.", "Codex did this.", "Claude is back.")
	all := told(y.box)
	if len(all) != 3 {
		t.Fatalf("they were told %d times: %q", len(all), all)
	}
	knows(t, "Codex", all[2], "start: switch", "Claude begins.", "echo said by claude", "said by claude\n", "a word in between")
	knows(t, "Claude", all[1], "a word in between", "Codex did this.", "echo said by codex", "said by codex\n", "back to you")
	if starts := kit.Calls(y.box.Calls(), "start"); len(starts) != 2 || starts[1]["resume"] != starts[0]["session"] {
		t.Errorf("Claude did not go on in its session: %v", starts)
	}
}

const workerMoves = `{"rules":[
 {"match":["and the second","another computer"],"steps":[{"text":"I go on here."}]},
 {"match":["and the second"],"steps":[
   {"text":"Halfway there."},{"tool":"Bash","input":{"command":"echo two > second.txt; echo wrote two","description":"Write it"}},
   {"tool":"Bash","input":{"command":"for n in $(seq 600); do echo $n > count.txt; sleep 0.1; done","description":"Count"}},{"text":"never"}]},
 {"match":["start: move"],"steps":[
   {"tool":"Bash","input":{"command":"echo one > first.txt","description":"Write it"}},{"text":"The first is there."}]}
]}`

// The computer of an agent goes away for good in the middle of a turn. The next one is told all that was said and done,
// and has the work as it was saved last: at the end of the turn before, or in the middle of this one once that has lasted.
func TestAMoveInTheMiddleOfATurn(t *testing.T) {
	for name, saves := range map[string]bool{"soon": false, "after a while": true} {
		t.Run(name, func(t *testing.T) {
			o, second := stack.MachineOpts{Scenario: workerMoves}, ""
			if saves {
				o.ExtraEnv, second = []string{`DAEMON_AGENT_LIMITS={"Save":500}`}, "two\n"
			}
			y := newDurableFor(t, 2*time.Second, o)
			th, p := y.starts("start: move")
			p.waits(1)
			y.saved(1)
			other := y.other(workerMoves)
			p.sends("and the second")
			p.did("wrote two")
			if saves {
				y.savedSince(2) // the first of them can have begun before
			}
			y.box.PowerCut()
			p.reads("I go on here.")
			y.says(th, 2, "The first is there.", "Halfway there.", "I go on here.")
			knows(t, "the next one", told(other)[0],
				"start: move", "echo one > first.txt", "The first is there.", "and the second", "Halfway there.", "wrote two\n")
			if has(other, th, "first.txt") != "one\n" || has(other, th, "second.txt") != second {
				t.Errorf("its files are %q and %q", has(other, th, "first.txt"), has(other, th, "second.txt"))
			}
			moved := y.app.Wait("thread:"+th.Id, time.Second, "the move", func(ev *pb.StreamEvent) bool { return ev.GetRunMoved() != nil }).GetRunMoved()
			if moved.From.MachineName != "box" || moved.To.MachineName != "other" {
				t.Errorf("it moved from %s to %s", moved.From.MachineName, moved.To.MachineName)
			}
		})
	}
}

const workerLate = `{"rules":[
 {"match":["and back"],"steps":[{"text":"Here again."}]},
 {"match":["start: late","another computer"],"steps":[
   {"tool":"Bash","input":{"command":"echo there > there.txt","description":"Write it"}},{"text":"I go on there."}]},
 {"match":["start: late"],"steps":[
   {"text":"I begin."},{"tool":"Bash","input":{"command":"echo soon > soon.txt; sleep 4; echo late > late.txt","description":"Write it"}},
   {"text":"Nobody waits for this."}]}
]}`

// A computer is cut off while its agent works, and the thread goes on elsewhere. When it is back it ends what it still
// has, and what its agent did late is not taken for the thread's: not its words, and not its files when the thread
// comes back to it.
func TestTheOldComputerComesBack(t *testing.T) {
	y := newDurableFor(t, 2*time.Second, stack.MachineOpts{Scenario: workerLate})
	line := y.box.Behind(y.b)
	th, p := y.starts("start: late")
	stack.Eventually(t, 20*time.Second, "its first file", func() bool { return has(y.box, th, "soon.txt") != "" })
	line.Shut()
	other := y.other(workerLate)
	p.reads("I go on there.")
	stack.Eventually(t, 20*time.Second, "its late file", func() bool { return has(y.box, th, "late.txt") != "" })
	y.saved(1)
	line.Open()
	stack.Eventually(t, 60*time.Second, "the old box is gone", func() bool {
		boxes, _ := filepath.Glob(filepath.Join(y.box.State, "boxes", "*", "box.json"))
		return len(boxes) == 0
	})
	other.PowerCut()
	p.sends("and back")
	p.reads("Here again.")
	y.says(th, 3, "I begin.", "I go on there.", "Here again.")
	all := told(y.box)
	knows(t, "the last one", all[len(all)-1], "I begin.", "I go on there.")
	if strings.Contains(all[len(all)-1], "Nobody waits for this.") {
		t.Error("the last one is told what was said late")
	}
	if has(y.box, th, "there.txt") != "there\n" || has(y.box, th, "late.txt") != "" {
		t.Errorf("its files are %q and %q", has(y.box, th, "there.txt"), has(y.box, th, "late.txt"))
	}
}

const workerLimited = `{"rules":[
 {"match":["which is over now"],"steps":[{"text":"After the reset."}]},
 {"match":["and one more thing"],"steps":[{"limit":true}]},
 {"match":["start: limited"],"steps":[{"usage":0.97},{"text":"Before the reset."},{"sleep_ms":1500},{"limit":true}]}
]}`

// A turn stops at the limit of its sign-in, with a message that came meanwhile. When the limit is over the same session
// goes on with the turn and the message.
func TestTheLimitResets(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerLimited, ExtraEnv: []string{"FAKE_RESET_S=6"}})
	th, p := y.starts("start: limited")
	p.reads("Before the reset.")
	p.sends("and one more thing")
	p.sees("paused")
	p.waits(1)
	y.says(th, 2, "Before the reset.", "After the reset.")
	all := told(y.box)
	knows(t, "it", all[len(all)-1], "usage limit, which is over now", "start: limited", "and one more thing")
	if starts := kit.Calls(y.box.Calls(), "start"); len(starts) != 2 || starts[1]["resume"] != starts[0]["session"] {
		t.Errorf("it did not go on in its session: %v", starts)
	}
}

const workerRetried = `{"rules":[
 {"match":["Once more."],"steps":[{"text":"It worked there."}]},
 {"match":["ended with an error"],"steps":[{"text":"Once more."},{"error":"The model is gone."}]},
 {"match":["start: retried"],"steps":[{"text":"I try."},{"error":"The model is overloaded."}]}
]}`

// Retry goes on where the thread stopped: in the same session, and on another computer when its own is gone.
func TestRetryGoesOn(t *testing.T) {
	y := newDurableFor(t, 2*time.Second, stack.MachineOpts{Scenario: workerRetried, Idle: time.Second})
	th, p := y.starts("start: retried")
	p.sees("failed")
	p.leaves()
	p.does("retry")
	p.reads("Once more.")
	p.leaves()
	other := y.other(workerRetried)
	y.box.PowerCut()
	p.does("retry")
	p.reads("It worked there.")
	y.says(th, 3, "I try.", "Once more.", "It worked there.")
	if starts := kit.Calls(y.box.Calls(), "start"); len(starts) != 2 || starts[1]["resume"] != starts[0]["session"] {
		t.Errorf("it did not go on in its session: %v", starts)
	}
	knows(t, "the third", told(other)[0], "start: retried", "I try.", "ended with an error")
}
