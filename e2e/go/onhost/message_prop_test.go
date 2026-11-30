package onhost

import (
	"fmt"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerEcho = `{"rules":[
 {"match":["say hi"],"steps":[{"text":"Hi."}]},
 {"match":["start: quick"],"steps":[{"text":"Started."}]}
]}`

// Bug: a message sent to a thread a few milliseconds after it started was never delivered, in three ways. Before
// the thread's first run existed, the message tried to start a run of its own, lost to the first one and was dropped.
// A run counted as able to take messages from the moment its assignment was about to be sent, so a message could
// pass the assignment and reach a computer that did not know the run yet. And a message held for the run in the
// moment the run arrived was left held (found by sessions.spec.ts failing about one run in seven with the project
// on its computer).
// Property: however soon after a thread starts a message is sent to it, the agent gets the message.
func TestAMessageSoonAfterAThreadStartsReachesIt(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerEcho, Idle: time.Second})
	pr := onHost(t, app, "Quick")
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		after := time.Duration(rapid.IntRange(0, 40).Draw(rt, "ms after the thread started")) * time.Millisecond
		th := kit.StartThread(t, app, pr.Id, fmt.Sprintf("start: quick %d", n))
		time.Sleep(after)
		app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "say hi"}})
		deadline := time.Now().Add(10 * time.Second)
		for {
			txt := app.Text("thread:" + th.Id)
			if len(txt) > 0 && txt[len(txt)-1] == "Hi." {
				return
			}
			if time.Now().After(deadline) {
				rt.Fatalf("the message sent %s after the thread started never reached the agent: %q", after, txt)
			}
			time.Sleep(20 * time.Millisecond)
		}
	})
}
