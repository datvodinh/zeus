package claudecode

import (
	"encoding/json"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/internal/harness/proptest"
)

// Bug: the daemon wrote "env": null into the MCP config, and Claude Code silently drops a server whose config has
// a null field, so every real worker ran without the agent tools (PR 35, 73ba121).
// Property: whatever the server looks like, the config file holds no null anywhere and still names the server.
func TestMCPConfigHasNoNull(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := proptest.Spec(t)
		b, err := json.Marshal(mcpConfig(s))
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
		servers := v.(map[string]any)["mcpServers"].(map[string]any)
		if s.MCP == nil {
			if len(servers) != 0 {
				t.Fatalf("no server asked for, got %s", b)
			}
			return
		}
		if _, ok := servers[s.MCP.Name]; !ok || len(servers) != 1 {
			t.Fatalf("want only %q, got %s", s.MCP.Name, b)
		}
	})
}
