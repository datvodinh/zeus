package threads

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const coordStates = `{"rules":[
 {"match":["chat.message","start: gamma"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}},
   {"sleep_ms":2500},
   {"mcp":"message_thread","args":{"thread":"{{last.thread}}","text":"coordinator says change course","steer":true}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const workerStates = `{"rules":[
 {"match":["ping from beta"],"steps":[{"text":"Alpha got the ping."}]},
 {"match":["hello alpha"],"steps":[{"text":"Alpha is back."}]},
 {"match":["change course"],"steps":[{"text":"Changed course."}]},
 {"match":["ping alpha"],"steps":[{"mcp":"sessions_send","args":{"to":"{{env.to}}","text":"ping from beta","mode":"notify"}},{"text":"Pinged."}]},
 {"match":["ping again"],"steps":[{"mcp":"sessions_send","args":{"to":"{{env.to}}","text":"second ping","mode":"notify"}},{"text":"Pinged again."}]},
 {"match":["start: alpha"],"steps":[{"text":"Alpha ready."},{"exit":true}]},
 {"match":["start: beta"],"steps":[{"text":"Beta ready."}]},
 {"match":["start: gamma"],"steps":[{"text":"Gamma starting."},{"sleep_ms":60000},{"text":"Gamma slow end."}]},
 {"match":["start: delta"],"steps":[{"text":"Delta starting."},{"sleep_ms":60000},{"text":"Delta slow end."}]}
]}`

// A turn that ends leaves the thread idle, not done: it wakes on a message even after its process closed, and
// resumes from where it stopped. Done means resolved: a message to a resolved thread is kept and shown without waking
// it, until you reopen it. The coordinator and you can steer a running turn.
func TestThreadStatesIdleResolvedAndSteer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Ledger")
	b.StartCoordinator(coordStates)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerStates})
	m2 := b.Pair(app, stack.MachineOpts{Name: "box2", Role: "code", Scenario: workerStates})
	all := func() string { return m.Calls() + "\n" + m2.Calls() }
	say := func(th, text string, steer bool) {
		app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th, Text: text, Steer: steer}})
	}
	to := func(id string) string { b, _ := json.Marshal(map[string]string{"to": id}); return string(b) }
	runsClosed := func(th string) bool {
		for _, r := range kit.RunsOf(t, app, th) {
			if r.State != "finished" && r.State != "failed" {
				return false
			}
		}
		return true
	}

	// Alpha's turn ends and its process exits: idle, not done, no live dot, no live run.
	alpha := kit.StartThread(t, app, pr.Id, "start: alpha")
	if a := kit.WaitIdle(t, app, pr.Id, alpha.Id); a.State != "working" {
		t.Fatalf("alpha between turns %+v", a)
	}
	stack.Eventually(t, 30*time.Second, "alpha's process closed", func() bool { return runsClosed(alpha.Id) })
	beta := kit.StartThread(t, app, pr.Id, "start: beta")
	kit.WaitIdle(t, app, pr.Id, beta.Id)

	// A message from another thread wakes the idle alpha: a new run resumes its session with where it stopped.
	say(beta.Id, "ping alpha\n"+to(alpha.Id), false)
	stack.Eventually(t, 60*time.Second, "alpha woken", func() bool {
		txt := app.Text("thread:" + alpha.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Alpha got the ping."
	})
	if rs := kit.RunsOf(t, app, alpha.Id); len(rs) != 2 {
		t.Fatalf("alpha runs %v", rs)
	}
	resumed := false
	for _, c := range kit.Calls(all(), "turn") {
		p := fmt.Sprint(c["prompt"])
		if strings.Contains(p, "ping from beta") && strings.Contains(p, "Earlier in this thread: Alpha ready.") {
			resumed = true
		}
	}
	if !resumed {
		t.Fatal("alpha did not resume from its checkpoint")
	}

	// You resolve alpha: done, and its process closes.
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: alpha.Id, Action: "resolve"}})
	if a := kit.WaitState(t, app, pr.Id, alpha.Id, "done"); a.Active {
		t.Fatalf("resolved alpha %+v", a)
	}
	stack.Eventually(t, 30*time.Second, "alpha's run closed on resolve", func() bool { return runsClosed(alpha.Id) })

	// A message to the resolved alpha is kept and shown in it, and does not wake it.
	say(beta.Id, "ping again\n"+to(alpha.Id), false)
	stack.Eventually(t, 30*time.Second, "second ping shown in alpha", func() bool {
		for _, ev := range app.Events("thread:" + alpha.Id) {
			if p := ev.GetPeerMessage(); p != nil && p.Text == "second ping" && p.FromThread == beta.Id {
				return true
			}
		}
		return false
	})
	// The harness writes a call down once its answer is back, a moment after the message shows.
	stack.Eventually(t, 15*time.Second, "the message to a resolved thread stored", func() bool {
		for _, c := range kit.Calls(all(), "mcp") {
			if c["tool"] == "sessions_send" && strings.Contains(fmt.Sprint(c["args"]), "second ping") {
				return strings.Contains(fmt.Sprint(c["result"]), `"status":"stored"`) && strings.Contains(fmt.Sprint(c["result"]), "is resolved")
			}
		}
		return false
	})
	time.Sleep(2 * time.Second)
	if rs := kit.RunsOf(t, app, alpha.Id); len(rs) != 2 {
		t.Fatalf("the resolved thread woke: %v", rs)
	}

	// Only a resolved thread reopens; reopened, it is idle until the next message resumes it.
	if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: beta.Id, Action: "reopen"}}); err == nil {
		t.Fatal("reopened a thread that was not resolved")
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: alpha.Id, Action: "reopen"}})
	kit.WaitIdle(t, app, pr.Id, alpha.Id)
	say(alpha.Id, "hello alpha", false)
	stack.Eventually(t, 60*time.Second, "alpha back", func() bool {
		txt := app.Text("thread:" + alpha.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Alpha is back."
	})

	// The coordinator steers gamma's running turn: interrupted, then the new message, and one idle at the end.
	gamma := kit.StartThread(t, app, pr.Id, "start: gamma")
	stack.Eventually(t, 60*time.Second, "gamma steered", func() bool {
		txt := app.Text("thread:" + gamma.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Changed course."
	})
	kit.WaitIdle(t, app, pr.Id, gamma.Id)

	// You steer delta's running turn the same way.
	delta := kit.StartThread(t, app, pr.Id, "start: delta")
	app.Wait("thread:"+delta.Id, 30*time.Second, "delta started", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Delta starting."
	})
	say(delta.Id, "you change course", true)
	stack.Eventually(t, 60*time.Second, "delta steered", func() bool {
		txt := app.Text("thread:" + delta.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Changed course."
	})
	kit.WaitIdle(t, app, pr.Id, delta.Id)
	for _, th := range []*pb.Thread{gamma, delta} {
		// The idle state came on the chat stream; the thread's own stream may be a moment behind.
		stack.Eventually(t, 30*time.Second, th.Title+" finished", func() bool {
			for _, ev := range app.Events("thread:" + th.Id) {
				if ev.GetThreadFinished() != nil {
					return true
				}
			}
			return false
		})
		n := 0
		for _, ev := range app.Events("thread:" + th.Id) {
			if ev.GetThreadFinished() != nil {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("%s went idle %d times", th.Title, n)
		}
		for _, txt := range app.Text("thread:" + th.Id) {
			if strings.HasSuffix(txt, "slow end.") {
				t.Fatalf("%s finished its old turn: %q", th.Title, txt)
			}
		}
	}
	if n := len(kit.Calls(all(), "interrupted")); n != 2 {
		t.Fatalf("%d turns interrupted", n)
	}
}
