package codex

import "encoding/json"

// elicited answers a question an MCP server raised. Codex asks before every tool of a server runs; the session's
// own server is the daemon's and keeps its own rules, so its tools go on, as they do on Claude Code. Nobody is
// here to fill a form or to vouch for another server, so everything else is declined.
func elicited(own string, params json.RawMessage) map[string]any {
	var r struct {
		Server string `json:"serverName"`
		Meta   struct {
			Kind string `json:"codex_approval_kind"`
		} `json:"_meta"`
	}
	if json.Unmarshal(params, &r) != nil || own == "" || r.Server != own || r.Meta.Kind != "mcp_tool_call" {
		return map[string]any{"action": "decline"}
	}
	return map[string]any{"action": "accept", "content": map[string]any{}}
}
