package gateway

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestASetupListIsBoundedAndKeyed(t *testing.T) {
	t.Parallel()
	var many []*pb.SetupItem
	for range 20 {
		many = append(many, &pb.SetupItem{Key: "service", Title: strings.Repeat("x", 5000), Command: "run"})
	}
	got := checkedSetup(append([]*pb.SetupItem{{Title: "no key"}, nil}, many...))
	if len(got) != maxSetupItems || len(got[0].Title) != maxSetupText || got[0].Key != "service" || got[0].Command != "run" {
		t.Fatalf("%d items, first %q", len(got), got[0])
	}
	if checkedSetup(nil) != nil {
		t.Fatal("no list became one")
	}
}

// A heartbeat that carries no list, or the list the broker already keeps, changes nothing and tells no one: the
// broker reads nothing for it.
func TestAHeartbeatWithTheSameSetupListTellsNoOne(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	s := r.daemons(DaemonConfig{})
	d := computers.NewMachine("m_1", "one", &fakeLink{})
	items := []*pb.SetupItem{{Key: "service", Title: "It won't come back after a reboot"}}
	d.SetSetup(checkedSetup(items))
	s.setup(context.Background(), d, nil)
	s.setup(context.Background(), d, &pb.MachineSetup{Items: items})
	if got := d.Setup(); len(got) != 1 || got[0].Key != "service" {
		t.Fatalf("kept %v", got)
	}
}
