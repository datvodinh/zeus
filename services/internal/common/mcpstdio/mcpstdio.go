// Package mcpstdio serves a fixed set of MCP tools over stdio and forwards every call to a toolsock socket.
package mcpstdio

import (
	"context"
	"encoding/json"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"example.com/app/services/internal/common"
	"example.com/app/services/internal/common/toolsock"
)

// Tool is one tool definition.
type Tool struct {
	Name        string
	Description string
	// Schema is a JSON Schema object for the arguments.
	Schema map[string]any
}

// Obj builds an object schema from property name -> schema, with the given required names.
func Obj(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

// Str is a string property.
func Str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

// Num is a number property.
func Num(desc string) map[string]any { return map[string]any{"type": "number", "description": desc} }

// Bool is a boolean property.
func Bool(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }

// Arr is an array property.
func Arr(items map[string]any, desc string) map[string]any {
	return map[string]any{"type": "array", "items": items, "description": desc}
}

// Serve runs until stdin closes.
func Serve(ctx context.Context, name string, tools []Tool, sock string) error {
	s := mcp.NewServer(&mcp.Implementation{Name: name, Version: common.Version}, nil)
	for _, t := range tools {
		s.AddTool(&mcp.Tool{Name: t.Name, Description: t.Description, InputSchema: t.Schema}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			args := json.RawMessage(req.Params.Arguments)
			if len(args) == 0 {
				args = json.RawMessage("{}")
			}
			res, err := toolsock.Call(sock, toolsock.Request{Op: "tool", Tool: t.Name, Args: args}, 35*time.Minute)
			if err != nil {
				return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "tool unavailable: " + err.Error()}}}, nil
			}
			if res.Error != "" {
				return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: res.Error}}}, nil
			}
			out := &mcp.CallToolResult{}
			if res.Text != "" {
				out.Content = append(out.Content, &mcp.TextContent{Text: res.Text})
			}
			if len(res.Image) > 0 {
				out.Content = append(out.Content, &mcp.ImageContent{Data: res.Image, MIMEType: "image/jpeg"})
			}
			if len(out.Content) == 0 {
				out.Content = []mcp.Content{&mcp.TextContent{Text: "ok"}}
			}
			return out, nil
		})
	}
	return s.Run(ctx, &mcp.StdioTransport{})
}
