package agents

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// cut waits until a proxy has ended the connection it was told to.
func (y *durable) cut(done <-chan struct{}) {
	y.t.Helper()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		y.t.Fatal("no connection carried so much")
	}
}

// whole is that a thread has all of its work on a computer, and that nobody was told of any that is lost.
func (y *durable) whole(th *pb.Thread, m *stack.Machine, file, want string) {
	y.t.Helper()
	if got := has(m, th, file); got != want || want == "" {
		y.t.Errorf("%s on %s has %d bytes, not the %d it had", file, m.Name, len(got), len(want))
	}
	lost := func(ev *pb.StreamEvent) bool {
		return strings.Contains(ev.GetQuietLine().GetText(), "could not be restored")
	}
	if slices.ContainsFunc(y.app.Events("thread:"+th.Id), lost) {
		y.t.Error("the thread says that its work could not be restored")
	}
}

const workerHeavy = `{"rules":[
 {"match":["look at it"],"steps":[{"text":"I have it."}]},
 {"match":["start: heavy"],"steps":[
   {"tool":"Bash","input":{"command":"head -c 2000000 /dev/urandom > work.bin","description":"Make it"}},{"text":"It is there."}]}
]}`

// The connection breaks while the next computer fetches a thread's work, which is fetched again: the thread goes on with
// all of it.
func TestSavedWorkIsFetchedAgain(t *testing.T) {
	y := newDurableFor(t, 2*time.Second, stack.MachineOpts{Scenario: workerHeavy})
	th, p := y.starts("start: heavy")
	p.waits(1)
	y.saved(1)
	other := y.other(workerHeavy)
	cut := other.Behind(y.b).CutAt(1 << 20)
	y.box.PowerCut()
	p.sends("look at it")
	y.cut(cut)
	p.reads("I have it.")
	y.whole(th, other, "work.bin", has(y.box, th, "work.bin"))
}

// The connection breaks while a turn's work is saved, and the daemon is killed before it can try again. The next one
// saves it, and it is what the thread goes on with elsewhere.
func TestTheNewestWorkIsWhatGoesOn(t *testing.T) {
	y := newDurableFor(t, 2*time.Second, stack.MachineOpts{Scenario: workerHeavy})
	cut := y.box.Behind(y.b).CutAt(1 << 20)
	th, p := y.starts("start: heavy")
	p.waits(1)
	y.cut(cut)
	y.box.Proc.Kill()
	y.box.Run()
	y.saved(1)
	other := y.other(workerHeavy)
	y.box.PowerCut()
	p.sends("look at it")
	p.reads("I have it.")
	y.whole(th, other, "work.bin", has(y.box, th, "work.bin"))
}

const workerAlong = `{"rules":[
 {"match":["start: along","another computer"],"steps":[{"text":"I have it all."}]},
 {"match":["start: along"],"steps":[
   {"text":"I begin."},{"tool":"Bash","input":{"command":"echo half > half.txt; echo wrote it","description":"Write it"}},
   {"sleep_ms":60000},{"text":"never"}]}
]}`

// A project may not use a computer any more, in the middle of a turn there. The thread goes on elsewhere with all that
// was done until then, also in the turn that did not end.
func TestAThreadTakesItsNewestWorkAlong(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerAlong})
	th, p := y.starts("start: along")
	p.did("wrote it")
	other := y.other(workerAlong)
	pr := y.app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects()[0]
	y.app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{
		Id: pr.Id, Name: pr.Name, Repos: pr.Repos, Icon: pr.Icon, Color: pr.Color,
		RevokeMachines: []string{kit.RunsOf(t, y.app, th.Id)[0].Machine},
	}})
	p.reads("I have it all.")
	y.says(th, 2, "I begin.", "I have it all.")
	y.whole(th, other, "half.txt", "half\n")
}
