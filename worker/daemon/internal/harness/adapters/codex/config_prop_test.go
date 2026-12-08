package codex

import (
	"encoding/json"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/internal/harness/proptest"
)

// Bug: the same null field as Claude Code's MCP config (PR 35, 73ba121). Codex turns these overrides into TOML,
// which has no null at all.
// Property: whatever the server looks like, the config overrides hold no null anywhere.
func TestConfigHasNoNull(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := proptest.Spec(t)
		b, err := json.Marshal(config(s))
		if err != nil {
			t.Fatal(err)
		}
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		if p := proptest.NullPath(v, "$"); p != "" {
			t.Fatalf("null at %s in %s", p, b)
		}
		servers := v.(map[string]any)["mcp_servers"].(map[string]any)
		if (s.MCP == nil) != (len(servers) == 0) {
			t.Fatalf("servers do not match the spec: %s", b)
		}
	})
}
