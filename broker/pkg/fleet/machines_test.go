package fleet

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"example.com/app/shared/common"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestAllowedHarnessesNarrowsWhatAComputerHasByWhatYouAllowed(t *testing.T) {
	t.Parallel()
	has := []string{"claude-code", "codex", "script"}
	cases := []struct {
		name    string
		allowed []string
		has     []string
		want    []string
	}{
		{"nothing chosen allows every harness it has", nil, has, has},
		{"an empty choice is no choice", []string{}, has, has},
		{"only the chosen ones, and scripts always", []string{"codex"}, has, []string{"codex", "script"}},
		{"a chosen harness the computer lacks is not added", []string{"grok-build"}, has, []string{"script"}},
		{"a computer with none has none", []string{"codex"}, nil, nil},
		{"the computer's order is kept", []string{"codex", "claude-code"}, has, has},
	}
	for _, c := range cases {
		if got := allowedHarnesses(store.Machine{Allowed: c.allowed}, c.has); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestMachinePBActivityFollowsOnlineAndRuns(t *testing.T) {
	t.Parallel()
	cases := []struct {
		online  bool
		running int
		want    string
	}{
		{false, 0, "off"},
		{false, 3, "off"},
		{true, 0, "idle"},
		{true, 1, "work"},
	}
	for _, c := range cases {
		got := machinePB(store.Machine{ID: "m_1"}, c.online, c.running, pgval.Tsz(time.Time{}))
		if got.Activity != c.want || got.Online != c.online {
			t.Errorf("online=%v running=%d: activity %q online %v, want %q", c.online, c.running, got.Activity, got.Online, c.want)
		}
	}
}

func TestMachinePBShowsTheRowAndItsFacts(t *testing.T) {
	t.Parallel()
	seen := time.UnixMilli(1_700_000_000_000)
	last := time.UnixMilli(1_700_000_500_000)
	m := store.Machine{
		ID: "m_1", Name: "box", Role: "computer", Os: "linux", Arch: "arm64", Status: "approved", Version: "1.2.3",
		LastSeen: pgval.Tsz(seen), Allowed: []string{"codex"}, PublicKey: []byte("a 32-byte ed25519 public key...."),
		Facts: []byte(`{"apps":["chrome"],"harnesses":["claude-code","codex","script"],"repos":["acme/api"],"sandbox":true,
			"desktops":true,"hostScripts":true,"hostScreen":true,"hostOn":true,"agentsOnHost":true,"editor":true,
			"description":"the build box","labels":["team=infra"],"hardware":{"cpu":"M4","cores":10}}`),
	}
	got := machinePB(m, true, 0, pgval.Tsz(last))
	if got.Id != "m_1" || got.Name != "box" || got.Role != "computer" || got.Os != "linux" || got.Arch != "arm64" ||
		got.Status != "approved" || got.Version != "1.2.3" {
		t.Fatalf("the row is shown as %v", got)
	}
	if got.LastSeenMs != seen.UnixMilli() || got.LastActiveMs != last.UnixMilli() {
		t.Fatalf("last seen %d, last active %d", got.LastSeenMs, got.LastActiveMs)
	}
	if !slices.Equal(got.Harnesses, []string{"codex", "script"}) {
		t.Fatalf("harnesses are %v, want only the allowed ones", got.Harnesses)
	}
	if !slices.Equal(got.Apps, []string{"chrome"}) || !slices.Equal(got.Repos, []string{"acme/api"}) || !slices.Equal(got.Labels, []string{"team=infra"}) {
		t.Fatalf("apps %v repos %v labels %v", got.Apps, got.Repos, got.Labels)
	}
	if !got.Sandbox || !got.HostScripts || !got.Editor || got.Description != "the build box" {
		t.Fatalf("facts are shown as %v", got)
	}
	want := &pb.MachineScreen{Sandbox: true, Host: true, HostOn: true, AgentsOnHost: true}
	if !reflect.DeepEqual(got.Screen.String(), want.String()) {
		t.Fatalf("screen is %v, want %v", got.Screen, want)
	}
	if got.Hardware.GetCpu() != "M4" || got.Hardware.GetCores() != 10 {
		t.Fatalf("hardware is %v", got.Hardware)
	}
	if want := common.MachineFingerprint(m.PublicKey); want == "" || got.Fingerprint != want {
		t.Fatalf("fingerprint %q, want %q", got.Fingerprint, want)
	}
}

func TestMachinePBOfBrokenFactsShowsTheRowWithout(t *testing.T) {
	t.Parallel()
	for _, facts := range []string{"", "{", `"a string"`, `{"harnesses":"not a list"}`, "null"} {
		got := machinePB(store.Machine{ID: "m_1", Name: "box", Facts: []byte(facts)}, false, 0, pgval.Tsz(time.Time{}))
		if got.Id != "m_1" || got.Name != "box" || got.Screen == nil {
			t.Errorf("facts %q: %v", facts, got)
		}
	}
}

func TestMachinePBHidesTheHostScreenSwitchesUntilTheScreenIsThereAndOn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		facts          string
		hostOn, agents bool
	}{
		{`{"hostScreen":false,"hostOn":true,"agentsOnHost":true}`, false, false},
		{`{"hostScreen":true,"hostOn":false,"agentsOnHost":true}`, false, false},
		{`{"hostScreen":true,"hostOn":true,"agentsOnHost":false}`, true, false},
		{`{"hostScreen":true,"hostOn":true,"agentsOnHost":true}`, true, true},
	}
	for _, c := range cases {
		got := machinePB(store.Machine{Facts: []byte(c.facts)}, true, 0, pgval.Tsz(time.Time{})).Screen
		if got.HostOn != c.hostOn || got.AgentsOnHost != c.agents {
			t.Errorf("%s: host on %v, agents %v", c.facts, got.HostOn, got.AgentsOnHost)
		}
	}
}
