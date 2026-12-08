package claudecode

import "example.com/app/worker/daemon/internal/harness"

// mcpConfig is the --mcp-config file: only our MCP server, never the account's own connectors.
func mcpConfig(s harness.Spec) map[string]any {
	mcp := map[string]any{"mcpServers": map[string]any{}}
	switch {
	case s.MCP != nil && s.MCP.URL != "":
		srv := map[string]any{"type": "http", "url": s.MCP.URL}
		if len(s.MCP.Headers) > 0 {
			srv["headers"] = s.MCP.Headers
		}
		mcp["mcpServers"] = map[string]any{s.MCP.Name: srv}
	case s.MCP != nil:
		// Claude Code drops a server whose config has a null field, so empty fields are left out.
		srv := map[string]any{"type": "stdio", "command": s.MCP.Command, "args": append([]string{}, s.MCP.Args...)}
		if len(s.MCP.Env) > 0 {
			srv["env"] = s.MCP.Env
		}
		mcp["mcpServers"] = map[string]any{s.MCP.Name: srv}
	}
	return mcp
}
