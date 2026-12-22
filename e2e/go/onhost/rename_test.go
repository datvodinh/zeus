package onhost

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerRenamed = `{"rules":[{"match":["start: renamed"],"steps":[{"text":"Done."}]}]}`

// You rename a computer after it joined: the fleet shows it at once, a run that starts there carries it while the
// daemon stays on the connection it opened under the old name, and its next hello keeps it. An empty name or one
// over 64 characters is refused and changes nothing.
func TestYouRenameAComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "old-box", Role: "code", Scenario: workerRenamed})
	pr := onHost(t, app, "Renamed")
	list := func() []*pb.Machine {
		return app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines()
	}
	var id string
	for _, mc := range list() {
		if mc.Name == "old-box" {
			id = mc.Id
		}
	}
	byID := func() *pb.Machine {
		for _, mc := range list() {
			if mc.Id == id {
				return mc
			}
		}
		t.Fatalf("no machine %q", id)
		return nil
	}

	name := "  Studio Mac  "
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: id, Decision: "update", Name: &name}})
	if got := byID().Name; got != "Studio Mac" {
		t.Fatalf("name %q after the rename, want it trimmed", got)
	}
	app.Wait("fleet", 10*time.Second, "the rename on the fleet stream", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.GetId() == id && c.Machine.GetName() == "Studio Mac"
	})
	for _, bad := range []string{"", "   ", strings.Repeat("x", 65), "two\nlines"} {
		if _, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: id, Decision: "update", Name: &bad}}); err == nil {
			t.Fatalf("name %q was taken", bad)
		}
	}
	desc := "The one in the studio"
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: id, Decision: "update", Description: &desc}})
	if got := byID().Name; got != "Studio Mac" {
		t.Fatalf("name %q after the refused renames and a description alone, want Studio Mac", got)
	}

	th := kit.StartThread(t, app, pr.Id, "start: renamed")
	kit.WaitFinished(t, app, th.Id, 1)
	// A run that started names the computer from its session (on the broker, then mirrored to the computer that
	// holds the project), not from its row.
	ev := app.Wait("thread:"+th.Id, 10*time.Second, "run running", func(ev *pb.StreamEvent) bool { return ev.GetRunPlaced().GetRun().GetState() == "running" })
	if got := ev.GetRunPlaced().Run.MachineName; got != "Studio Mac" {
		t.Fatalf("the run is running on %q, want the new name", got)
	}

	m.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "offline", func() bool { return !byID().Online })
	m.Run()
	stack.Eventually(t, 20*time.Second, "online again", func() bool { return byID().Online })
	if got := byID().Name; got != "Studio Mac" {
		t.Fatalf("name %q after the daemon started again", got)
	}
}
