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

func (f *fake) connectMCP(path string) {
	var cfg struct {
		Servers map[string]struct {
			Type    string            `json:"type"`
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
			Command string            `json:"command"`
			Args    []string          `json:"args"`
			Env     map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &cfg) != nil {
		return
	}
	// Like Claude Code: a server whose config has a null field is dropped without a word.
	var raw struct {
		Servers map[string]map[string]json.RawMessage `json:"mcpServers"`
	}
	_ = json.Unmarshal(b, &raw)
	for name, fields := range raw.Servers {
		for _, v := range fields {
			if string(v) == "null" {
				delete(cfg.Servers, name)
				f.record("mcp_dropped", map[string]any{"name": name})
			}
		}
	}
	for name, s := range cfg.Servers {
		c := mcp.NewClient(&mcp.Implementation{Name: "fake-claude", Version: "0"}, nil)
		var tr mcp.Transport
		if s.Type == "http" {
			// Record what a caller without the token gets, so tests can check the server refuses it.
			if r, err := http.Post(s.URL, "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)); err == nil {
				f.record("mcp_probe", map[string]any{"status": r.StatusCode, "local": strings.HasPrefix(s.URL, "http://127.0.0.1:")})
				_ = r.Body.Close()
			}
			tr = &mcp.StreamableClientTransport{Endpoint: s.URL, HTTPClient: &http.Client{Transport: headerRT{s.Headers}}}
		} else {
			cmd := exec.Command(s.Command, s.Args...)
			cmd.Env = os.Environ()
			for k, v := range s.Env {
				cmd.Env = append(cmd.Env, k+"="+v)
			}
			cmd.Stderr = os.Stderr
			tr = &mcp.CommandTransport{Command: cmd}
		}
		sess, err := c.Connect(f.ctx, tr, nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, "mcp connect:", err)
			f.record("mcp_connect", map[string]any{"type": s.Type, "error": err.Error()})
			continue
		}
		f.record("mcp_connect", map[string]any{"type": s.Type, "name": name})
		f.mcp, f.mcpName = sess, name
		return
	}
}

// headerRT adds the MCP server's headers (the bearer token) to every request.
type headerRT struct{ h map[string]string }

func (t headerRT) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	for k, v := range t.h {
		r.Header.Set(k, v)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func (f *fake) callMCP(tool string, args map[string]any) {
	name := "mcp__" + f.mcpName + "__" + tool
	id := f.toolUse(name, args)
	if ok, reason := f.allowed(name, args, id); !ok {
		f.toolResult(id, fmt.Sprintf("PreToolUse:%s hook error: %s", name, reason), true)
		return
	}
	if f.mcp == nil {
		f.toolResult(id, "no MCP server", true)
		return
	}
	res, err := f.mcp.CallTool(f.ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		f.record("mcp", map[string]any{"tool": tool, "error": err.Error()})
		f.toolResult(id, err.Error(), true)
		return
	}
	var sb strings.Builder
	images := 0
	for _, c := range res.Content {
		switch x := c.(type) {
		case *mcp.TextContent:
			sb.WriteString(x.Text)
		case *mcp.ImageContent:
			images++
		}
	}
	f.last = map[string]any{}
	_ = json.Unmarshal([]byte(sb.String()), &f.last)
	if f.vars == nil {
		f.vars = map[string]any{}
	}
	for k, v := range f.last {
		f.vars[k] = v
	}
	if id, ok := f.last["thread"]; ok && tool == "start_thread" {
		f.starts++
		f.vars[fmt.Sprintf("thread%d", f.starts)] = id
	}
	f.record("mcp", map[string]any{"tool": tool, "args": args, "result": sb.String(), "is_error": res.IsError, "images": images})
	f.toolResult(id, sb.String(), res.IsError)
}
