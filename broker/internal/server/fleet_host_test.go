package server

import (
	"encoding/json"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestAMachineYouAddMayDoEverythingItCan(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		screen *pb.MachineScreen
		want   bool
	}{
		"one that shows its screen":      {&pb.MachineScreen{Host: true}, true},
		"one that has no screen to show": {nil, false},
	} {
		var f computers.Facts
		if err := json.Unmarshal(pairHost{}.Facts("computer", "", &pb.Machine{Screen: c.screen}), &f); err != nil {
			t.Fatal(err)
		}
		if f.HostShown() != c.want || f.AgentsOnScreen() != c.want {
			t.Errorf("%s: you %v, agents %v, want %v", name, f.HostShown(), f.AgentsOnScreen(), c.want)
		}
		if f.HostScripts {
			t.Errorf("%s: its scripts run without a sandbox, which nobody allowed", name)
		}
	}
}
