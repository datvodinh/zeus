package logins

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common/modelkeys"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link"
)

// fakeCodexEnv makes the test binary answer as a Codex app-server: "in" is signed in, "out" is not, "code" is not and
// gives a device code, "refuses" gives none.
const fakeCodexEnv = "LOGINS_FAKE_CODEX"

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeCodexEnv); mode != "" && len(os.Args) > 1 && os.Args[1] == "app-server" {
		fakeCodex(mode)
		return
	}
	os.Exit(m.Run())
}

func fakeCodex(mode string) {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<16), 1<<20)
	out := json.NewEncoder(os.Stdout)
	for in.Scan() {
		var msg struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if json.Unmarshal(in.Bytes(), &msg) != nil || len(msg.ID) == 0 {
			continue
		}
		var result any = map[string]any{}
		switch msg.Method {
		case "initialize":
			result = map[string]any{"userAgent": "codex/0.9.1 (test) fake"}
		case "account/read":
			result = map[string]any{"account": nil, "requiresOpenaiAuth": true}
			if mode == "in" {
				result = map[string]any{"account": map[string]any{"type": "chatgpt"}, "requiresOpenaiAuth": true}
			}
		case "account/login/start":
			switch mode {
			case "code":
				result = map[string]any{"loginId": "l1", "verificationUrl": "https://example.com/device", "userCode": "ABCD-1234"}
			case "refuses":
				_ = out.Encode(map[string]any{"id": msg.ID, "error": map[string]any{"code": -32000, "message": "device codes are switched off"}})
				continue
			}
		case "model/list":
			result = map[string]any{"data": []any{map[string]any{"id": "gpt-test", "displayName": "GPT Test", "isDefault": true}}}
		}
		_ = out.Encode(map[string]any{"id": msg.ID, "result": result})
	}
}

// broker is the broker's end of a daemon connection: it keeps what the daemon called.
type broker struct {
	mu   sync.Mutex
	reqs []*pb.Request
	got  chan struct{}
}

func (b *broker) logins() []*pb.LoginReport {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []*pb.LoginReport
	for _, r := range b.reqs {
		if l := r.GetLoginReport(); l != nil {
			out = append(out, l)
		}
	}
	return out
}

// eventually polls until ok or the deadline.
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

// connect gives a link with a live connection to a broker that answers every call with Ok.
func connect(t *testing.T) (*link.Link, *broker) {
	t.Helper()
	b := &broker{got: make(chan struct{}, 64)}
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
			return nil, nil
		}
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	conn := wire.New(ws)
	go func() { _ = conn.Serve(ctx) }()
	t.Cleanup(func() { conn.Close("test over") })
	l := link.New(srv.URL, func() (*tls.Config, error) { return &tls.Config{MinVersion: tls.VersionTLS13}, nil })
	l.Connected(conn)
	return l, b
}

// bare empties the environment of everything a sign-in is read from, and points the home folders at an empty one.
func bare(t *testing.T) string {
	t.Helper()
	for _, vs := range modelkeys.ByHarness {
		for _, v := range vs {
			t.Setenv(v, "")
		}
	}
	home := t.TempDir()
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "")
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, "claude"))
	t.Setenv("CODEX_HOME", filepath.Join(home, "machine-codex"))
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", filepath.Join(home, "no-binaries"))
	return home
}

func service(t *testing.T, bins map[string]string) (*Service, string) {
	t.Helper()
	l, _ := connect(t)
	dir := t.TempDir()
	return New(dir, bins, quiet(), l), dir
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// jwt is an unsigned token whose payload is the claims.
func jwt(t *testing.T, claims map[string]any) string {
	t.Helper()
	b, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	return "eyJhbGciOiJub25lIn0." + base64.RawURLEncoding.EncodeToString(b) + ".sig"
}
