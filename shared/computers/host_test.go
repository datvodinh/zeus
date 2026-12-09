package computers

import (
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestCanHost(t *testing.T) {
	t.Parallel()
	facts := []byte(`{"harnesses":["codex","claude-code"]}`)
	hosts := []string{"claude-code", "opencode"}
	cases := []struct {
		name string
		m    store.Machine
		want []string
		ok   bool
		why  string
	}{
		{"approved with a host harness", store.Machine{Status: "approved", Role: "agent", Facts: facts}, hosts, true, ""},
		{"a coordinator-only computer", store.Machine{Status: "approved", Role: RoleCoordinator, Facts: facts}, hosts, true, ""},
		{"waiting for approval", store.Machine{Status: "pending", Role: "agent", Facts: facts}, hosts, false, ""},
		{"revoked", store.Machine{Status: "revoked", Role: "agent", Facts: facts}, hosts, false, ""},
		{"a capability node", store.Machine{Status: "approved", Role: "capability", Facts: facts}, hosts, false, "capability"},
		{"a capability node with no agent", store.Machine{Status: "approved", Role: "capability"}, hosts, false, "capability"},
		{"none of the host harnesses", store.Machine{Status: "approved", Role: "agent", Facts: facts}, []string{"gemini-cli"}, false, "no_agent"},
		{"no harness at all", store.Machine{Status: "approved", Role: "agent", Facts: []byte(`{}`)}, hosts, false, "no_agent"},
		{"facts that do not parse", store.Machine{Status: "approved", Role: "agent", Facts: []byte(`{`)}, hosts, false, "no_agent"},
		{"no host harnesses asked for", store.Machine{Status: "approved", Role: "agent", Facts: facts}, nil, false, "no_agent"},
		{"pending and no agent", store.Machine{Status: "pending", Role: "agent"}, hosts, false, "no_agent"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ok, why := CanHost(tc.m, tc.want)
			if ok != tc.ok || why != tc.why {
				t.Fatalf("CanHost = %v, %q; want %v, %q", ok, why, tc.ok, tc.why)
			}
		})
	}
}
