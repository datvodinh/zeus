package auth

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A workspace beside the first closes once nobody is in it for -workspace-idle (10 minutes by default). Its
// computer coming back opens it at once, and its owner finds it as she left it.
func TestAComputerOpensItsWorkspace(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-workspace-idle=3s"}})
	riley := b.NewBrowser()
	if st, _ := riley.Register("Riley", b.AddWorkspace("Riley's")); st != 200 {
		t.Fatalf("claim the second workspace: %d", st)
	}
	theirs := riley.Open()
	theirs.Subscribe("fleet")
	box := b.Pair(theirs, stack.MachineOpts{Name: "riley-box", Role: "code"})

	time.Sleep(5 * time.Second)
	if strings.Contains(b.Proc.Output(), "workspace closed") {
		t.Fatal("the workspace closed while its owner and its computer were connected")
	}
	theirs.Close()
	box.Proc.Stop()
	stack.Eventually(t, 15*time.Second, "the workspace closes once nobody is in it", func() bool {
		return strings.Contains(b.Proc.Output(), "workspace closed: nobody used it")
	})

	closedAt := len(b.Proc.Output())
	box.Run()
	stack.Eventually(t, 20*time.Second, "riley-box is back", func() bool {
		return strings.Count(box.Proc.Output(), "msg=connected") == 1
	})
	if !strings.Contains(b.Proc.Output()[closedAt:], "workspace open") {
		t.Fatal("the broker does not log that the computer opened its workspace")
	}
	theirs = riley.Open()
	online := false
	for _, m := range theirs.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		online = online || (m.Name == "riley-box" && m.Online)
	}
	if !online {
		t.Fatal("Riley does not see her computer online in the workspace it opened")
	}
}
