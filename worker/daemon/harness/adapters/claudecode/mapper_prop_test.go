package claudecode

import (
	"encoding/json"
	"slices"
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

// Bug: Claude Code says at each turn's end what all the turns of its program have cost so far. That was taken for the
// turn's own cost, so a key with many turns in a day seemed to have cost several times what it had.
// Property: each turn has its own cost, also after a /clear, from which on Claude Code counts from nothing again.
func TestATurnHasItsOwnCost(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		var got []float64
		m := newMapper(func(it harness.Item) {
			if end := it.Event.GetTurnEnd(); end != nil {
				got = append(got, end.GetCostUsd())
			}
		})
		var want []float64
		total := 0.0
		for range rapid.IntRange(1, 9).Draw(t, "turns") {
			cost := float64(rapid.IntRange(0, 9).Draw(t, "quarters")) / 4
			if rapid.IntRange(0, 4).Draw(t, "a /clear") == 0 {
				total, cost = 0, 0
			}
			total += cost
			want = append(want, cost)
			b, err := json.Marshal(map[string]any{"type": "result", "total_cost_usd": total})
			if err != nil {
				t.Fatal(err)
			}
			m.line(b)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("the turns cost %v, want %v", got, want)
		}
	})
}
