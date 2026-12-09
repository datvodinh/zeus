package mcpstdio

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"example.com/app/shared/common/toolsock"
)

var tools = []Tool{
	{Name: "read_file", Description: "Read a file", Schema: Obj(map[string]any{"path": Str("the file")}, "path")},
	{Name: "screenshot", Description: "Look at the screen", Schema: Obj(map[string]any{})},
}

type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", b.token)
	return http.DefaultTransport.RoundTrip(r)
}

func listen(t *testing.T, call Caller) *HTTPServer {
	t.Helper()
	h, err := ListenHTTP("test-tools", tools, call)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.Close)
	return h
}

func connect(t *testing.T, h *HTTPServer) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	cs, err := c.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: h.URL, HTTPClient: &http.Client{Transport: bearer{"Bearer " + h.Token}}, DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func TestSchemaHelpersBuildJSONSchema(t *testing.T) {
	t.Parallel()
	got := Obj(map[string]any{
		"path": Str("p"), "n": Num("n"), "all": Bool("b"), "tags": Arr(Str("one tag"), "tags"),
	}, "path", "n")
	want := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{"type": "string", "description": "p"},
			"n":    map[string]any{"type": "number", "description": "n"},
			"all":  map[string]any{"type": "boolean", "description": "b"},
			"tags": map[string]any{"type": "array", "description": "tags", "items": map[string]any{"type": "string", "description": "one tag"}},
		},
		"required": []string{"path", "n"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Obj = %v", got)
	}
	if _, has := Obj(map[string]any{})["required"]; has {
		t.Fatal("an object with nothing required still lists required")
	}
}

func TestHTTPServerRefusesRequestsWithoutItsBearerToken(t *testing.T) {
	t.Parallel()
	called := false
	h := listen(t, func(context.Context, string, json.RawMessage) toolsock.Response {
		called = true
		return toolsock.Response{}
	})
	if !strings.HasPrefix(h.URL, "http://127.0.0.1:") || !strings.HasSuffix(h.URL, "/mcp") || len(h.Token) != 48 {
		t.Fatalf("URL %q, token of %d characters", h.URL, len(h.Token))
	}
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	for name, auth := range map[string]string{
		"no header":          "",
		"token without type": h.Token,
		"another token":      "Bearer " + strings.Repeat("0", 48),
		"token cut short":    "Bearer " + h.Token[:47],
		"token and more":     "Bearer " + h.Token + "x",
		"lower case type":    "bearer " + h.Token,
		"basic":              "Basic " + h.Token,
	} {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, h.URL, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, res.StatusCode)
		}
	}
	if called {
		t.Fatal("a refused request reached the tools")
	}
}

func TestEachServerHasItsOwnTokenAndStopsAnsweringAfterClose(t *testing.T) {
	t.Parallel()
	a := listen(t, nil)
	b := listen(t, nil)
	if a.Token == b.Token || a.URL == b.URL {
		t.Fatal("two servers share a token or an address")
	}
	a.Close()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, a.URL, strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+a.Token)
	if res, err := http.DefaultClient.Do(req); err == nil {
		_ = res.Body.Close()
		t.Fatal("a closed server answered")
	}
}

func TestToolsAreListedWithTheirSchemas(t *testing.T) {
	t.Parallel()
	cs := connect(t, listen(t, nil))
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) != 2 {
		t.Fatalf("%d tools listed", len(res.Tools))
	}
	byName := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		byName[tool.Name] = tool
	}
	read := byName["read_file"]
	if read == nil || read.Description != "Read a file" {
		t.Fatalf("read_file = %+v", read)
	}
	schema, _ := json.Marshal(read.InputSchema)
	if !strings.Contains(string(schema), `"required":["path"]`) || !strings.Contains(string(schema), `"the file"`) {
		t.Fatalf("read_file schema = %s", schema)
	}
}

func TestACallReachesTheCallerAndItsAnswerBecomesTheToolResult(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	got := map[string]string{}
	cs := connect(t, listen(t, func(_ context.Context, tool string, args json.RawMessage) toolsock.Response {
		mu.Lock()
		got[tool] = string(args)
		mu.Unlock()
		var a struct{ Path string }
		_ = json.Unmarshal(args, &a)
		switch {
		case tool == "screenshot":
			return toolsock.Response{Text: "the screen", Image: []byte{0xff, 0xd8, 0xff}}
		case a.Path == "missing":
			return toolsock.Response{Error: "no such file", Text: "never shown"}
		case a.Path == "empty":
			return toolsock.Response{}
		}
		return toolsock.Response{Text: "contents of " + a.Path}
	}))
	ctx := context.Background()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "read_file", Arguments: map[string]any{"path": "a.txt"}})
	if err != nil || res.IsError || len(res.Content) != 1 || res.Content[0].(*mcp.TextContent).Text != "contents of a.txt" {
		t.Fatalf("read_file = %+v, %v", res, err)
	}
	mu.Lock()
	if got["read_file"] != `{"path":"a.txt"}` {
		t.Fatalf("the caller got arguments %s", got["read_file"])
	}
	mu.Unlock()

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "read_file", Arguments: map[string]any{"path": "missing"}})
	if err != nil || !res.IsError || len(res.Content) != 1 || res.Content[0].(*mcp.TextContent).Text != "no such file" {
		t.Fatalf("a failed call = %+v, %v", res, err)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "read_file", Arguments: map[string]any{"path": "empty"}})
	if err != nil || res.IsError || len(res.Content) != 1 || res.Content[0].(*mcp.TextContent).Text != "ok" {
		t.Fatalf("an empty answer = %+v, %v", res, err)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "screenshot"})
	if err != nil || res.IsError || len(res.Content) != 2 {
		t.Fatalf("screenshot = %+v, %v", res, err)
	}
	img, ok := res.Content[1].(*mcp.ImageContent)
	if !ok || img.MIMEType != "image/jpeg" || string(img.Data) != "\xff\xd8\xff" || res.Content[0].(*mcp.TextContent).Text != "the screen" {
		t.Fatalf("screenshot content = %+v", res.Content)
	}
	mu.Lock()
	if got["screenshot"] != "{}" {
		t.Fatalf("a call with no arguments reached the caller as %q, want {}", got["screenshot"])
	}
	mu.Unlock()
}

func TestACallToAToolThatIsNotServedNeverReachesTheCaller(t *testing.T) {
	t.Parallel()
	called := false
	cs := connect(t, listen(t, func(context.Context, string, json.RawMessage) toolsock.Response {
		called = true
		return toolsock.Response{}
	}))
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "delete_everything"})
	if err == nil && !res.IsError {
		t.Fatalf("an unknown tool answered %+v", res)
	}
	if called {
		t.Fatal("an unknown tool reached the caller")
	}
}
