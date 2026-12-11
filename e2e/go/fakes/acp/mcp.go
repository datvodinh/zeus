package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (f *fake) connectMCP(raw any) {
	list, _ := raw.([]any)
	for _, r := range list {
		sv, _ := r.(map[string]any)
		c := mcp.NewClient(&mcp.Implementation{Name: "fake-opencode", Version: "0"}, nil)
		pairs := func(k string) map[string]string {
			out := map[string]string{}
			if xs, ok := sv[k].([]any); ok {
				for _, x := range xs {
					o, _ := x.(map[string]any)
					out[fmt.Sprint(o["name"])] = fmt.Sprint(o["value"])
				}
			}
			return out
		}
		var tr mcp.Transport
		if sv["type"] == "http" {
			tr = &mcp.StreamableClientTransport{Endpoint: fmt.Sprint(sv["url"]), HTTPClient: &http.Client{Transport: headerRT{pairs("headers")}}}
		} else {
			var args []string
			if as, ok := sv["args"].([]any); ok {
				for _, a := range as {
					args = append(args, fmt.Sprint(a))
				}
			}
			cmd := exec.Command(fmt.Sprint(sv["command"]), args...)
			cmd.Env = os.Environ()
			for k, v := range pairs("env") {
				cmd.Env = append(cmd.Env, k+"="+v)
			}
			cmd.Stderr = os.Stderr
			tr = &mcp.CommandTransport{Command: cmd}
		}
		sess, err := c.Connect(f.ctx, tr, nil)
		if err != nil {
			f.record("mcp_connect", map[string]any{"error": err.Error()})
			continue
		}
		f.mcp = sess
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

func (f *fake) callMCP(tool string, args map[string]any) {
	id := f.toolID()
	f.update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": id, "title": "agent_" + tool, "kind": "other", "status": "in_progress", "rawInput": args})
	if f.mcp == nil {
		f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "failed"})
		return
	}
	// A real ACP agent may ask before an MCP tool; this one asks before the computer tools.
	if strings.HasPrefix(tool, "computer_") && !f.permit(map[string]any{"toolCallId": id, "title": "agent_" + tool, "kind": "other", "rawInput": args}) {
		f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "failed"})
		return
	}
	res, err := f.mcp.CallTool(f.ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		f.record("mcp", map[string]any{"tool": tool, "error": err.Error()})
		f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "failed"})
		return
	}
	var sb strings.Builder
	for _, c := range res.Content {
		if x, ok := c.(*mcp.TextContent); ok {
			sb.WriteString(x.Text)
		}
	}
	f.last = map[string]any{}
	_ = json.Unmarshal([]byte(sb.String()), &f.last)
	maps.Copy(f.vars, f.last)
	f.record("mcp", map[string]any{"tool": tool, "args": args, "result": sb.String(), "is_error": res.IsError})
	status := "completed"
	if res.IsError {
		status = "failed"
	}
	f.update(map[string]any{
		"sessionUpdate": "tool_call_update", "toolCallId": id, "status": status,
		"content": []any{map[string]any{"type": "content", "content": map[string]any{"type": "text", "text": sb.String()}}},
	})
}
