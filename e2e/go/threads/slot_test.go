package threads

import (
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerSlow = `{"rules":[
 {"match":["start: slow"],"steps":[{"text":"Working on it."},{"sleep_ms":60000},{"text":"never"}]}
]}`

// With one thread at once per subscription, a second thread waits for the slot. Pausing the first frees it, and the
// waiting thread starts without anything else having to happen.
func TestPausingAThreadStartsTheOneWaitingForItsSlot(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Slots")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerSlow})
	// One harness only, so the second thread cannot start on another subscription.
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: m.Id, Decision: "update", Harnesses: []string{"claude-code"}}})
	}
	kit.SaveSettings(app, func(st *pb.Settings) { st.MaxParallelPerSubscription = 1 })

	one := kit.StartThread(t, app, pr.Id, "start: slow one")
	app.Wait("thread:"+one.Id, 20*time.Second, "first thread's words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	two := kit.StartThread(t, app, pr.Id, "start: slow two")
	time.Sleep(time.Second)
	if n := activeRuns(kit.RunsOf(t, app, two.Id)); n != 0 {
		t.Fatalf("the second thread runs while the slot is taken: %v", kit.RunsOf(t, app, two.Id))
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: one.Id, Action: "pause"}})
	app.Wait("thread:"+two.Id, 20*time.Second, "second thread's words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
}
