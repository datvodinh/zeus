// Command codex is a stand-in for the Codex CLI's app-server in end-to-end tests. It speaks the app-server JSON-RPC
// over stdio (initialize, account, device and API key sign-in, thread/start and resume, turns, approvals as server
// requests, plan, usage, interrupt) and calls the MCP server from the thread's config, following a scenario file
// (FAKE_SCENARIO) instead of a model. Sign-in lives in CODEX_HOME/auth.json like the real one.
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type msg struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  json.RawMessage `json:"error,omitempty"`
}

type fake struct {
	// tokens is the ChatGPT access token a client signed in with over chatgptAuthTokens (nothing on disk).
	tokens   string
	outMu    sync.Mutex
	recMu    sync.Mutex
	mu       sync.Mutex
	home     string
	stateDir string
	scen     Scenario
	used     map[int]bool
	thread   string
	cwd      string
	model    string
	mcp      *mcp.ClientSession
	mcpName  string
	running  bool
	turnID   string
	turnN    int
	itemN    int
	reqN     int
	waiting  map[string]chan json.RawMessage
	stop     chan struct{}
	env      map[string]any
	last     map[string]any
	vars     map[string]any
	ctx      context.Context
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "app-server" {
		fmt.Fprintln(os.Stderr, "usage: codex app-server")
		os.Exit(2)
	}
	f := &fake{
		home: os.Getenv("CODEX_HOME"), stateDir: os.Getenv("FAKE_STATE"), used: map[int]bool{}, waiting: map[string]chan json.RawMessage{},
		last: map[string]any{}, vars: map[string]any{}, ctx: context.Background(), model: "gpt-5.5-codex",
	}
	if f.home == "" {
		f.home = filepath.Join(f.stateDir, "codex-home")
	}
	if b, err := os.ReadFile(os.Getenv("FAKE_SCENARIO")); err == nil {
		_ = json.Unmarshal(b, &f.scen)
	}
	f.record("cx_launch", map[string]any{"home": f.home, "has_openai_env": os.Getenv("OPENAI_API_KEY") != ""})
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 16<<20)
	for in.Scan() {
		var m msg
		if json.Unmarshal(in.Bytes(), &m) != nil {
			continue
		}
		if m.Method == "" && len(m.ID) > 0 {
			f.mu.Lock()
			ch := f.waiting[string(m.ID)]
			delete(f.waiting, string(m.ID))
			f.mu.Unlock()
			if ch != nil {
				ch <- m.Result
			}
			continue
		}
		f.handle(m)
	}
	if f.mcp != nil {
		_ = f.mcp.Close()
	}
}

func hashOf(s string) string {
	if s == "" {
		return ""
	}
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:4])
}

func randID(p string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return p + hex.EncodeToString(b)
}

func (f *fake) record(kind string, v map[string]any) {
	if f.stateDir == "" {
		return
	}
	f.recMu.Lock()
	defer f.recMu.Unlock()
	v["kind"], v["session"], v["ts"] = kind, f.thread, time.Now().UnixMilli()
	b, _ := json.Marshal(v)
	fh, err := os.OpenFile(filepath.Join(f.stateDir, "calls.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = fh.Close() }()
	_, _ = fh.Write(append(b, '\n'))
}

func (f *fake) send(v any) {
	f.outMu.Lock()
	defer f.outMu.Unlock()
	b, _ := json.Marshal(v)
	_, _ = os.Stdout.Write(append(b, '\n'))
}

func (f *fake) reply(id json.RawMessage, result any) {
	f.send(map[string]any{"id": id, "result": result})
}

func (f *fake) fail(id json.RawMessage, text string) {
	f.send(map[string]any{"id": id, "error": map[string]any{"code": -32600, "message": text}})
}

func (f *fake) note(method string, params any) {
	f.send(map[string]any{"method": method, "params": params, "emittedAtMs": time.Now().UnixMilli()})
}

// ask sends a server request and waits for the client's answer.
func (f *fake) ask(method string, params any) json.RawMessage {
	f.mu.Lock()
	f.reqN++
	id := strconv.Itoa(f.reqN + 1000)
	ch := make(chan json.RawMessage, 1)
	f.waiting[id] = ch
	f.mu.Unlock()
	f.send(map[string]any{"id": json.RawMessage(id), "method": method, "params": params})
	return <-ch
}

// models is model/list: $FAKE_STATE/models-codex.json when a test wrote one, else a small list of its own.
func (f *fake) models() any {
	if b, err := os.ReadFile(filepath.Join(f.stateDir, "models-codex.json")); err == nil {
		var v any
		if json.Unmarshal(b, &v) == nil {
			return v
		}
	}
	efforts := []map[string]any{{"reasoningEffort": "low"}, {"reasoningEffort": "medium"}, {"reasoningEffort": "high"}}
	return []map[string]any{
		{
			"id": "fake-codex-large", "model": "fake-codex-large", "displayName": "Fake Large", "description": "The fake's default",
			"hidden": false, "isDefault": true, "supportedReasoningEfforts": efforts, "defaultReasoningEffort": "medium",
		},
		{
			"id": "fake-codex-small", "model": "fake-codex-small", "displayName": "Fake Small", "description": "Fast and small",
			"hidden": false, "isDefault": false, "supportedReasoningEfforts": efforts, "defaultReasoningEffort": "low",
		},
	}
}

func (f *fake) handle(m msg) {
	var p map[string]any
	_ = json.Unmarshal(m.Params, &p)
	s := func(k string) string { v, _ := p[k].(string); return v }
	switch m.Method {
	case "initialize":
		f.reply(m.ID, map[string]any{"userAgent": "fake/0", "codexHome": f.home, "platformFamily": "unix", "platformOs": "linux"})
	case "initialized":
	case "account/read":
		if p["refreshToken"] == true {
			f.renew(m)
			return
		}
		acc := f.account()
		f.record("cx_account", map[string]any{"signed_in": acc != nil})
		f.reply(m.ID, map[string]any{"account": acc, "requiresOpenaiAuth": true})
	case "account/login/start":
		switch s("type") {
		case "apiKey":
			_ = os.MkdirAll(f.home, 0o700)
			_ = os.WriteFile(f.authFile(), []byte(`{"mode":"apikey"}`), 0o600)
			f.record("cx_api_key", map[string]any{"hash": hashOf(s("apiKey")), "home": f.home})
			f.reply(m.ID, map[string]any{"type": "apiKey"})
		case "chatgptAuthTokens":
			f.tokens = s("accessToken")
			f.record("cx_tokens_login", map[string]any{
				"hash": hashOf(f.tokens), "account": s("chatgptAccountId"), "plan": s("chatgptPlanType"),
				"home_has_auth": fileExists(f.authFile()),
			})
			f.reply(m.ID, map[string]any{"type": "chatgptAuthTokens"})
		case "chatgptDeviceCode":
			id := randID("login_")
			f.record("cx_device_login", map[string]any{"home": f.home})
			f.reply(m.ID, map[string]any{"type": "chatgptDeviceCode", "loginId": id, "verificationUrl": "https://auth.openai.com/codex/device", "userCode": "FAKE-" + strings.ToUpper(id[6:10])})
			go f.deviceWait(id)
		default:
			f.fail(m.ID, "unsupported login type")
		}
	case "model/list":
		f.record("cx_models", map[string]any{"signed_in": f.account() != nil})
		f.reply(m.ID, map[string]any{"data": f.models(), "nextCursor": nil})
	case "account/login/cancel":
		f.reply(m.ID, map[string]any{"status": "canceled"})
	case "thread/start", "thread/resume":
		f.startThread(m, p)
	case "turn/start":
		f.startTurn(m, p)
	case "turn/interrupt":
		f.record("cx_interrupt", map[string]any{"turn": s("turnId")})
		f.mu.Lock()
		if f.stop != nil {
			select {
			case f.stop <- struct{}{}:
			default:
			}
		}
		f.mu.Unlock()
		f.reply(m.ID, map[string]any{})
	default:
		if len(m.ID) > 0 {
			f.send(map[string]any{"id": m.ID, "error": map[string]any{"code": -32601, "message": "method not found: " + m.Method}})
		}
	}
}

func (f *fake) startThread(m msg, p map[string]any) {
	s := func(k string) string { v, _ := p[k].(string); return v }
	if f.account() == nil {
		f.fail(m.ID, "not signed in")
		return
	}
	resumed := m.Method == "thread/resume"
	id := randID("th_")
	if resumed {
		id = s("threadId")
		if _, err := os.Stat(filepath.Join(f.home, "sessions", id)); err != nil {
			f.record("cx_resume_missing", map[string]any{"thread": id})
			f.fail(m.ID, "no rollout found for thread id "+id)
			return
		}
	}
	f.thread, f.cwd = id, s("cwd")
	if v := s("model"); v != "" {
		f.model = v
	}
	_ = os.MkdirAll(filepath.Join(f.home, "sessions"), 0o700)
	_ = os.WriteFile(filepath.Join(f.home, "sessions", id), nil, 0o600)
	cfg, _ := p["config"].(map[string]any)
	servers, _ := cfg["mcp_servers"].(map[string]any)
	names := []string{}
	for n := range servers {
		names = append(names, n)
	}
	f.record("cx_start", map[string]any{
		"method": m.Method, "resumed": resumed, "cwd": f.cwd, "approval": p["approvalPolicy"], "sandbox": p["sandbox"],
		"model": f.model, "instructions": s("developerInstructions"), "mcp": names, "config": cfg, "home": f.home, "has_openai_env": os.Getenv("OPENAI_API_KEY") != "",
	})
	f.connectMCP(servers)
	f.reply(m.ID, map[string]any{
		"thread": map[string]any{"id": id}, "model": f.model, "modelProvider": "openai", "cwd": f.cwd,
		"approvalPolicy": p["approvalPolicy"], "sandbox": map[string]any{"type": "dangerFullAccess"},
	})
	f.note("thread/started", map[string]any{"thread": map[string]any{"id": id}})
}
