package journals

import (
	"encoding/json"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/gen/store"
)

// Bug: a daemon of 1.28 or 1.29, which says that it keeps journals ("agents"), got a thread on the durable core and took
// the talk so far for a new message. Property: a machine has agents with a journal exactly when their project is on that
// core and its daemon says that it keeps those of all agents, whatever else it says.
func TestOnlyADaemonOfNowKeepsJournals(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		says := rapid.MapOf(rapid.SampledFrom([]string{"agents", "allAgents", "sandbox", "editor"}), rapid.Bool()).Draw(rt, "says")
		facts, err := json.Marshal(says)
		if err != nil {
			rt.Fatal(err)
		}
		core := rapid.Int32Range(0, 1).Draw(rt, "core")
		if got, want := On(store.Project{Core: core}, store.Machine{Facts: facts}), core == Core && says["allAgents"]; got != want {
			rt.Fatalf("a project on core %d and a daemon that says %s: %v", core, facts, got)
		}
	})
}
