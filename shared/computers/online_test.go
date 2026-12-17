package computers

import (
	"sync"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestOnlineIsSafeUnderConcurrentUse(t *testing.T) {
	t.Parallel()
	o := NewOnline()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			id := string(rune('a' + i%3))
			for range 200 {
				m := NewMachine(id, id, nil)
				o.Add(m)
				m.Seen()
				m.SetLoad(&pb.MachineLoad{})
				_ = o.All()
				_ = o.Is(id)
				_, _ = o.AwayFor(id)
				o.Remove(m)
			}
		})
	}
	wg.Wait()
	if n := len(o.All()); n != 0 {
		t.Fatalf("%d sessions left after each was removed", n)
	}
}

func TestMachineRemembersWhenItSpokeAndItsLastLoad(t *testing.T) {
	t.Parallel()
	before := time.Now()
	m := NewMachine("m", "mac", nil)
	if m.Connected.Before(before) || !m.LastSeen().Equal(m.Connected) {
		t.Fatalf("connected %v, last seen %v", m.Connected, m.LastSeen())
	}
	if m.Load() != nil {
		t.Fatal("a computer that said nothing has a load")
	}
	m.Seen()
	if m.LastSeen().Before(m.Connected) {
		t.Fatal("LastSeen went backwards")
	}
	load := &pb.MachineLoad{}
	m.SetLoad(load)
	m.SetLoad(nil)
	if m.Load() != load {
		t.Fatal("a heartbeat without a load wiped the last one")
	}
}

// A computer's Finish setup list is kept with its session and reported as changed only when it differs.
func TestSetSetupSaysWhenTheListChanged(t *testing.T) {
	t.Parallel()
	m := NewMachine("m_1", "box", nil)
	if m.Setup() != nil || m.SetSetup(nil) {
		t.Fatal("a new session has a list, or an empty one changed it")
	}
	svc := []*pb.SetupItem{{Key: "service", Title: "It won't come back after a reboot"}}
	if !m.SetSetup(svc) || len(m.Setup()) != 1 {
		t.Fatal("the first item was not taken as a change")
	}
	if m.SetSetup([]*pb.SetupItem{{Key: "service", Title: "It won't come back after a reboot"}}) {
		t.Fatal("the same list again was taken as a change")
	}
	if !m.SetSetup([]*pb.SetupItem{{Key: "service", Title: "It won't come back after a reboot", Command: "x"}}) || !m.SetSetup(nil) || m.Setup() != nil {
		t.Fatal("a changed or emptied list was not taken as a change")
	}
}
