package computers

import (
	"context"
	"sync"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestAddReturnsTheSessionItReplaces(t *testing.T) {
	t.Parallel()
	o := NewOnline()
	first, second := NewMachine("m", "mac", nil), NewMachine("m", "mac", nil)
	if prev := o.Add(first); prev != nil {
		t.Fatalf("the first session replaced %v", prev)
	}
	if prev := o.Add(first); prev != nil {
		t.Fatalf("adding a session again replaced itself: %v", prev)
	}
	if prev := o.Add(second); prev != first {
		t.Fatalf("the second session replaced %v, want the first", prev)
	}
	if o.Get("m") != second || !o.Is("m") {
		t.Fatal("the newest session is not the one online")
	}
}

func TestRemoveOfAReplacedSessionLeavesTheNewOneOnline(t *testing.T) {
	t.Parallel()
	o := NewOnline()
	first, second := NewMachine("m", "mac", nil), NewMachine("m", "mac", nil)
	o.Add(first)
	o.Add(second)
	if o.Remove(first) {
		t.Fatal("an older session ending was taken as the computer leaving")
	}
	if !o.Is("m") {
		t.Fatal("the computer went offline")
	}
	if !o.Remove(second) || o.Is("m") || o.Get("m") != nil {
		t.Fatal("the current session ending did not take the computer offline")
	}
	if o.Remove(second) {
		t.Fatal("a session ended twice")
	}
	if o.Remove(NewMachine("never", "x", nil)) {
		t.Fatal("a session that was never added was removed")
	}
}

func TestAwayForIsUnknownForAComputerThatWasNeverHereOrIsBack(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_800_000_000, 0)
	o := NewOnline()
	o.now = func() time.Time { return now }
	if _, ok := o.AwayFor("m"); ok {
		t.Fatal("a computer that was never here is away")
	}
	m := NewMachine("m", "mac", nil)
	o.Add(m)
	if _, ok := o.AwayFor("m"); ok {
		t.Fatal("a connected computer is away")
	}
	o.Remove(m)
	now = now.Add(90 * time.Second)
	if d, ok := o.AwayFor("m"); !ok || d != 90*time.Second {
		t.Fatalf("AwayFor = %v, %v", d, ok)
	}
	o.Add(NewMachine("m", "mac", nil))
	if _, ok := o.AwayFor("m"); ok {
		t.Fatal("a computer that came back is still away")
	}
}

func TestAllListsEveryConnectedSessionOnce(t *testing.T) {
	t.Parallel()
	o := NewOnline()
	if got := o.All(); got == nil || len(got) != 0 {
		t.Fatalf("All on nothing = %#v", got)
	}
	a, b, gone := NewMachine("a", "a", nil), NewMachine("b", "b", nil), NewMachine("c", "c", nil)
	o.Add(a)
	o.Add(b)
	o.Add(gone)
	o.Remove(gone)
	got := o.All()
	if len(got) != 2 || got[0] == got[1] || (got[0] != a && got[0] != b) || (got[1] != a && got[1] != b) {
		t.Fatalf("All = %v", got)
	}
}

func TestWaitReturnsNilWhenTheComputerDoesNotConnectInTime(t *testing.T) {
	t.Parallel()
	o := NewOnline()
	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan *Machine, 1)
	go func() { got <- o.Wait(ctx, "m") }()
	o.Add(NewMachine("other", "other", nil))
	cancel()
	if d := <-got; d != nil {
		t.Fatalf("Wait gave %v for a computer that never connected", d)
	}
}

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
