package mcpstdio

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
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

func TestACallThatIsCancelledIsOverForWhoAnswersIt(t *testing.T) {
	t.Parallel()
	//nolint:usetesting // a unix socket path has room for about 100 bytes, and t.TempDir is longer than that on macOS
	dir, err := os.MkdirTemp("", "ms")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	asked, over := make(chan struct{}), make(chan struct{})
	s, err := toolsock.Listen(t.Context(), filepath.Join(dir, "s"), func(ctx context.Context, _ toolsock.Request) toolsock.Response {
		close(asked)
		<-ctx.Done()
		close(over)
		return toolsock.Response{}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	here, there := mcp.NewInMemoryTransports()
	go func() { _ = forward("test-tools", tools, s.Path()).Run(t.Context(), there) }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(t.Context(), here, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	go func() { _, _ = cs.CallTool(ctx, &mcp.CallToolParams{Name: "screenshot"}) }()
	<-asked
	cancel()
	select {
	case <-over:
	case <-time.After(10 * time.Second):
		t.Fatal("whoever answers it still works on it")
	}
}
