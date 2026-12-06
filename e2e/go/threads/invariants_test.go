package threads

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerAway = `{"rules":[
 {"match":["and one more thing"],"steps":[{"text":"Did the one more thing."}]},
 {"match":["start: held"],"steps":[{"text":"Working on it."},{"sleep_ms":60000},{"text":"never"}]}
]}`

func activeRuns(runs []*pb.Run) (n int) {
	for _, r := range runs {
		if r.State != "finished" && r.State != "failed" {
			n++
		}
	}
	return n
}

// A thread has one active run at a time (docs/engineering/formal/Runs.tla, OneActiveRun). A message that arrives while the run's
// computer is away is held for that run: no second run starts beside it. When the computer stays away the run moves,
// and the held message goes with it.
func TestMessageWhileTheComputerIsAwayStartsNoSecondRun(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{MoveAfter: 6 * time.Second})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Held")
	b.StartCoordinator(kit.CoordStart)
	m1 := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerAway})
	m2 := b.Pair(app, stack.MachineOpts{Name: "beta", Role: "code", Scenario: workerAway})

	th := kit.StartThread(t, app, pr.Id, "start: held")
	app.Wait("thread:"+th.Id, 20*time.Second, "first words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	victim, other := m1, m2
	if kit.RunsOf(t, app, th.Id)[0].MachineName == "beta" {
		victim, other = m2, m1
	}
	victim.Proc.Kill()
	app.Wait("fleet", 10*time.Second, "computer offline", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return ev.Kind == "computer.offline" && c != nil && c.Machine.Name == victim.Name
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "and one more thing"}})
	// Until the run moves there is exactly one active run, and afterwards too.
	end := time.Now().Add(12 * time.Second)
	for time.Now().Before(end) {
		if n := activeRuns(kit.RunsOf(t, app, th.Id)); n > 1 {
			t.Fatalf("%d active runs for one thread: %v", n, kit.RunsOf(t, app, th.Id))
		}
		time.Sleep(200 * time.Millisecond)
	}
	// The run moved once, and the message went with it.
	runs := kit.RunsOf(t, app, th.Id)
	if len(runs) != 2 || runs[1].MachineName != other.Name {
		t.Fatalf("runs %v", runs)
	}
	stack.Eventually(t, 20*time.Second, "the held message reached the new run", func() bool {
		for _, c := range kit.Calls(other.Calls(), "turn") {
			if p, _ := c["prompt"].(string); strings.Contains(p, "and one more thing") {
				return true
			}
		}
		return false
	})
}

const workerLost = `{"rules":[
 {"match":["start: lost","Continue where you stopped"],"steps":[{"text":"Back after the restart."}]},
 {"match":["start: lost"],"steps":[{"text":"Working on it."},{"sleep_ms":60000},{"text":"never"}]}
]}`

// A run the broker shows as running is alive on its computer (docs/engineering/formal/Runs.tla, NoLostRun). A daemon that dies and
// comes back before its runs would move no longer has them: the heartbeat shows that, the lost run fails and the
// thread starts again on the same computer.
func TestRunLostInADaemonRestartStartsAgain(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{MoveAfter: 30 * time.Second})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Lost")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code", Scenario: workerLost})

	th := kit.StartThread(t, app, pr.Id, "start: lost")
	app.Wait("thread:"+th.Id, 20*time.Second, "first words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	m.Proc.Kill()
	m.Run()
	stack.Eventually(t, 20*time.Second, "the lost run failed and one new run took over", func() bool {
		runs := kit.RunsOf(t, app, th.Id)
		return len(runs) == 2 && runs[0].State == "failed" && activeRuns(runs) == 1
	})
	kit.WaitFinished(t, app, th.Id, 1)
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Back after the restart." {
		t.Fatalf("texts %q", txt)
	}
}
