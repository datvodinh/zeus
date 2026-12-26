package computers

import (
	"strings"
	"testing"
	"unicode/utf8"

	pb "example.com/app/shared/gen/protocolv1"
)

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
		{Harness: "grok-build", State: "no", Starts: true},
	})
	want := []struct {
		harness, state, kind string
		starts               bool
	}{
		{"codex", "yes", "subscription", false},
		{"gemini-cli", "unknown", "", false},
		{"claude-code", "no", "", false},
		{"opencode", "yes", "", false},
		{"grok-build", "no", "", true},
	}
	if len(got) != len(want) {
		t.Fatalf("%d rows kept, want %d: %v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Harness != w.harness || got[i].State != w.state || got[i].Kind != w.kind || got[i].Starts != w.starts {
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
