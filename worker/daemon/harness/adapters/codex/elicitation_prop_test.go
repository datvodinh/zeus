package codex

import (
	"encoding/json"
	"testing"

	"pgregory.net/rapid"
)

// Bug: a Codex thread could call none of the daemon's own tools: Codex asks before each MCP tool runs, and the
// adapter refused the question, which Codex reads as "user rejected MCP tool call" (trial, 2026-12-18).
// Property: the answer is accept only for a tool call of the session's own server, and decline for all else.
func TestOnlyAToolCallOfOurOwnServerIsAccepted(t *testing.T) {
	names := rapid.SampledFrom([]string{"", "agent", "coordinator", "other", "Agent", "agent "})
	kinds := rapid.SampledFrom([]any{"mcp_tool_call", "", "form", "MCP_TOOL_CALL", nil, 7})
	rapid.Check(t, func(t *rapid.T) {
		own, server, kind := names.Draw(t, "own"), names.Draw(t, "server"), kinds.Draw(t, "kind")
		// Half the questions are the one that is accepted, so a rule that declines it cannot pass by luck.
		if rapid.Bool().Draw(t, "ours") {
			server, kind = own, "mcp_tool_call"
		}
		params := map[string]any{"serverName": server, "mode": rapid.SampledFrom([]string{"form", "url", "openaiForm"}).Draw(t, "mode"), "message": rapid.String().Draw(t, "message")}
		if kind == "mcp_tool_call" || rapid.Bool().Draw(t, "has meta") {
			params["_meta"] = map[string]any{"codex_approval_kind": kind, "tool_params": map[string]any{"text": rapid.String().Draw(t, "text")}}
		} else {
			kind = nil
		}
		raw, err := json.Marshal(params)
		if err != nil {
			t.Fatal(err)
		}
		if rapid.IntRange(0, 19).Draw(t, "broken") == 0 {
			raw, kind = raw[:len(raw)/2], nil
		}
		got := elicited(own, raw)
		want := "decline"
		if own != "" && server == own && kind == "mcp_tool_call" {
			want = "accept"
		}
		if got["action"] != want {
			t.Fatalf("own %q, asked by %q, kind %v: %v, want %s", own, server, kind, got, want)
		}
		if _, has := got["content"]; has != (want == "accept") {
			t.Fatalf("content in %v", got)
		}
	})
}
