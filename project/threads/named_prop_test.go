//go:build integration

package threads_test

import (
	"slices"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/project/agents"
	"example.com/app/project/threads"
)

// Bug: a thread whose agent was given by a name that no agent has waited for good.
// Property: a thread begins with any agent that there is, or with none named; a script only for a schedule; any other
// name is refused at once, and leaves no thread.
func TestAThreadBeginsOnlyWithAnAgentThereIs(t *testing.T) {
	w := newWorld(t)
	w.project()
	rapid.Check(t, func(rt *rapid.T) {
		name := rapid.OneOf(
			rapid.SampledFrom(append([]string{"", "script", "claude", "Codex", "gemini"}, agents.KnownHarnesses...)),
			rapid.StringMatching(`[a-z-]{1,12}`),
		).Draw(rt, "name")
		by := rapid.SampledFrom([]string{"", "sr_1"}).Draw(rt, "schedule's run")
		want := name == "" || slices.Contains(agents.KnownHarnesses, name) || name == "script" && by != ""
		was := w.count(`SELECT count(*) FROM threads`)
		th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Pages", Goal: "Make a page", Harness: name, ScheduleRun: by, Hidden: true})
		if more := w.count(`SELECT count(*) FROM threads`) - was; (err == nil) != want || (more == 1) != want {
			rt.Fatalf("%q for %q: %v, %v, %d new threads, want one: %v", name, by, th, err, more, want)
		}
	})
}
