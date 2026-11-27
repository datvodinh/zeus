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
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Scenario is a list of rules; the first rule whose match strings all occur in the prompt runs.
type Scenario struct {
	Rules []Rule `json:"rules"`
}

// Rule is one scripted turn.
type Rule struct {
	Match []string `json:"match"`
	Once  bool     `json:"once"`
	Model string   `json:"model"`
	Steps []Step   `json:"steps"`
}

// Step is one model action.
type Step struct {
	Text    string              `json:"text,omitempty"`
	Think   string              `json:"think,omitempty"`
	Cmd     string              `json:"cmd,omitempty"`
	Write   map[string]string   `json:"write,omitempty"`
	MCP     string              `json:"mcp,omitempty"`
	Args    map[string]any      `json:"args,omitempty"`
	Todo    []map[string]string `json:"todo,omitempty"`
	SleepMs int                 `json:"sleep_ms,omitempty"`
	Fail    string              `json:"fail,omitempty"`
	Exit    bool                `json:"exit,omitempty"`
	Limit   bool                `json:"limit,omitempty"`
}

var keyVars = map[string]string{"ANTHROPIC_API_KEY": "anthropic", "OPENAI_API_KEY": "openai", "OPENROUTER_API_KEY": "openrouter",
	"GOOGLE_GENERATIVE_AI_API_KEY": "google", "XAI_API_KEY": "xai", "OPENCODE_API_KEY": "opencode", "CLAUDE_CODE_OAUTH_TOKEN": "claude",
	"GEMINI_API_KEY": "google", "GOOGLE_API_KEY": "google"}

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
	f := &fake{flavor: filepath.Base(os.Args[0]), stateDir: os.Getenv("FAKE_STATE"), used: map[int]bool{}, waiting: map[string]chan json.RawMessage{},
		last: map[string]any{}, vars: map[string]any{}, ctx: context.Background()}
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

func (f *fake) authFile() string {
	if f.flavor == "grok" {
		return filepath.Join(f.data, "auth.json")
	}
	return filepath.Join(f.data, "opencode", "auth.json")
}

// chatgpt says whether the agent's own subscription sign-in is there: ChatGPT for OpenCode, Grok for Grok.
func (f *fake) chatgpt() bool {
	b, err := os.ReadFile(f.authFile())
	if f.flavor == "grok" {
		return err == nil && strings.Contains(string(b), `"refresh_token"`)
	}
	return err == nil && strings.Contains(string(b), `"oauth"`)
}

func (f *fake) deviceLogin() {
	f.record("acp_device_login", map[string]any{"flavor": f.flavor, "args": os.Args[1:], "data": f.data})
	if _, err := os.Stat(filepath.Join(f.stateDir, f.flavor+"-device-broken")); err == nil {
		fmt.Println("Error: the headless sign-in was refused")
		os.Exit(1)
	}
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	code := strings.ToUpper(hex.EncodeToString(b))
	if f.flavor == "grok" {
		fmt.Printf("\nTo sign in, open this URL in your browser:\n\n  https://accounts.x.ai/oauth2/device?user_code=GRFK-%s\n\nConfirm this code in your browser:\n\n  GRFK-%s\n\nWaiting for authorization...\n", code, code)
	} else {
		fmt.Printf("\x1b[0m┌  Add credential\n│\n●  Go to: https://auth.openai.com/codex/device\n│\n●  Enter code: OCFK-%s\n│\n", code)
	}
	for range 1200 {
		if f.flavor != "grok" {
			fmt.Print("◒  Waiting for authorization")
		}
		if _, err := os.Stat(filepath.Join(f.stateDir, f.flavor+"-device-ok")); err == nil {
			_ = os.MkdirAll(filepath.Dir(f.authFile()), 0o700)
			auth := `{"openai":{"type":"oauth","access":"fake","refresh":"fake","expires":0}}`
			if f.flavor == "grok" {
				auth = `{"https://auth.x.ai::b1a00492-073a-47ea-816f-4c329264a828":{"key":"fake","refresh_token":"fake","expires_at":4102444800}}`
			}
			_ = os.WriteFile(f.authFile(), []byte(auth), 0o600)
			f.record("acp_device_done", map[string]any{"flavor": f.flavor, "ok": true})
			fmt.Println("\nSigned in")
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	os.Exit(1)
}

// recordLaunch notes how logins reached the process: key variables in the environment (there should be none) and
// keys given through config files (their hashes, never values).
func (f *fake) recordLaunch() {
	keyEnv := []string{}
	for k := range keyVars {
		if os.Getenv(k) != "" {
			keyEnv = append(keyEnv, k)
		}
	}
	var cfg map[string]any
	raw := os.Getenv("OPENCODE_CONFIG_CONTENT")
	_ = json.Unmarshal([]byte(raw), &cfg)
	keys := map[string]any{}
	files := []string{}
	if ps, ok := cfg["provider"].(map[string]any); ok {
		for p, v := range ps {
			o, _ := v.(map[string]any)["options"].(map[string]any)
			ref, _ := o["apiKey"].(string)
			if path, ok := strings.CutPrefix(ref, "{file:"); ok {
				path = strings.TrimSuffix(path, "}")
				files = append(files, path)
				if b, err := os.ReadFile(path); err == nil {
					keys[p] = hashOf(string(b))
				}
			}
		}
	}
	rec := map[string]any{"flavor": f.flavor, "data": f.data, "key_env": keyEnv, "keys": keys, "key_files": files, "permission": cfg["permission"],
		"tools": cfg["tools"], "chatgpt": f.chatgpt(), "config_has_key": strings.Contains(raw, "sk-")}
	if f.flavor == "gemini" {
		var settings map[string]any
		if b, err := os.ReadFile(filepath.Join(f.data, ".gemini", "settings.json")); err == nil {
			_ = json.Unmarshal(b, &settings)
		}
		rec["settings"] = settings
	}
	if f.flavor != "opencode" {
		for _, k := range keyEnv {
			keys[keyVars[k]] = hashOf(os.Getenv(k))
		}
	}
	f.record("acp_launch", rec)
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
	id := fmt.Sprint(f.reqN + 5000)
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
		{"modelId": f.flavor + "-fake-pro", "name": "Fake Pro"}, {"modelId": f.flavor + "-fake-flash", "name": "Fake Flash"}}}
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
		methods := map[string][]any{"opencode": {map[string]any{"id": "opencode-login", "name": "Login with opencode"}},
			"gemini": {map[string]any{"id": "oauth-personal", "name": "Log in with Google"}, map[string]any{"id": "gemini-api-key", "name": "Gemini API key"}},
			"grok":   {map[string]any{"id": "grok.com", "name": "Grok"}}}
		f.reply(m.ID, map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{"loadSession": true,
			"mcpCapabilities": map[string]any{"http": true, "sse": false}, "promptCapabilities": map[string]any{}},
			"authMethods": methods[f.flavor]})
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
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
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

func (f *fake) prompt(m msg, p map[string]any) {
	var text strings.Builder
	if items, ok := p["prompt"].([]any); ok {
		for _, it := range items {
			if o, ok := it.(map[string]any); ok {
				if t, _ := o["text"].(string); t != "" {
					text.WriteString(t)
				}
			}
		}
	}
	f.mu.Lock()
	if f.running {
		f.mu.Unlock()
		f.record("acp_prompt_refused", map[string]any{})
		f.fail(m.ID, "a prompt is already running")
		return
	}
	f.running = true
	f.stop = make(chan struct{}, 1)
	f.mu.Unlock()
	go func() {
		stop := f.runPrompt(text.String())
		f.mu.Lock()
		f.running = false
		f.mu.Unlock()
		if stop == "limit" {
			f.fail(m.ID, "You've reached your usage limit for this plan. Try again in 2h30m.")
			return
		}
		f.reply(m.ID, map[string]any{"stopReason": stop})
	}()
}

func (f *fake) runPrompt(input string) string {
	f.record("acp_prompt", map[string]any{"input": input, "model": f.model})
	f.remember("user", input)
	f.env = map[string]any{}
	lines := strings.Split(input, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); strings.HasPrefix(l, "{") && json.Unmarshal([]byte(l), &f.env) == nil {
			break
		}
	}
	var rule *Rule
	for i := range f.scen.Rules {
		r := &f.scen.Rules[i]
		if (r.Once && f.used[i]) || (r.Model != "" && r.Model != f.model) {
			continue
		}
		ok := true
		for _, mt := range r.Match {
			if !strings.Contains(input, mt) {
				ok = false
				break
			}
		}
		if ok {
			f.used[i] = true
			rule = r
			break
		}
	}
	if rule == nil {
		f.text("I have nothing scripted for this.")
		return "end_turn"
	}
	for _, st := range rule.Steps {
		switch {
		case st.SleepMs > 0:
			select {
			case <-time.After(time.Duration(st.SleepMs) * time.Millisecond):
			case <-f.stop:
				f.record("interrupted", map[string]any{})
				return "cancelled"
			}
		case st.Text != "":
			f.text(f.expand(st.Text))
		case st.Think != "":
			f.update(map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]any{"type": "text", "text": st.Think}})
		case st.Cmd != "":
			f.command(f.expand(st.Cmd))
		case st.Write != nil:
			f.write(st.Write["path"], f.expand(st.Write["content"]))
		case st.MCP != "":
			f.callMCP(st.MCP, f.expandMap(st.Args))
		case st.Todo != nil:
			entries := []any{}
			for _, t := range st.Todo {
				entries = append(entries, map[string]any{"content": t["content"], "status": t["status"], "priority": "medium"})
			}
			f.update(map[string]any{"sessionUpdate": "plan", "entries": entries})
		case st.Fail != "":
			fmt.Fprintln(os.Stderr, st.Fail)
			os.Exit(1)
		case st.Limit:
			return "limit"
		case st.Exit:
			go func() {
				time.Sleep(300 * time.Millisecond)
				os.Exit(0)
			}()
			return "end_turn"
		}
	}
	return "end_turn"
}

func (f *fake) text(t string) {
	words := strings.SplitAfter(t, " ")
	for i := 0; i < len(words); i += 3 {
		f.update(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": strings.Join(words[i:min(i+3, len(words))], "")}})
	}
	f.remember("agent", t)
}

func (f *fake) toolID() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.toolN++
	return fmt.Sprintf("call_%d", f.toolN)
}

func (f *fake) permit(tc map[string]any) bool {
	res := f.ask("session/request_permission", map[string]any{"sessionId": f.session, "toolCall": tc, "options": []any{
		map[string]any{"optionId": "once", "name": "Allow once", "kind": "allow_once"},
		map[string]any{"optionId": "always", "name": "Always allow", "kind": "allow_always"},
		map[string]any{"optionId": "reject", "name": "Reject", "kind": "reject_once"}}})
	var r struct {
		Outcome struct {
			Outcome  string `json:"outcome"`
			OptionID string `json:"optionId"`
		} `json:"outcome"`
	}
	_ = json.Unmarshal(res, &r)
	f.record("acp_permission", map[string]any{"title": tc["title"], "kind": tc["kind"], "outcome": r.Outcome.Outcome, "option": r.Outcome.OptionID})
	return r.Outcome.Outcome == "selected" && (r.Outcome.OptionID == "once" || r.Outcome.OptionID == "always")
}

func (f *fake) command(command string) {
	id := f.toolID()
	tc := map[string]any{"toolCallId": id, "title": command, "kind": "execute", "status": "pending", "rawInput": map[string]any{"command": command, "description": "run it"}}
	f.update(merge(map[string]any{"sessionUpdate": "tool_call"}, tc))
	if !f.permit(map[string]any{"toolCallId": id, "title": command, "kind": "execute", "rawInput": map[string]any{"command": command}}) {
		f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "failed",
			"content": []any{map[string]any{"type": "content", "content": map[string]any{"type": "text", "text": "The user rejected permission to use this tool"}}}})
		return
	}
	f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "in_progress"})
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = f.cwd
	out, err := cmd.CombinedOutput()
	f.record("exec", map[string]any{"command": command, "ok": err == nil})
	status := "completed"
	if err != nil {
		status = "failed"
	}
	f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": status, "rawOutput": map[string]any{"output": string(out)},
		"content": []any{map[string]any{"type": "content", "content": map[string]any{"type": "text", "text": string(out)}}}})
}

func (f *fake) write(path, content string) {
	full := path
	if !filepath.IsAbs(full) {
		full = filepath.Join(f.cwd, path)
	}
	id := f.toolID()
	f.update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": id, "title": "write", "kind": "edit", "status": "pending",
		"rawInput": map[string]any{"filePath": full, "content": content}, "locations": []any{map[string]any{"path": full}}})
	if !f.permit(map[string]any{"toolCallId": id, "title": "write", "kind": "edit", "rawInput": map[string]any{"filePath": full}}) {
		f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "failed"})
		return
	}
	status := "completed"
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		status = "failed"
	}
	f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": status,
		"content": []any{map[string]any{"type": "diff", "path": full, "oldText": nil, "newText": content}}})
}

func (f *fake) callMCP(tool string, args map[string]any) {
	id := f.toolID()
	f.update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": id, "title": "agent_" + tool, "kind": "other", "status": "in_progress", "rawInput": args})
	if f.mcp == nil {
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
	for k, v := range f.last {
		f.vars[k] = v
	}
	f.record("mcp", map[string]any{"tool": tool, "args": args, "result": sb.String(), "is_error": res.IsError})
	status := "completed"
	if res.IsError {
		status = "failed"
	}
	f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": status,
		"content": []any{map[string]any{"type": "content", "content": map[string]any{"type": "text", "text": sb.String()}}}})
}

func merge(a, b map[string]any) map[string]any {
	for k, v := range b {
		a[k] = v
	}
	return a
}

var tmpl = regexp.MustCompile(`\{\{(env|last|var)\.([a-zA-Z0-9_]+)\}\}`)

func (f *fake) expand(s string) string {
	return tmpl.ReplaceAllStringFunc(s, func(m string) string {
		p := tmpl.FindStringSubmatch(m)
		src := f.env
		switch p[1] {
		case "last":
			src = f.last
		case "var":
			src = f.vars
		}
		if v, ok := src[p[2]]; ok {
			return fmt.Sprint(v)
		}
		return ""
	})
}

func (f *fake) expandMap(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = f.expand(s)
		} else {
			out[k] = v
		}
	}
	return out
}
