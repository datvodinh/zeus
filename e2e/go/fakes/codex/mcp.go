package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (f *fake) connectMCP(servers map[string]any) {
	for name, raw := range servers {
		sv, _ := raw.(map[string]any)
		c := mcp.NewClient(&mcp.Implementation{Name: "fake-codex", Version: "0"}, nil)
		var tr mcp.Transport
		if u, _ := sv["url"].(string); u != "" {
			h := map[string]string{}
			if hs, ok := sv["http_headers"].(map[string]any); ok {
				for k, v := range hs {
					h[k] = fmt.Sprint(v)
				}
			}
			tr = &mcp.StreamableClientTransport{Endpoint: u, HTTPClient: &http.Client{Transport: headerRT{h}}}
		} else {
			cmdName, _ := sv["command"].(string)
			var args []string
			if as, ok := sv["args"].([]any); ok {
				for _, a := range as {
					args = append(args, fmt.Sprint(a))
				}
			}
			cmd := exec.Command(cmdName, args...)
			cmd.Env = os.Environ()
			if es, ok := sv["env"].(map[string]any); ok {
				for k, v := range es {
					cmd.Env = append(cmd.Env, k+"="+fmt.Sprint(v))
				}
			}
			cmd.Stderr = os.Stderr
			tr = &mcp.CommandTransport{Command: cmd}
		}
		sess, err := c.Connect(f.ctx, tr, nil)
		if err != nil {
			f.record("mcp_connect", map[string]any{"error": err.Error()})
			continue
		}
		f.record("mcp_connect", map[string]any{"name": name})
		f.mcp, f.mcpName = sess, name
		return
	}
}

type headerRT struct{ h map[string]string }

func (t headerRT) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	for k, v := range t.h {
		r.Header.Set(k, v)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func (f *fake) callMCP(turn, tool string, args map[string]any) {
	it := f.item("mcpToolCall", map[string]any{"server": f.mcpName, "tool": tool, "status": "inProgress", "arguments": args, "result": nil, "error": nil})
	f.started(turn, it)
	if f.mcp == nil {
		it["status"], it["error"] = "failed", map[string]any{"message": "no MCP server"}
		f.completed(turn, it)
		return
	}
	res, err := f.mcp.CallTool(f.ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		f.record("mcp", map[string]any{"tool": tool, "error": err.Error()})
		it["status"], it["error"] = "failed", map[string]any{"message": err.Error()}
		f.completed(turn, it)
		return
	}
	var sb strings.Builder
	content := []any{}
	for _, c := range res.Content {
		if x, ok := c.(*mcp.TextContent); ok {
			sb.WriteString(x.Text)
			content = append(content, map[string]any{"type": "text", "text": x.Text})
		}
	}
	f.last = map[string]any{}
	_ = json.Unmarshal([]byte(sb.String()), &f.last)
	for k, v := range f.last {
		f.vars[k] = v
	}
	f.record("mcp", map[string]any{"tool": tool, "args": args, "result": sb.String(), "is_error": res.IsError})
	it["status"], it["result"] = "completed", map[string]any{"content": content, "structuredContent": nil}
	if res.IsError {
		it["status"] = "failed"
	}
	f.completed(turn, it)
}
