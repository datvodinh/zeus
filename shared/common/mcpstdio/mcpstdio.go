// Package mcpstdio serves a fixed set of MCP tools: over stdio forwarding to a toolsock socket (the shim), or as
// streamable HTTP on localhost with a bearer token.
package mcpstdio

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"example.com/app/shared/common"
	"example.com/app/shared/common/toolsock"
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

// Caller runs one tool call and returns its result.
type Caller func(ctx context.Context, tool string, args json.RawMessage) toolsock.Response

func server(name string, tools []Tool, call Caller) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: name, Version: common.Version}, nil)
	for _, t := range tools {
		s.AddTool(&mcp.Tool{Name: t.Name, Description: t.Description, InputSchema: t.Schema}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			args := req.Params.Arguments
			if len(args) == 0 {
				args = json.RawMessage("{}")
			}
			res := call(ctx, t.Name, args)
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
	return s
}

// Serve runs over stdio until stdin closes, forwarding every call to a toolsock socket. It is the shim for hosts
// whose remote MCP support is unverified.
func Serve(ctx context.Context, name string, tools []Tool, sock string) error {
	return forward(name, tools, sock).Run(ctx, &mcp.StdioTransport{})
}

func forward(name string, tools []Tool, sock string) *mcp.Server {
	return server(name, tools, func(ctx context.Context, tool string, args json.RawMessage) toolsock.Response {
		res, err := toolsock.Call(ctx, sock, toolsock.Request{Op: "tool", Tool: tool, Args: args}, 35*time.Minute)
		if err != nil {
			return toolsock.Response{Error: "tool unavailable: " + err.Error()}
		}
		return res
	})
}

// HTTPServer serves the tools as streamable HTTP MCP on 127.0.0.1, accepting only its bearer token.
type HTTPServer struct {
	URL   string
	Token string
	srv   *http.Server
}

// ListenHTTP starts a streamable HTTP MCP server on a free localhost port with a fresh bearer token.
func ListenHTTP(name string, tools []Tool, call Caller) (*HTTPServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	h := &HTTPServer{URL: "http://" + ln.Addr().String() + "/mcp", Token: hex.EncodeToString(b)}
	srv := server(name, tools, call)
	mh := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, nil)
	h.srv = &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+h.Token)) != 1 {
			http.Error(w, "bad token", http.StatusUnauthorized)
			return
		}
		mh.ServeHTTP(w, r)
	})}
	go func() { _ = h.srv.Serve(ln) }()
	return h, nil
}

// Close stops the server; the token dies with it.
func (h *HTTPServer) Close() { _ = h.srv.Close() }
