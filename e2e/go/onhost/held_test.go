package onhost

import (
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerHeld = `{"rules":[
 {"match":["the held words"],"steps":[{"text":"Got the held words."}]},
 {"match":["start: wait"],"steps":[{"text":"Waiting."},{"sleep_ms":120000},{"text":"never"}]}
]}`

// T3.1: a message for a run whose computer is away is held in the records of the computer that holds the project.
// That computer's daemon restarts (and its project side with it) while the message waits; when the run's computer
// is back after a power cut, its run is found gone and the thread starts again with the message.
func TestAHeldMessageSurvivesARestart(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{MoveAfter: 10 * time.Minute})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox", "projects")
	host := b.StartCoordinator(kit.CoordStart)
	worker := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerHeld})
	pr := onHost(t, app, "Held")
	th := kit.StartThread(t, app, pr.Id, "start: wait")
	ts := "thread:" + th.Id
	stack.Eventually(t, 30*time.Second, "the run waits", func() bool { return slices.Contains(app.Text(ts), "Waiting.") })

	worker.PowerCut()
	stack.Eventually(t, 20*time.Second, "alpha is away", func() bool { return !machine(t, app, "alpha").Online })
	// The computer that holds the project hears it from the broker's next mirror, a heartbeat later.
	time.Sleep(3 * time.Second)
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "the held words"}})
	schema := host.RecordsSchema()
	held := func() string {
		return b.Strings(`SELECT ((SELECT count(*) FROM `+schema+`.held_inputs) + (SELECT count(*) FROM `+schema+`.agent_mail WHERE agent = $1))::text`, th.Id)[0]
	}
	stack.Eventually(t, 10*time.Second, "the message held in the records", func() bool { return held() == "1" })

	// While the computer says hello again the list may not have the project yet.
	state := func() string {
		for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
			if p.Id == pr.Id {
				return p.CoordinatorState
			}
		}
		return ""
	}
	host.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "the project is away", func() bool { return state() != "ready" })
	host.Run()
	stack.Eventually(t, 30*time.Second, "the project is ready again", func() bool { return state() == "ready" })
	worker.Run()
	stack.Eventually(t, 60*time.Second, "the agent got the held message", func() bool {
		return slices.Contains(app.Text(ts), "Got the held words.")
	})
	if n := held(); n != "0" {
		t.Fatalf("%s messages still held after the agent got it", n)
	}
	time.Sleep(3 * time.Second)
	n := 0
	for _, text := range app.Text(ts) {
		if text == "Got the held words." {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("the held message reached the agent %d times: %q", n, app.Text(ts))
	}
}
