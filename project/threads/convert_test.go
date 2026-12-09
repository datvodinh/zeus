package threads

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestNeedsFromJSONReadsStoredNeeds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want *pb.Needs
	}{
		{
			"all fields", `{"kind":"computer","os":"macos","apps":["xcode"],"env":"prod","repo":"a/b","secrets":["k"],"prefer":["mini"],"runtime":"sandbox"}`,
			&pb.Needs{Kind: "computer", Os: "macos", Apps: []string{"xcode"}, Env: "prod", Repo: "a/b", Secrets: []string{"k"}, Prefer: []string{"mini"}, Runtime: "sandbox"},
		},
		{"unknown fields are dropped", `{"kind":"code","later":true}`, &pb.Needs{Kind: "code"}},
		{"empty object", `{}`, &pb.Needs{}},
		{"no bytes", ``, &pb.Needs{}},
		{"not json", `needs`, &pb.Needs{}},
		// What a cut-off record keeps is the decoder's business; it must read as needs all the same.
		{"truncated", `{"kind":"code","env":"pr`, nil},
		{"wrong type", `{"kind":7}`, &pb.Needs{}},
		{"an array", `[1,2]`, &pb.Needs{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := NeedsFromJSON([]byte(c.in))
			if got == nil {
				t.Fatal("NeedsFromJSON returned nil")
			}
			if c.want != nil && !proto.Equal(got, c.want) {
				t.Fatalf("NeedsFromJSON(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestPBShowsTheThreadAsStored(t *testing.T) {
	t.Parallel()
	created := time.UnixMilli(1_700_000_000_000)
	updated := created.Add(time.Minute)
	row := store.Thread{
		ID: "th_1", ProjectID: "p_1", Title: "Fix login", Goal: "Make login work", State: "paused", Reason: PausedByYou, Fix: "resume it",
		Latest: "reading", Needs: []byte(`{"kind":"code","env":"dev"}`), Harness: "codex", Provider: "openai", Model: "gpt",
		ScheduleLabel: "nightly", CreatedAt: pgval.Tsz(created), UpdatedAt: pgval.Tsz(updated), Inbound: "ask", InTurn: true, SignIn: "needed",
		PlanNow: 2, PlanTotal: 5, PlanStep: "write tests", Changes: []byte(`{"files":3,"additions":10,"deletions":4}`),
	}
	want := &pb.Thread{
		Id: "th_1", Project: "p_1", Title: "Fix login", Goal: "Make login work", State: "paused", Reason: PausedByYou, Fix: "resume it",
		Latest: "reading", Needs: &pb.Needs{Kind: "code", Env: "dev"}, Harness: "codex", Provider: "openai", Model: "gpt",
		CreatedMs: created.UnixMilli(), UpdatedMs: updated.UnixMilli(), ScheduleLabel: "nightly", PauseReason: "user", Inbound: "ask",
		Active: true, SignIn: "needed", PlanNow: 2, PlanTotal: 5, PlanStep: "write tests",
		Changes: &pb.Changes{Files: 3, Additions: 10, Deletions: 4},
	}
	if got := PB(row); !proto.Equal(got, want) {
		t.Fatalf("PB = %v\nwant %v", got, want)
	}
}

func TestPBOfAnEmptyRowHasNoTimesAndNoChanges(t *testing.T) {
	t.Parallel()
	got := PB(store.Thread{})
	if got.CreatedMs != 0 || got.UpdatedMs != 0 || got.Changes != nil || got.PauseReason != "" {
		t.Fatalf("PB of an empty row = %v", got)
	}
	if got.Needs == nil {
		t.Fatal("an empty row still has needs to read")
	}
}

func TestPauseReasonSaysWhoPausedTheThread(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name          string
		state, reason string
		want          string
	}{
		{"paused by you", "paused", PausedByYou, "user"},
		{"paused with no computer", "paused", "No computer is online", "no_computer"},
		{"paused with no reason", "paused", "", "no_computer"},
		{"working keeps no pause reason", "working", PausedByYou, ""},
		{"done", "done", "", ""},
		{"failed", "failed", "boom", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := pauseReason(store.Thread{State: c.state, Reason: c.reason}); got != c.want {
				t.Fatalf("pauseReason(%s, %q) = %q, want %q", c.state, c.reason, got, c.want)
			}
		})
	}
}

func TestChangesOfIsNilUnlessFilesChanged(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want *pb.Changes
	}{
		{"nothing stored", ``, nil},
		{"empty object", `{}`, nil},
		{"no files", `{"files":0,"additions":5}`, nil},
		{"not json", `{{`, nil},
		{"truncated", `{"files":2,"addit`, nil},
		{"wrong type", `{"files":"many"}`, nil},
		{"files changed", `{"files":2,"additions":7,"deletions":1,"asOfMs":"99"}`, &pb.Changes{Files: 2, Additions: 7, Deletions: 1, AsOfMs: 99}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := changesOf(store.Thread{Changes: []byte(c.in)})
			if (got == nil) != (c.want == nil) || (got != nil && !proto.Equal(got, c.want)) {
				t.Fatalf("changesOf(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestRunPBShowsTheRunAndItsComputer(t *testing.T) {
	t.Parallel()
	started := time.UnixMilli(1_700_000_000_000)
	got := RunPB(store.Run{
		ID: "r_1", ThreadID: "th_1", MachineID: pgval.PText("m_1"), State: "running", Harness: "codex", Model: "gpt",
		StartedAt: pgval.Tsz(started),
	}, "mini")
	want := &pb.Run{Id: "r_1", Thread: "th_1", Machine: "m_1", MachineName: "mini", State: "running", Harness: "codex", Model: "gpt", StartedMs: started.UnixMilli()}
	if !proto.Equal(got, want) {
		t.Fatalf("RunPB = %v, want %v", got, want)
	}
}

func TestRunPBOfARunWithNoComputerHasNoMachine(t *testing.T) {
	t.Parallel()
	got := RunPB(store.Run{ID: "r_1", MachineID: pgtype.Text{}}, "")
	if got.Machine != "" || got.StartedMs != 0 || got.EndedMs != 0 {
		t.Fatalf("RunPB = %v", got)
	}
}

func TestUsagePBCarriesTheMeterAndWhatRunsAgainstIt(t *testing.T) {
	t.Parallel()
	resets := time.UnixMilli(1_700_000_360_000)
	got := UsagePB(store.UsageMeter{
		Login: "codex:subscription", Provider: "openai", Utilization: 0.4, WindowName: "5h", ResetsAt: pgval.Tsz(resets),
		Status: "limited", SpendTodayUsd: 1.5,
	}, 2, 3, 20)
	want := &pb.Usage{
		Login: "codex:subscription", Provider: "openai", Utilization: 0.4, Window: "5h", ResetsMs: resets.UnixMilli(),
		Status: "limited", Running: 2, MaxParallel: 3, SpendTodayUsd: 1.5, SpendCapUsd: 20,
	}
	if !proto.Equal(got, want) {
		t.Fatalf("UsagePB = %v, want %v", got, want)
	}
}

func TestProviderOfMapsAHarnessToItsProvider(t *testing.T) {
	t.Parallel()
	cases := []struct{ harness, model, want string }{
		{"claude-code", "", "anthropic"},
		{"computer-use", "claude", "anthropic"},
		{"codex", "gpt", "openai"},
		{"gemini-cli", "", "google"},
		{"grok-build", "", "xai"},
		{"opencode", "moonshot/kimi", "moonshot"},
		{"opencode", "a/b/c", "a"},
		{"opencode", "kimi", "opencode"},
		{"opencode", "/kimi", "opencode"},
		{"opencode", "", "opencode"},
		{"script", "", "script"},
		{"", "", ""},
	}
	for _, c := range cases {
		if got := ProviderOf(c.harness, c.model); got != c.want {
			t.Errorf("ProviderOf(%q, %q) = %q, want %q", c.harness, c.model, got, c.want)
		}
	}
}
