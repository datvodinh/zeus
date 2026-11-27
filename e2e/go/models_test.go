package e2e

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// waitModels asks for a harness's model list and waits until a computer's CLI has answered.
func waitModels(t *testing.T, app *stack.App, harness string) *pb.Models {
	t.Helper()
	var got *pb.Models
	stack.Eventually(t, 30*time.Second, harness+" models listed", func() bool {
		got = app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: harness}}).GetModels()
		return !got.Refreshing && (len(got.Models) > 0 || got.Error != "")
	})
	return got
}

func argsOf(call map[string]any) []string {
	var out []string
	as, _ := call["args"].([]any)
	for _, a := range as {
		if s, ok := a.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func modelIDs(m *pb.Models) []string {
	var ids []string
	for _, x := range m.Models {
		ids = append(ids, x.Id)
	}
	return ids
}

func modelByID(m *pb.Models, id string) *pb.ModelInfo {
	for _, x := range m.Models {
		if x.Id == id {
			return x
		}
	}
	return nil
}

// Model pickers show what each harness's own CLI lists on a computer, signed in as its runs are: Claude Code's
// initialize, Codex's model/list, OpenCode's ACP session (effort variants folded into one model). A list is kept,
// asked again on refresh, and when the CLI's list changes the fleet stream says models.updated and the new list
// replaces the old one. With no computer online there is no list to show.
func TestModelListsComeFromEachCLI(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")

	off := app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "claude-code"}}).GetModels()
	if off.Error != "offline" || len(off.Models) > 0 || off.Refreshing {
		t.Fatalf("no computer yet: %v", off)
	}
	if _, err := app.Try(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "script"}}); err == nil {
		t.Fatal("scripts have no model list")
	}

	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerChat})
	first := app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "claude-code"}}).GetModels()
	if !first.Refreshing || len(first.Models) > 0 {
		t.Fatalf("first ask shows the skeleton while the CLI answers: %v", first)
	}
	app.Wait("fleet", 30*time.Second, "claude-code models.updated", func(ev *pb.StreamEvent) bool {
		return ev.Kind == "models.updated" && ev.GetModelsUpdated().GetHarness() == "claude-code"
	})
	cc := waitModels(t, app, "claude-code")
	if !slices.Equal(modelIDs(cc), []string{"default", "opus", "sonnet", "haiku"}) || cc.CliVersion != "0.0.0-fake" ||
		cc.MachineName != "box" || cc.Login != "subscription" || cc.FetchedMs == 0 || cc.Error != "" {
		t.Fatalf("claude list %v", cc)
	}
	if d := modelByID(cc, "default"); !d.IsDefault || d.Name != "Default (recommended)" || !slices.Equal(d.Efforts, []string{"low", "medium", "high"}) {
		t.Fatalf("default entry %v", d)
	}
	if p := calls(m.Calls(), "models_probe"); len(p) != 1 {
		t.Fatalf("one probe while the list is new, got %d", len(p))
	}
	again := app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "claude-code"}}).GetModels()
	if again.Refreshing || len(again.Models) != 4 {
		t.Fatalf("a new list is shown without asking again: %v", again)
	}

	// The CLI's list changes: refresh shows the old list at once, then the new one replaces it.
	changed := `[{"value":"default","displayName":"Default (recommended)","description":"Now the new one"},
	 {"value":"newer","displayName":"Newer","description":"Released today","supportedEffortLevels":["low","max"]},
	 {"value":"haiku","displayName":"Haiku","description":"Fake small model"}]`
	if err := os.WriteFile(filepath.Join(m.FakeDir, "models-claude-code.json"), []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	updates := func() int {
		n := 0
		for _, ev := range app.Events("fleet") {
			if ev.Kind == "models.updated" && ev.GetModelsUpdated().GetHarness() == "claude-code" {
				n++
			}
		}
		return n
	}
	before := updates()
	ref := app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "claude-code", Refresh: true}}).GetModels()
	if !ref.Refreshing || len(ref.Models) != 4 {
		t.Fatalf("refresh keeps the shown list while it asks: %v", ref)
	}
	stack.Eventually(t, 30*time.Second, "models.updated after the CLI's list changed", func() bool { return updates() > before })
	nu := waitModels(t, app, "claude-code")
	if !slices.Equal(modelIDs(nu), []string{"default", "newer", "haiku"}) || !slices.Equal(modelByID(nu, "newer").Efforts, []string{"low", "max"}) {
		t.Fatalf("new list %v", modelIDs(nu))
	}

	// The same list again: no update event, only a newer fetch time.
	before = updates()
	app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "claude-code", Refresh: true}})
	stack.Eventually(t, 30*time.Second, "second refresh answered", func() bool {
		return len(calls(m.Calls(), "models_probe")) == 3 && !app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "claude-code"}}).GetModels().Refreshing
	})
	if same := waitModels(t, app, "claude-code"); same.FetchedMs <= nu.FetchedMs || updates() != before {
		t.Fatalf("unchanged list: fetched %d -> %d, updates %d -> %d", nu.FetchedMs, same.FetchedMs, before, updates())
	}

	cx := waitModels(t, app, "codex")
	if !slices.Equal(modelIDs(cx), []string{"fake-codex-large", "fake-codex-small"}) || cx.Login != "subscription" {
		t.Fatalf("codex list %v", cx)
	}
	if l := modelByID(cx, "fake-codex-large"); !l.IsDefault || l.DefaultEffort != "medium" || !slices.Equal(l.Efforts, []string{"low", "medium", "high"}) || l.Provider != "OpenAI" {
		t.Fatalf("codex default %v", l)
	}
	if p := calls(m.Calls(), "cx_models"); len(p) != 1 || p[0]["signed_in"] != true {
		t.Fatalf("codex listed with the computer's ChatGPT sign-in: %v", p)
	}

	oc := waitModels(t, app, "opencode")
	if !slices.Equal(modelIDs(oc), []string{"opencode/fake-free", "openai/fake-gpt", "anthropic/fake-claude"}) {
		t.Fatalf("opencode list %v", modelIDs(oc))
	}
	if g := modelByID(oc, "openai/fake-gpt"); g.Provider != "OpenAI" || g.Name != "Fake GPT" || !slices.Equal(g.Efforts, []string{"low", "high"}) {
		t.Fatalf("opencode model with its effort variants %v", g)
	}
	if f := modelByID(oc, "opencode/fake-free"); !f.IsDefault || f.Provider != "OpenCode" {
		t.Fatalf("opencode default %v", f)
	}

	gm := waitModels(t, app, "gemini-cli")
	if len(gm.Models) > 0 || !strings.Contains(gm.Error, "Authentication") {
		t.Fatalf("gemini without a sign-in says why: %v", gm)
	}
}

// A thread saved on a model its CLI stopped listing runs on the CLI's default, said once in Details.
func TestARetiredModelRunsOnTheDefault(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Retired")
	b.StartCoordinator(coordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerChat, Idle: 2 * time.Second})
	waitModels(t, app, "claude-code")
	th := startThread(t, app, pr.Id, "start: model")
	waitFinished(t, app, th.Id, 1)
	app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.Id, Model: "opus"}})
	stack.Eventually(t, 20*time.Second, "first run ended", func() bool {
		rs := runsOf(t, app, th.Id)
		return len(rs) == 1 && rs[0].State == "finished"
	})

	gone := `[{"value":"default","displayName":"Default (recommended)"},{"value":"sonnet","displayName":"Sonnet"}]`
	if err := os.WriteFile(filepath.Join(m.FakeDir, "models-claude-code.json"), []byte(gone), 0o600); err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "claude-code", Refresh: true}})
	stack.Eventually(t, 30*time.Second, "opus left the list", func() bool {
		l := app.Do(&pb.Request_ModelsList{ModelsList: &pb.ModelsList{Harness: "claude-code"}}).GetModels()
		return !l.Refreshing && modelByID(l, "opus") == nil && len(l.Models) == 2
	})

	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "which model"}})
	waitFinished(t, app, th.Id, 2)
	var starts [][]string
	for _, c := range calls(m.Calls(), "start") {
		if a := argsOf(c); slices.Contains(a, "--include-partial-messages") {
			starts = append(starts, a)
		}
	}
	if len(starts) != 2 || slices.Contains(starts[1], "--model") {
		t.Fatalf("the second run starts on the default, with no --model: %d runs", len(starts))
	}
	line := app.Wait("thread:"+th.Id, 10*time.Second, "the retired line", func(ev *pb.StreamEvent) bool {
		return ev.GetQuietLine().GetText() == "opus is no longer listed; running on the default"
	})
	if line.Visibility != "details" {
		t.Fatalf("the line belongs in Details: %q", line.Visibility)
	}
	if d := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail(); d.Thread.Model != "opus" {
		t.Fatalf("the thread keeps the model you picked: %q", d.Thread.Model)
	}
}
