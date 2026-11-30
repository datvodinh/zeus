// Command acp is a stand-in for the ACP agents in end-to-end tests, built as opencode, gemini and grok; the binary's
// name picks which. `opencode acp`, `gemini --acp` and `grok agent --no-leader stdio` speak the Agent Client Protocol
// over stdio (sign-in methods, sessions, load with history replay, prompts, cancel, model option, permission
// requests, plan, tool calls) and call the MCP server they are given, following a scenario file (FAKE_SCENARIO)
// instead of a model. `opencode auth login -p openai` and `grok login --device-auth` print a device code like the
// real sign-ins and finish when the test creates <flavor>-device-ok in FAKE_STATE (<flavor>-device-broken makes them
// refuse to start).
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
}

type fake struct {
	flavor   string
	authed   bool
	outMu    sync.Mutex
	recMu    sync.Mutex
	mu       sync.Mutex
	data     string
	stateDir string
	scen     Scenario
	used     map[int]bool
	session  string
	cwd      string
	model    string
	mcp      *mcp.ClientSession
	running  bool
	stop     chan struct{}
	reqN     int
	toolN    int
	waiting  map[string]chan json.RawMessage
	env      map[string]any
	last     map[string]any
	vars     map[string]any
	ctx      context.Context
}

func main() {
	f := &fake{
		flavor: filepath.Base(os.Args[0]), stateDir: os.Getenv("FAKE_STATE"), used: map[int]bool{}, waiting: map[string]chan json.RawMessage{},
		last: map[string]any{}, vars: map[string]any{}, ctx: context.Background(),
	}
	args := strings.Join(os.Args[1:], " ")
	switch f.flavor {
	case "gemini":
		f.data, f.model = os.Getenv("GEMINI_CLI_HOME"), "auto"
	case "grok":
		f.data, f.model = os.Getenv("GROK_HOME"), "grok-4.6"
	default:
		f.flavor, f.data, f.model = "opencode", os.Getenv("XDG_DATA_HOME"), "opencode/big-pickle"
	}
	if f.data == "" {
		f.data = filepath.Join(f.stateDir, f.flavor+"-data")
	}
	switch {
	case f.flavor == "opencode" && strings.HasPrefix(args, "auth login"), f.flavor == "grok" && args == "login --device-auth":
		f.deviceLogin()
		return
	case f.flavor == "opencode" && args == "acp", f.flavor == "gemini" && args == "--acp", f.flavor == "grok" && args == "agent --no-leader stdio":
	default:
		fmt.Fprintln(os.Stderr, "usage: opencode acp | gemini --acp | grok agent --no-leader stdio | opencode auth login | grok login --device-auth")
		os.Exit(2)
	}
	if b, err := os.ReadFile(os.Getenv("FAKE_SCENARIO")); err == nil {
		_ = json.Unmarshal(b, &f.scen)
	}
	f.recordLaunch()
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
}

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:4])
}

func (f *fake) record(kind string, v map[string]any) {
	if f.stateDir == "" {
		return
	}
	f.recMu.Lock()
	defer f.recMu.Unlock()
	v["kind"], v["session"], v["ts"] = kind, f.session, time.Now().UnixMilli()
	b, _ := json.Marshal(v)
	fh, err := os.OpenFile(filepath.Join(f.stateDir, "calls.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = fh.Close() }()
	_, _ = fh.Write(append(b, '\n'))
}

func (f *fake) send(v map[string]any) {
	v["jsonrpc"] = "2.0"
	f.outMu.Lock()
	defer f.outMu.Unlock()
	b, _ := json.Marshal(v)
	_, _ = os.Stdout.Write(append(b, '\n'))
}

func (f *fake) reply(id json.RawMessage, result any) {
	f.send(map[string]any{"id": id, "result": result})
}

func (f *fake) fail(id json.RawMessage, text string) {
	f.send(map[string]any{"id": id, "error": map[string]any{"code": -32603, "message": text}})
}

func (f *fake) update(u map[string]any) {
	f.send(map[string]any{"method": "session/update", "params": map[string]any{"sessionId": f.session, "update": u}})
}

func (f *fake) ask(method string, params any) json.RawMessage {
	f.mu.Lock()
	f.reqN++
	id := strconv.Itoa(f.reqN + 5000)
	ch := make(chan json.RawMessage, 1)
	f.waiting[id] = ch
	f.mu.Unlock()
	f.send(map[string]any{"id": json.RawMessage(id), "method": method, "params": params})
	return <-ch
}

func (f *fake) sessionFile(id string) string {
	return filepath.Join(f.data, "opencode", "sessions", id)
}

func (f *fake) remember(role, text string) {
	fh, err := os.OpenFile(f.sessionFile(f.session), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = fh.Close() }()
	b, _ := json.Marshal(map[string]string{"role": role, "text": text})
	_, _ = fh.Write(append(b, '\n'))
}

// models is the session's model state: $FAKE_STATE/models-<flavor>.json when a test wrote one, else a small list
// of its own (OpenCode's with effort variants, as it lists them).
func (f *fake) models() any {
	if b, err := os.ReadFile(filepath.Join(f.stateDir, "models-"+f.flavor+".json")); err == nil {
		var v any
		if json.Unmarshal(b, &v) == nil {
			return v
		}
	}
	if f.flavor == "opencode" {
		return map[string]any{"currentModelId": "opencode/fake-free", "availableModels": []map[string]any{
			{"modelId": "opencode/fake-free", "name": "OpenCode/Fake Free"},
			{"modelId": "openai/fake-gpt", "name": "OpenAI/Fake GPT"},
			{"modelId": "openai/fake-gpt/low", "name": "OpenAI/Fake GPT (low)"},
			{"modelId": "openai/fake-gpt/high", "name": "OpenAI/Fake GPT (high)"},
			{"modelId": "anthropic/fake-claude", "name": "Anthropic/Fake Claude"},
		}}
	}
	return map[string]any{"currentModelId": f.flavor + "-fake-pro", "availableModels": []map[string]any{
		{"modelId": f.flavor + "-fake-pro", "name": "Fake Pro"}, {"modelId": f.flavor + "-fake-flash", "name": "Fake Flash"},
	}}
}

func (f *fake) handle(m msg) {
	var p map[string]any
	_ = json.Unmarshal(m.Params, &p)
	s := func(k string) string { v, _ := p[k].(string); return v }
	if (m.Method == "session/new" || m.Method == "session/load") && f.flavor != "opencode" && !f.authed && !f.chatgpt() {
		f.record("acp_unauthenticated", map[string]any{})
		f.send(map[string]any{"id": m.ID, "error": map[string]any{"code": -32000, "message": "Authentication required"}})
		return
	}
	switch m.Method {
	case "initialize":
		methods := map[string][]any{
			"opencode": {map[string]any{"id": "opencode-login", "name": "Login with opencode"}},
			"gemini":   {map[string]any{"id": "oauth-personal", "name": "Log in with Google"}, map[string]any{"id": "gemini-api-key", "name": "Gemini API key"}},
			"grok":     {map[string]any{"id": "grok.com", "name": "Grok"}},
		}
		f.reply(m.ID, map[string]any{
			"protocolVersion": 1, "agentCapabilities": map[string]any{
				"loadSession":     true,
				"mcpCapabilities": map[string]any{"http": true, "sse": false}, "promptCapabilities": map[string]any{},
			},
			"authMethods": methods[f.flavor],
		})
	case "authenticate":
		id := s("methodId")
		ok := (f.flavor == "gemini" && id == "gemini-api-key" && os.Getenv("GEMINI_API_KEY") != "") ||
			(f.flavor == "grok" && id == "xai.api_key" && os.Getenv("XAI_API_KEY") != "")
		f.record("acp_auth", map[string]any{"method": id, "ok": ok})
		if !ok {
			f.fail(m.ID, "Authentication failed")
			return
		}
		f.authed = true
		f.reply(m.ID, map[string]any{})
	case "session/set_model":
		f.model = s("modelId")
		f.record("acp_model", map[string]any{"model": f.model, "method": "set_model"})
		f.reply(m.ID, map[string]any{})
	case "session/new":
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		f.session, f.cwd = "ses_"+hex.EncodeToString(b), s("cwd")
		_ = os.MkdirAll(filepath.Dir(f.sessionFile(f.session)), 0o700)
		_ = os.WriteFile(f.sessionFile(f.session), nil, 0o600)
		f.connectMCP(p["mcpServers"])
		f.record("acp_session", map[string]any{"method": "new", "cwd": f.cwd, "mcp": p["mcpServers"]})
		f.reply(m.ID, map[string]any{"sessionId": f.session, "models": f.models()})
	case "session/load":
		id := s("sessionId")
		b, err := os.ReadFile(f.sessionFile(id))
		if err != nil {
			f.record("acp_load_missing", map[string]any{"id": id})
			f.fail(m.ID, "session not found: "+id)
			return
		}
		f.session, f.cwd = id, s("cwd")
		f.connectMCP(p["mcpServers"])
		f.record("acp_session", map[string]any{"method": "load", "cwd": f.cwd})
		for l := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
			var h map[string]string
			if json.Unmarshal([]byte(l), &h) != nil {
				continue
			}
			kind := "agent_message_chunk"
			if h["role"] == "user" {
				kind = "user_message_chunk"
			}
			f.update(map[string]any{"sessionUpdate": kind, "content": map[string]any{"type": "text", "text": "REPLAYED " + h["text"]}})
		}
		f.reply(m.ID, map[string]any{})
	case "session/set_config_option":
		if f.flavor == "gemini" {
			f.send(map[string]any{"id": m.ID, "error": map[string]any{"code": -32601, "message": "method not found: session/set_config_option"}})
			return
		}
		if s("configId") == "model" {
			f.model = s("value")
		}
		f.record("acp_model", map[string]any{"model": f.model})
		f.reply(m.ID, map[string]any{"configOptions": []any{}})
	case "session/prompt":
		f.prompt(m, p)
	case "session/cancel":
		f.record("acp_cancel", map[string]any{})
		f.mu.Lock()
		if f.stop != nil {
			select {
			case f.stop <- struct{}{}:
			default:
			}
		}
		f.mu.Unlock()
	default:
		if len(m.ID) > 0 {
			f.send(map[string]any{"id": m.ID, "error": map[string]any{"code": -32601, "message": "method not found: " + m.Method}})
		}
	}
}
