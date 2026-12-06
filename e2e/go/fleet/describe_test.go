package fleet

import (
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A computer says what it has (processor, memory, disk) when it joins and how busy it is with each heartbeat; you say
// what it is for, when you add it and later on its page, and give it labels. What you wrote stays when the daemon
// starts again, and a label that is not key=value is refused.
func TestAComputerSaysWhatItHasAndYouSayWhatItIsFor(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	code := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "render-box", Role: "computer", Description: "Renders video overnight"}}).GetSetupCode().Code
	m := b.PairPending(stack.MachineOpts{Name: "render-box", Role: "computer"}, code)
	b.ApprovePairing(app, "render-box")
	if err := m.PairWait(30 * time.Second); err != nil {
		t.Fatalf("pair: %v\n%s", err, m.PairOutput())
	}
	m.Run()
	view := func() *pb.Machine {
		for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if mc.Name == "render-box" {
				return mc
			}
		}
		t.Fatal("no machine render-box")
		return nil
	}
	// The load comes with the first heartbeat, just after the hello.
	stack.Eventually(t, 20*time.Second, "render-box online with its load", func() bool {
		v := view()
		return v.Online && v.Load != nil
	})
	v := view()
	if h := v.Hardware; h.GetCores() < 1 || h.GetMemoryBytes() <= 0 || h.GetDiskBytes() <= 0 {
		t.Fatalf("hardware %v: want cores, memory and disk", h)
	}
	if l := v.Load; l.Memory <= 0 || l.Memory > 1 || l.Cpu > 1 || l.DiskFreeBytes <= 0 || l.DiskFreeBytes > v.Hardware.DiskBytes {
		t.Fatalf("load %v with disk %d", l, v.Hardware.DiskBytes)
	}
	if v.Description != "Renders video overnight" {
		t.Fatalf("description %q, want the one given with the setup code", v.Description)
	}

	desc := "  Renders video; has the big disk  "
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{
		Machine: v.Id, Decision: "update", Description: &desc, Labels: &pb.MachineLabels{Labels: []string{"room=studio", " gpu=yes ", "room=studio", ""}},
	}})
	want := []string{"room=studio", "gpu=yes"}
	check := func(when string) {
		t.Helper()
		v := view()
		if v.Description != "Renders video; has the big disk" || !slices.Equal(v.Labels, want) {
			t.Fatalf("%s: description %q, labels %v", when, v.Description, v.Labels)
		}
		if v.Hardware.GetCores() < 1 {
			t.Fatalf("%s: hardware %v", when, v.Hardware)
		}
	}
	check("after the update")
	app.Wait("fleet", 10*time.Second, "the update on the fleet stream", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.GetName() == "render-box" && slices.Equal(c.Machine.Labels, want)
	})

	// Labels alone leave the description, and the other way round.
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: v.Id, Decision: "update", Labels: &pb.MachineLabels{Labels: want}}})
	check("after labels alone")
	for _, bad := range [][]string{{"no-equals"}, {"=value"}, {"k=" + string(make([]byte, 80))}} {
		if _, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: v.Id, Decision: "update", Labels: &pb.MachineLabels{Labels: bad}}}); err == nil {
			t.Fatalf("labels %q were taken", bad)
		}
	}
	long := string(make([]rune, 501))
	if _, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: v.Id, Decision: "update", Description: &long}}); err == nil {
		t.Fatal("a description of 501 characters was taken")
	}
	check("after the refused updates")

	// The daemon's next hello rewrites what it reports and keeps what you wrote.
	m.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "render-box offline", func() bool { return !view().Online })
	if view().Load != nil {
		t.Fatal("a computer that is off still shows a load")
	}
	m.Run()
	stack.Eventually(t, 20*time.Second, "render-box online again", func() bool { return view().Online })
	check("after the daemon started again")
}
