package fleet

import (
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func setupOf(app *stack.App, name string) (online bool, items []*pb.SetupItem) {
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == name {
			return m.Online, m.Setup
		}
	}
	return false, nil
}

func item(items []*pb.SetupItem, key string) *pb.SetupItem {
	for _, it := range items {
		if it.Key == key {
			return it
		}
	}
	return nil
}

// A computer started outside a service shows the service item in Machines, with the command this broker's
// address makes; it goes once the daemon runs under a service, and the whole list goes while it is offline.
func TestFinishSetupReachesTheApps(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	m := b.Pair(app, stack.MachineOpts{Name: "finish-box", Role: "code"})

	stack.Eventually(t, 20*time.Second, "the service item", func() bool {
		_, items := setupOf(app, "finish-box")
		svc := item(items, "service")
		return svc != nil && svc.Title == "It won't come back after a reboot" && svc.Command == "curl -fsSL "+b.URL+"/v1/install.sh | sh -s -- --service"
	})
	app.Wait("fleet", 5*time.Second, "the list on the stream", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.GetName() == "finish-box" && item(c.Machine.Setup, "service") != nil
	})

	m.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "offline with no list", func() bool {
		on, items := setupOf(app, "finish-box")
		return !on && len(items) == 0
	})
	m.SetEnv("DAEMON_SERVICE=test")
	m.Run()
	stack.Eventually(t, 20*time.Second, "online under a service, without the service item", func() bool {
		on, items := setupOf(app, "finish-box")
		return on && item(items, "service") == nil
	})
}
