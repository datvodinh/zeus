package claudecode

import "example.com/app/worker/daemon/harness"

// mcpConfig is the --mcp-config file: only our MCP server, never the account's own connectors.
func mcpConfig(s harness.Spec) map[string]any {
	servers := map[string]any{}
	if s.MCP != nil {
		srv := map[string]any{"timeout": harness.ToolWait.Milliseconds()}
		// Claude Code drops a server whose config has a null field, so empty fields are left out.
		if s.MCP.URL != "" {
			srv["type"], srv["url"] = "http", s.MCP.URL
			if len(s.MCP.Headers) > 0 {
				srv["headers"] = s.MCP.Headers
			}
		} else {
			srv["type"], srv["command"], srv["args"] = "stdio", s.MCP.Command, append([]string{}, s.MCP.Args...)
			if len(s.MCP.Env) > 0 {
				srv["env"] = s.MCP.Env
			}
		}
		servers[s.MCP.Name] = srv
	}
	return map[string]any{"mcpServers": servers}
}
