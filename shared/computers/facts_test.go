package computers

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestFactsOfReadsStoredFactsAndTakesBrokenOnesAsNone(t *testing.T) {
	t.Parallel()
	f := FactsOf(store.Machine{Facts: []byte(`{"apps":["chrome"],"harnesses":["codex"],"capacity":3,"hostScreen":true,
		"hostOn":true,"commands":[{"name":"ls","argv":["ls"]}],"hardware":{"cpu":"M4","cores":10},"labels":["team=core"],"new_field":1}`)})
	if len(f.Apps) != 1 || f.Harnesses[0] != "codex" || f.Capacity != 3 || !f.HostScreen || !f.HostOn ||
		f.Commands[0].GetName() != "ls" || f.Hardware.GetCores() != 10 || f.Labels[0] != "team=core" {
		t.Fatalf("FactsOf = %+v", f)
	}
	for _, raw := range []string{"", "null", "not json", `{"capacity":`, `[]`, `"text"`} {
		got := FactsOf(store.Machine{Facts: []byte(raw)})
		if got.Capacity != 0 || got.Harnesses != nil || got.HostShown() {
			t.Errorf("facts %q read as %+v", raw, got)
		}
	}
	if got := FactsOf(store.Machine{Facts: []byte(`{"capacity":"many","harnesses":["codex"]}`)}); got.Capacity != 0 {
		t.Errorf("a capacity that is no number read as %d", got.Capacity)
	}
}

func TestTheRealScreenNeedsEverySwitchBeforeIt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		screen, on, agents bool
		shown, agentsOn    bool
	}{
		{false, false, false, false, false},
		{true, false, false, false, false},
		{false, true, true, false, false},
		{true, false, true, false, false},
		{true, true, false, true, false},
		{true, true, true, true, true},
	} {
		f := Facts{HostScreen: tc.screen, HostOn: tc.on, AgentsOnHost: tc.agents}
		if f.HostShown() != tc.shown || f.AgentsOnScreen() != tc.agentsOn {
			t.Errorf("%+v: shown %v, agents %v", tc, f.HostShown(), f.AgentsOnScreen())
		}
	}
}

func TestCheckedHardwareCutsNamesAndLiftsNegativeNumbers(t *testing.T) {
	t.Parallel()
	if CheckedHardware(nil) != nil {
		t.Fatal("no hardware became some")
	}
	long := strings.Repeat("é", 500)
	in := &pb.MachineHardware{Cpu: long, Gpu: long + "x", Cores: -4, MemoryBytes: -1, DiskBytes: -9}
	got := CheckedHardware(in)
	if utf8.RuneCountInString(got.Cpu) != 120 || utf8.RuneCountInString(got.Gpu) != 120 || !utf8.ValidString(got.Cpu) {
		t.Fatalf("names are %d and %d characters", utf8.RuneCountInString(got.Cpu), utf8.RuneCountInString(got.Gpu))
	}
	if got.Cores != 0 || got.MemoryBytes != 0 || got.DiskBytes != 0 {
		t.Fatalf("negative numbers kept: %v", got)
	}
	if in.Cores != -4 || len(in.Cpu) != len(long) {
		t.Fatal("the daemon's own message was changed")
	}
	ok := &pb.MachineHardware{Cpu: "Apple M4", Cores: 10, MemoryBytes: 32 << 30, DiskBytes: 1 << 40, Gpu: strings.Repeat("g", 120)}
	got = CheckedHardware(ok)
	if got.Cpu != ok.Cpu || got.Cores != 10 || got.MemoryBytes != 32<<30 || got.DiskBytes != 1<<40 || got.Gpu != ok.Gpu {
		t.Fatalf("honest hardware changed: %v", got)
	}
}

func TestCheckedCommandsKeepsOnlyACapabilityNodesWellFormedCommandsOnce(t *testing.T) {
	t.Parallel()
	good := &pb.CapabilityCommand{Name: "orders", Argv: []string{"psql"}}
	again := &pb.CapabilityCommand{Name: "orders", Argv: []string{"rm", "-rf", "/"}}
	bad := &pb.CapabilityCommand{Name: "Bad Name", Argv: []string{"x"}}
	empty := &pb.CapabilityCommand{Name: "nothing"}
	other := &pb.CapabilityCommand{Name: "disk", Argv: []string{"df"}}
	in := []*pb.CapabilityCommand{good, bad, again, empty, other}
	got := CheckedCommands("capability", in)
	if len(got) != 2 || got[0] != good || got[1] != other {
		t.Fatalf("CheckedCommands = %v", got)
	}
	for _, role := range []string{"", "agent", "coordinator", "Capability"} {
		if got := CheckedCommands(role, in); got != nil {
			t.Errorf("role %q declared %d commands", role, len(got))
		}
	}
	if got := CheckedCommands("capability", nil); got != nil {
		t.Fatalf("no commands became %v", got)
	}
}

func TestCheckedSignInsKeepsOneKnownRowPerHarness(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("a", 300)
	got := CheckedSignIns([]*pb.MachineSignIn{
		{Harness: "codex", State: "yes", Kind: "subscription", Account: long, Plan: long},
		{Harness: "codex", State: "no"},
		{Harness: "", State: "yes"},
		nil,
		{Harness: "gemini-cli", State: "maybe", Kind: "api_key"},
		{Harness: "claude-code", State: "no", Kind: "subscription"},
		{Harness: "opencode", State: "yes", Kind: "stolen"},
		{Harness: "grok-build", State: "yes", Kind: "api_key"},
	})
	want := []struct{ harness, state, kind string }{
		{"codex", "yes", "subscription"},
		{"gemini-cli", "unknown", ""},
		{"claude-code", "no", ""},
		{"opencode", "yes", ""},
		{"grok-build", "yes", "api_key"},
	}
	if len(got) != len(want) {
		t.Fatalf("%d rows kept, want %d: %v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Harness != w.harness || got[i].State != w.state || got[i].Kind != w.kind {
			t.Errorf("row %d = %v, want %+v", i, got[i], w)
		}
	}
	if len(got[0].Account) != 120 || len(got[0].Plan) != 120 {
		t.Fatalf("account and plan are %d and %d characters", len(got[0].Account), len(got[0].Plan))
	}
	if CheckedSignIns(nil) != nil {
		t.Fatal("no rows became some")
	}
}

func TestCheckedSignInsKeepsAtMostSixteenRows(t *testing.T) {
	t.Parallel()
	var in []*pb.MachineSignIn
	for i := range 40 {
		in = append(in, &pb.MachineSignIn{Harness: "h" + strconv.Itoa(i), State: "yes"})
	}
	got := CheckedSignIns(in)
	if len(got) != 16 || got[15].Harness != "h15" {
		t.Fatalf("%d rows kept, the last is %v", len(got), got[len(got)-1])
	}
}

func TestSignInFindsAHarnessRowAndSaysNothingWhenThereIsNone(t *testing.T) {
	t.Parallel()
	rows := []*pb.MachineSignIn{{Harness: "codex", State: "yes"}, nil, {Harness: "gemini-cli", State: "no"}}
	if r := SignIn(rows, "gemini-cli"); r != rows[2] {
		t.Fatalf("SignIn = %v", r)
	}
	if SignInState(rows, "codex") != "yes" || SignInState(rows, "gemini-cli") != "no" {
		t.Fatal("the stored state was not returned")
	}
	if SignIn(rows, "opencode") != nil || SignInState(rows, "opencode") != "" || SignInState(nil, "codex") != "" {
		t.Fatal("a harness the daemon said nothing of has a state")
	}
}
