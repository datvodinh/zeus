package agents

import (
	"slices"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestUsableNarrowsWhatAMachineHas(t *testing.T) {
	t.Parallel()
	has := []string{"claude-code", "codex", "script"}
	cases := []struct {
		name    string
		machine store.Machine
		agents  []*pb.Agent
		want    []string
	}{
		{"everything when nothing narrows", store.Machine{Name: "mac"}, nil, has},
		{"only what you allowed there, scripts always", store.Machine{Name: "mac", Allowed: []string{"codex"}}, nil, []string{"codex", "script"}},
		{"an agent that runs elsewhere is left out", store.Machine{Name: "mac"}, []*pb.Agent{{Harness: "codex", Machines: []string{"linux"}}}, []string{"claude-code", "script"}},
		{"an agent that runs here stays", store.Machine{Name: "mac"}, []*pb.Agent{{Harness: "codex", Machines: []string{"linux", "mac"}}}, has},
		{"an agent with no list runs anywhere", store.Machine{Name: "mac"}, []*pb.Agent{{Harness: "codex"}}, has},
		{"both narrow", store.Machine{Name: "mac", Allowed: []string{"codex"}}, []*pb.Agent{{Harness: "codex", Machines: []string{"linux"}}}, []string{"script"}},
	}
	for _, c := range cases {
		if got := Usable(c.machine, has, c.agents); !slices.Equal(got, c.want) {
			t.Errorf("%s: Usable = %v, want %v", c.name, got, c.want)
		}
	}
	if got := Usable(store.Machine{}, nil, nil); len(got) != 0 {
		t.Errorf("a machine with nothing can use %v", got)
	}
}
