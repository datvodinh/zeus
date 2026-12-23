package coordinator

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common/modelkeys"
	"example.com/app/shared/common/toolsock"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link"
)

// These variables make the test binary stand in for the host CLI (Claude Code's stream-json): fakeHostEnv picks
// what the host does, fakeArgsEnv names a file its arguments are written to, fakeSockEnv the wake's tool socket.
const (
	fakeHostEnv = "COORD_FAKE_HOST"
	fakeArgsEnv = "COORD_FAKE_ARGS"
	fakeSockEnv = "COORD_FAKE_SOCK"
)

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeHostEnv); mode != "" && len(os.Args) > 1 && os.Args[1] == "-p" {
		fakeHost(mode)
		return
	}
	os.Exit(m.Run())
}

func fakeHost(mode string) {
	if f := os.Getenv(fakeArgsEnv); f != "" {
		b, _ := json.Marshal(os.Args[1:])
		_ = os.WriteFile(f, b, 0o600)
		for i, a := range os.Args {
			if a == "--mcp-config" && i+1 < len(os.Args) {
				cfg, _ := os.ReadFile(os.Args[i+1])
				_ = os.WriteFile(f+".mcp", cfg, 0o600)
			}
		}
	}
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	first, _ := in.ReadBytes('\n')
	var msg struct {
		Message struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"message"`
	}
	_ = json.Unmarshal(first, &msg)
	prompt := ""
	if len(msg.Message.Content) > 0 {
		prompt = msg.Message.Content[0].Text
	}
	say := func(v any) {
		b, _ := json.Marshal(v)
		_, _ = os.Stdout.Write(append(b, '\n'))
	}
	text := func(id, s string) {
		say(map[string]any{"type": "assistant", "message": map[string]any{"id": id, "content": []any{map[string]any{"type": "text", "text": s}}}})
	}
	result := func(isError bool, s string) {
		say(map[string]any{"type": "result", "subtype": "success", "is_error": isError, "result": s})
	}
	switch mode {
	case "exit":
		fmt.Fprintln(os.Stderr, "fatal: the host cannot start")
		os.Exit(3)
	case "exit-limit":
		fmt.Fprintln(os.Stderr, "You have hit your usage limit")
		os.Exit(1)
	case "silent-exit":
		os.Exit(0)
	}
	say(map[string]any{"type": "system", "subtype": "init", "session_id": "host-session-1"})
	switch mode {
	case "ok":
		say(map[string]any{"type": "rate_limit_event", "rate_limit_info": map[string]any{"status": "allowed", "rateLimitType": "five_hour", "resetsAt": 1900000000}})
		text("m1", "heard: "+prompt)
		result(false, "done")
	case "tool":
		text("m1", "before the tool")
		// Like Claude Code, the tool_use goes to the output before the MCP call (spike S3 in checks-cover-everything).
		args := json.RawMessage(`{"state":"working"}`)
		say(map[string]any{"type": "assistant", "message": map[string]any{"id": "m1", "content": []any{
			map[string]any{"type": "tool_use", "id": "toolu_1", "name": "mcp__coordinator__list_threads", "input": args},
		}}})
		res, err := toolsock.Call(context.Background(), os.Getenv(fakeSockEnv), toolsock.Request{Op: "tool", Tool: "list_threads", Args: args}, 20*time.Second)
		if err != nil {
			res.Error = err.Error()
		}
		say(map[string]any{"type": "user", "message": map[string]any{"content": []any{
			map[string]any{"type": "tool_result", "tool_use_id": "toolu_1", "content": res.Text + res.Error},
		}}})
		text("m2", "tool said: "+res.Text+res.Error)
		result(false, "done")
	case "error":
		result(true, "something broke")
	case "limited":
		result(true, "You have reached your usage limit")
	case "hang":
	}
	_, _ = io.Copy(io.Discard, in)
}

// broker is the broker's end of the link.
type broker struct {
	mu     sync.Mutex
	reqs   []*pb.Request
	answer func(*pb.Request) (*pb.Response, error)
}

func (b *broker) all() []*pb.Request {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*pb.Request(nil), b.reqs...)
}

func (b *broker) wakeDone(t *testing.T) *pb.WakeDone {
	t.Helper()
	var out *pb.WakeDone
	for _, r := range b.all() {
		if d := r.GetWakeDone(); d != nil {
			if out != nil {
				t.Fatal("the wake reported done twice")
			}
			out = d
		}
	}
	if out == nil {
		t.Fatal("the wake never reported done")
	}
	return out
}

// liveText is the host's chat text the broker received, in order.
func (b *broker) liveText() []string {
	var out []string
	for _, r := range b.all() {
		for _, ev := range r.GetCoordEvents().GetEvents() {
			if m := ev.GetAgentMessage(); m != nil {
				out = append(out, m.Text)
			}
		}
	}
	return out
}

// connect is a link to a broker that answers with answer. Like the daemon, it connects again whenever the line ends.
func connect(t testing.TB, answer func(*pb.Request) (*pb.Response, error)) (*link.Link, *broker) {
	t.Helper()
	b := &broker{answer: answer}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			b.mu.Lock()
			b.reqs = append(b.reqs, req)
			b.mu.Unlock()
			if b.answer == nil {
				return nil, nil
			}
			res, err := b.answer(req)
			if errors.Is(err, errCut) {
				c.Drop()
			}
			return res, err
		}
		_ = c.Serve(r.Context())
	}))
	ctx, cancel := context.WithCancel(context.Background())
	l := link.New("", nil)
	first, over := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(over)
		for once := sync.OnceFunc(func() { close(first) }); ctx.Err() == nil; {
			ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
			if err != nil {
				continue
			}
			c := wire.New(ws)
			l.Connected(c)
			once()
			_ = c.Serve(ctx)
			l.Dropped(c)
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-over
		srv.Close()
	})
	<-first
	return l, b
}

// errCut, as an answer, ends the line in place of the answer.
var errCut = errors.New("the line is cut")

// runWake runs a wake to its end.
func runWake(s *Service, w *pb.Wake) {
	s.Take(context.Background(), w)
	s.Wait()
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// logBook keeps what a logger was told.
type logBook struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *logBook) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *logBook) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func recording() (*slog.Logger, *logBook) {
	b := &logBook{}
	return slog.New(slog.NewTextHandler(b, nil)), b
}

// noKeys empties the environment of every provider key.
func noKeys(t *testing.T) {
	t.Helper()
	for _, vs := range modelkeys.ByHarness {
		for _, v := range vs {
			t.Setenv(v, "")
		}
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
