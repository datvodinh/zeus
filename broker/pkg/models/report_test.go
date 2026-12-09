package models

import (
	"context"
	"errors"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func report(m *pb.Models) *pb.ModelsReport { return &pb.ModelsReport{Models: m} }

func TestReportRefusesAReportWithoutAKnownHarness(t *testing.T) {
	t.Parallel()
	f := newFixture()
	d := f.online()
	for name, r := range map[string]*pb.ModelsReport{
		"nil": nil, "no models": {}, "no harness": report(&pb.Models{Models: list("x")}), "unknown harness": report(&pb.Models{Harness: "script", Models: list("x")}),
	} {
		wantBadRequest(t, f.svc.Report(context.Background(), d, r))
		if len(f.db.rows) != 0 || len(f.host.emits) != 0 {
			t.Fatalf("%s: a refused report was stored or announced", name)
		}
	}
}

func TestReportStoresTheListAndSaysItChanged(t *testing.T) {
	t.Parallel()
	f := newFixture()
	d := f.online()
	ctx := context.Background()
	if !f.svc.Probe(ctx, "codex", "") {
		t.Fatal("no probe")
	}
	err := f.svc.Report(ctx, d, report(&pb.Models{Harness: "codex", Models: list("gpt-a", "gpt-b"), FetchedMs: nowMs(), Refreshing: true, MachineName: "spoofed"}))
	if err != nil {
		t.Fatal(err)
	}
	got := f.catalog(t, "codex")
	if got == nil || len(got.Models) != 2 || got.MachineName != "studio" || got.Refreshing {
		t.Fatalf("stored %v, want two models from studio, not refreshing", got)
	}
	if len(f.host.emits) != 1 {
		t.Fatalf("%d events, want 1", len(f.host.emits))
	}
	e := f.host.emits[0]
	if e.stream != "fleet" || e.ev.Kind != "models.updated" || e.ev.GetModelsUpdated().GetHarness() != "codex" {
		t.Fatalf("emitted %v on %q, want models.updated for codex on fleet", e.ev, e.stream)
	}
	m, _ := f.svc.List(ctx, "codex", false)
	if m.Refreshing || len(m.Models) != 2 {
		t.Fatalf("after the report the list is %v, want two models and no longer refreshing", m)
	}
	if !f.svc.Lists(ctx, "codex", "gpt-b") || f.svc.Lists(ctx, "codex", "gpt-c") || f.svc.Lists(ctx, "claude-code", "gpt-b") {
		t.Fatal("Lists does not say what the stored list holds")
	}
}

func TestReportOfTheSameListIsQuietButKeepsWhenAndWhere(t *testing.T) {
	t.Parallel()
	f := newFixture()
	d := f.online()
	ctx := context.Background()
	first := nowMs() - 5000
	if err := f.svc.Report(ctx, d, report(&pb.Models{Harness: "codex", Models: list("gpt-a"), CliVersion: "1.0", FetchedMs: first})); err != nil {
		t.Fatal(err)
	}
	d2 := f.online()
	d2.Name = "laptop"
	if err := f.svc.Report(ctx, d2, report(&pb.Models{Harness: "codex", Models: list("gpt-a"), CliVersion: "1.0", FetchedMs: first + 5000})); err != nil {
		t.Fatal(err)
	}
	if len(f.host.emits) != 1 {
		t.Fatalf("%d events after the same list came twice, want 1", len(f.host.emits))
	}
	got := f.catalog(t, "codex")
	if got.FetchedMs != first+5000 || got.MachineName != "laptop" {
		t.Fatalf("stored fetched %d from %q, want %d from laptop", got.FetchedMs, got.MachineName, first+5000)
	}
	for name, changed := range map[string]*pb.Models{
		"another model":       {Harness: "codex", Models: list("gpt-a", "gpt-b"), CliVersion: "1.0"},
		"another CLI version": {Harness: "codex", Models: list("gpt-a", "gpt-b"), CliVersion: "1.1"},
		"another sign-in":     {Harness: "codex", Models: list("gpt-a", "gpt-b"), CliVersion: "1.1", Login: "subscription"},
	} {
		before := len(f.host.emits)
		if err := f.svc.Report(ctx, d, report(changed)); err != nil {
			t.Fatal(err)
		}
		if len(f.host.emits) != before+1 {
			t.Errorf("%s: the change was not announced", name)
		}
	}
}

func TestFailedProbeKeepsTheLastGoodList(t *testing.T) {
	t.Parallel()
	f := newFixture()
	d := f.online()
	ctx := context.Background()
	if err := f.svc.Report(ctx, d, report(&pb.Models{Harness: "codex", Models: list("gpt-a"), FetchedMs: 1000})); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Report(ctx, d, report(&pb.Models{Harness: "codex", Error: "not signed in", FetchedMs: 2000})); err != nil {
		t.Fatal(err)
	}
	got := f.catalog(t, "codex")
	if len(got.Models) != 1 || got.Models[0].Id != "gpt-a" || got.Error != "not signed in" {
		t.Fatalf("stored %v, want the last good list with the failure's reason", got)
	}
	before := len(f.host.emits)
	if err := f.svc.Report(ctx, d, report(&pb.Models{Harness: "codex", Models: list("gpt-a"), FetchedMs: 4000})); err != nil {
		t.Fatal(err)
	}
	if got = f.catalog(t, "codex"); got.Error != "" || len(f.host.emits) != before+1 {
		t.Fatalf("a good list after a failure left error %q and %d new events, want none and 1", got.Error, len(f.host.emits)-before)
	}
}

func TestFailedFirstProbeStoresWhy(t *testing.T) {
	t.Parallel()
	f := newFixture()
	d := f.online()
	if err := f.svc.Report(context.Background(), d, report(&pb.Models{Harness: "grok-build", Error: "cli not found", FetchedMs: nowMs()})); err != nil {
		t.Fatal(err)
	}
	got := f.catalog(t, "grok-build")
	if got == nil || got.Error != "cli not found" || len(got.Models) != 0 || len(f.host.emits) != 1 {
		t.Fatalf("stored %v with %d events, want the reason and one event", got, len(f.host.emits))
	}
}

func TestReportThatCannotBeStoredFailsQuietly(t *testing.T) {
	t.Parallel()
	f := newFixture()
	d := f.online()
	f.db.putErr = errors.New("database is down")
	err := f.svc.Report(context.Background(), d, report(&pb.Models{Harness: "codex", Models: list("gpt-a")}))
	if err == nil {
		t.Fatal("Report gave no error although the list was not stored")
	}
	if len(f.host.emits) != 0 {
		t.Fatal("a list that was not stored was announced")
	}
}

func TestFitsAndForRun(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture()
	f.host.providers = map[string]string{"anthropic/claude": "anthropic", "openai/gpt": "openai"}

	if !f.svc.Fits(ctx, "codex", "", "anything") {
		t.Error("with no list yet a model does not fit; nothing could start")
	}
	if got := f.svc.ForRun(ctx, store.Thread{ID: "t1", Model: "gpt-a"}, "codex"); got != "gpt-a" {
		t.Errorf("with no list yet a run starts on %q, want the thread's gpt-a", got)
	}
	f.stored(t, &pb.Models{Harness: "codex", Error: "not signed in", FetchedMs: nowMs()})
	if !f.svc.Fits(ctx, "codex", "", "anything") {
		t.Error("with only a failed probe stored a model does not fit")
	}

	f.stored(t, &pb.Models{Harness: "codex", Models: list("gpt-a", "gpt-b"), FetchedMs: nowMs()})
	f.stored(t, &pb.Models{Harness: "opencode", Models: list("anthropic/claude", "openai/gpt"), FetchedMs: nowMs()})
	for _, c := range []struct {
		harness, provider, model string
		want                     bool
	}{
		{"codex", "", "gpt-a", true},
		{"codex", "", "gpt-z", false},
		{"codex", "openai", "gpt-a", true},
		{"opencode", "anthropic", "anthropic/claude", true},
		{"opencode", "anthropic", "openai/gpt", false},
		{"opencode", "", "openai/gpt", true},
		{"opencode", "openai", "openai/unlisted", false},
		{"gemini-cli", "", "gemini-x", true},
	} {
		if got := f.svc.Fits(ctx, c.harness, c.provider, c.model); got != c.want {
			t.Errorf("Fits(%s, %q, %s) = %v, want %v", c.harness, c.provider, c.model, got, c.want)
		}
	}

	if got := f.svc.ForRun(ctx, store.Thread{ID: "t1"}, "codex"); got != "" {
		t.Errorf("a thread with no model starts on %q, want the default", got)
	}
	if got := f.svc.ForRun(ctx, store.Thread{ID: "t1", Model: "gpt-b"}, "codex"); got != "gpt-b" {
		t.Errorf("a listed model starts as %q, want gpt-b", got)
	}
	if len(f.host.emits) != 0 {
		t.Fatalf("a run on a listed model said something in the thread: %v", f.host.emits)
	}
	if got := f.svc.ForRun(ctx, store.Thread{ID: "t1", Model: "gpt-old"}, "codex"); got != "" {
		t.Errorf("a model no longer listed starts as %q, want the default", got)
	}
	if len(f.host.emits) != 1 {
		t.Fatalf("%d events for a retired model, want 1", len(f.host.emits))
	}
	e := f.host.emits[0]
	if e.stream != "thread:t1" || e.ev.Id != "retired:t1:gpt-old" || e.ev.Visibility != "details" ||
		e.ev.GetQuietLine().GetText() != "gpt-old is no longer listed; running on the default" {
		t.Fatalf("emitted %v on %q, want the retired line in t1's details", e.ev, e.stream)
	}
}
