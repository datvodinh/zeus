package claudecode

import (
	"encoding/json"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/harness"
)

// Bug: Claude Code ends a turn that was interrupted as an error, so stopping one showed its thread as failed.
// Property: such a turn is interrupted, whatever else its result says, and nothing else is.
func TestOnlyAnInterruptedTurnIsInterrupted(t *testing.T) {
	t.Parallel()
	words := rapid.SampledFrom([]string{"", "it broke", "Usage limit reached", "aborted_tools", "interrupted"})
	rapid.Check(t, func(t *rapid.T) {
		why := rapid.SampledFrom([]string{"", "completed", "max_turns", "model_error", "aborted_streaming", "aborted_tools"}).Draw(t, "why it ended")
		b, err := json.Marshal(map[string]any{
			"type": "result", "is_error": rapid.Bool().Draw(t, "an error"), "terminal_reason": why,
			"result": words.Draw(t, "result"), "errors": rapid.SliceOfN(words, 0, 2).Draw(t, "errors"),
		})
		if err != nil {
			t.Fatal(err)
		}
		var ends []string
		m := newMapper(func(it harness.Item) {
			if end := it.Event.GetTurnEnd(); end != nil {
				ends = append(ends, end.GetReason())
			}
		})
		m.line(b)
		if aborted := why == "aborted_streaming" || why == "aborted_tools"; len(ends) != 1 || (ends[0] == "interrupted") != aborted {
			t.Fatalf("%s ends with %q", b, ends)
		}
	})
}
