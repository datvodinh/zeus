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
	"encoding/base64"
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

// Scenario is a list of rules; the first rule whose match strings all occur in the turn's input runs.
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
	Usage   float64             `json:"usage,omitempty"`
	Limit   bool                `json:"limit,omitempty"`
	Fail    string              `json:"fail,omitempty"`
	Exit    bool                `json:"exit,omitempty"`
	// Refresh asks the client for fresh ChatGPT tokens (account/chatgptAuthTokens/refresh), as Codex does when the
	// backend refuses the access token.
	Refresh bool `json:"refresh,omitempty"`
}

type msg struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  json.RawMessage `json:"error,omitempty"`
}

type fake struct {
	// tokens is the ChatGPT access token a client signed in with over chatgptAuthTokens (nothing on disk).
	tokens string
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
	f := &fake{home: os.Getenv("CODEX_HOME"), stateDir: os.Getenv("FAKE_STATE"), used: map[int]bool{}, waiting: map[string]chan json.RawMessage{},
		last: map[string]any{}, vars: map[string]any{}, ctx: context.Background(), model: "gpt-5.5-codex"}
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
	id := fmt.Sprint(f.reqN + 1000)
	ch := make(chan json.RawMessage, 1)
	f.waiting[id] = ch
	f.mu.Unlock()
	f.send(map[string]any{"id": json.RawMessage(id), "method": method, "params": params})
	return <-ch
}

func (f *fake) authFile() string { return filepath.Join(f.home, "auth.json") }

// jwt is an unsigned token with these claims, shaped like OpenAI's.
func jwt(claims map[string]any) string {
	b, _ := json.Marshal(claims)
	enc := base64.RawURLEncoding
	return enc.EncodeToString([]byte(`{"alg":"none"}`)) + "." + enc.EncodeToString(b) + ".sig"
}

// chatgptFile is the auth.json a ChatGPT sign-in writes; generation n numbers the tokens a renewal replaces.
func chatgptFile(n int) []byte {
	now := time.Now()
	auth := map[string]any{"chatgpt_account_id": "acct-fake", "chatgpt_plan_type": "plus"}
	b, _ := json.Marshal(map[string]any{"auth_mode": "chatgpt", "OPENAI_API_KEY": nil, "last_refresh": now.UTC().Format(time.RFC3339),
		"tokens": map[string]any{
			"id_token":      jwt(map[string]any{"email": "dev@example.com", "https://api.openai.com/auth": auth, "exp": now.Add(time.Hour).Unix()}),
			"access_token":  jwt(map[string]any{"gen": n, "exp": now.Add(240 * time.Hour).Unix(), "https://api.openai.com/auth": auth}),
			"refresh_token": fmt.Sprintf("rt-fake-%d", n), "account_id": "acct-fake"}})
	return b
}

func (f *fake) account() any {
	if f.tokens != "" {
		return map[string]any{"type": "chatgpt", "email": "dev@example.com", "planType": "plus"}
	}
	b, err := os.ReadFile(f.authFile())
	if err != nil {
		if os.Getenv("FAKE_CODEX_SIGNED_OUT") != "" {
			return nil
		}
		return map[string]any{"type": "chatgpt", "email": "dev@example.com", "planType": "plus"}
	}
	var a struct {
		Mode string `json:"mode"`
	}
	_ = json.Unmarshal(b, &a)
	if a.Mode == "apikey" {
		return map[string]any{"type": "apiKey"}
	}
	return map[string]any{"type": "chatgpt", "email": "dev@example.com", "planType": "plus"}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// renew is account/read {refreshToken: true}: the stored refresh token is traded for a new file, as Codex does. A
// test makes the vendor refuse it with codex-renew-refused in FAKE_STATE.
func (f *fake) renew(m msg) {
	b, err := os.ReadFile(f.authFile())
	var a struct {
		Tokens struct {
			Refresh string `json:"refresh_token"`
		} `json:"tokens"`
	}
	if err != nil || json.Unmarshal(b, &a) != nil || a.Tokens.Refresh == "" {
		f.record("cx_renew", map[string]any{"ok": false, "why": "no file"})
		f.fail(m.ID, "not signed in")
		return
	}
	if fileExists(filepath.Join(f.stateDir, "codex-renew-refused")) {
		f.record("cx_renew", map[string]any{"ok": false, "why": "refused", "refresh": a.Tokens.Refresh})
		f.fail(m.ID, "refresh_token_reused: Your refresh token has already been used to generate a new access token")
		return
	}
	n := 1
	_, _ = fmt.Sscanf(a.Tokens.Refresh, "rt-fake-%d", &n)
	_ = os.WriteFile(f.authFile(), chatgptFile(n+1), 0o600)
	f.record("cx_renew", map[string]any{"ok": true, "from": a.Tokens.Refresh, "to": fmt.Sprintf("rt-fake-%d", n+1)})
	f.reply(m.ID, map[string]any{"account": f.account(), "requiresOpenaiAuth": true})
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
		{"id": "fake-codex-large", "model": "fake-codex-large", "displayName": "Fake Large", "description": "The fake's default",
			"hidden": false, "isDefault": true, "supportedReasoningEfforts": efforts, "defaultReasoningEffort": "medium"},
		{"id": "fake-codex-small", "model": "fake-codex-small", "displayName": "Fake Small", "description": "Fast and small",
			"hidden": false, "isDefault": false, "supportedReasoningEfforts": efforts, "defaultReasoningEffort": "low"},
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
			f.record("cx_tokens_login", map[string]any{"hash": hashOf(f.tokens), "account": s("chatgptAccountId"), "plan": s("chatgptPlanType"),
				"home_has_auth": fileExists(f.authFile())})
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

// deviceWait finishes a device sign-in when the test approves (or denies) it through a file.
func (f *fake) deviceWait(id string) {
	for range 1200 {
		if _, err := os.Stat(filepath.Join(f.stateDir, "codex-device-ok")); err == nil {
			_ = os.MkdirAll(f.home, 0o700)
			_ = os.WriteFile(f.authFile(), chatgptFile(1), 0o600)
			f.record("cx_device_done", map[string]any{"ok": true})
			f.note("account/login/completed", map[string]any{"loginId": id, "success": true, "error": nil})
			f.note("account/updated", map[string]any{"authMode": "chatgpt"})
			return
		}
		if exp := filepath.Join(f.stateDir, "codex-device-expire"); os.Remove(exp) == nil {
			f.record("cx_device_done", map[string]any{"ok": false, "expired": true})
			f.note("account/login/completed", map[string]any{"loginId": id, "success": false, "error": "The device code expired"})
			return
		}
		if _, err := os.Stat(filepath.Join(f.stateDir, "codex-device-deny")); err == nil {
			f.record("cx_device_done", map[string]any{"ok": false})
			f.note("account/login/completed", map[string]any{"loginId": id, "success": false, "error": "The code was denied"})
			return
		}
		time.Sleep(100 * time.Millisecond)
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
	f.record("cx_start", map[string]any{"method": m.Method, "resumed": resumed, "cwd": f.cwd, "approval": p["approvalPolicy"], "sandbox": p["sandbox"],
		"model": f.model, "instructions": s("developerInstructions"), "mcp": names, "config": cfg, "home": f.home, "has_openai_env": os.Getenv("OPENAI_API_KEY") != ""})
	f.connectMCP(servers)
	f.reply(m.ID, map[string]any{"thread": map[string]any{"id": id}, "model": f.model, "modelProvider": "openai", "cwd": f.cwd,
		"approvalPolicy": p["approvalPolicy"], "sandbox": map[string]any{"type": "dangerFullAccess"}})
	f.note("thread/started", map[string]any{"thread": map[string]any{"id": id}})
}

func (f *fake) connectMCP(servers map[string]any) {
	for name, raw := range servers {
		sv, _ := raw.(map[string]any)
		c := mcp.NewClient(&mcp.Implementation{Name: "fake-codex", Version: "0"}, nil)
		var tr mcp.Transport
		if u, _ := sv["url"].(string); u != "" {
			h := map[string]string{}
			if hs, ok := sv["http_headers"].(map[string]any); ok {
				for k, v := range hs {
					h[k] = fmt.Sprint(v)
				}
			}
			tr = &mcp.StreamableClientTransport{Endpoint: u, HTTPClient: &http.Client{Transport: headerRT{h}}}
		} else {
			cmdName, _ := sv["command"].(string)
			var args []string
			if as, ok := sv["args"].([]any); ok {
				for _, a := range as {
					args = append(args, fmt.Sprint(a))
				}
			}
			cmd := exec.Command(cmdName, args...)
			cmd.Env = os.Environ()
			if es, ok := sv["env"].(map[string]any); ok {
				for k, v := range es {
					cmd.Env = append(cmd.Env, k+"="+fmt.Sprint(v))
				}
			}
			cmd.Stderr = os.Stderr
			tr = &mcp.CommandTransport{Command: cmd}
		}
		sess, err := c.Connect(f.ctx, tr, nil)
		if err != nil {
			f.record("mcp_connect", map[string]any{"error": err.Error()})
			continue
		}
		f.record("mcp_connect", map[string]any{"name": name})
		f.mcp, f.mcpName = sess, name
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

func (f *fake) startTurn(m msg, p map[string]any) {
	var input strings.Builder
	if items, ok := p["input"].([]any); ok {
		for _, it := range items {
			if o, ok := it.(map[string]any); ok {
				if t, _ := o["text"].(string); t != "" {
					input.WriteString(t)
				}
			}
		}
	}
	f.mu.Lock()
	if f.running {
		f.mu.Unlock()
		f.record("cx_turn_refused", map[string]any{})
		f.fail(m.ID, "a turn is already running")
		return
	}
	f.running = true
	f.turnN++
	f.turnID = fmt.Sprintf("turn_%d", f.turnN)
	f.stop = make(chan struct{}, 1)
	if v, _ := p["model"].(string); v != "" {
		f.model = v
	}
	turn := f.turnID
	f.mu.Unlock()
	f.reply(m.ID, map[string]any{"turn": map[string]any{"id": turn, "status": "inProgress", "items": []any{}}})
	f.note("turn/started", map[string]any{"threadId": f.thread, "turn": map[string]any{"id": turn, "status": "inProgress", "items": []any{}}})
	go f.runTurn(turn, input.String())
}

func (f *fake) item(kind string, fields map[string]any) map[string]any {
	f.mu.Lock()
	f.itemN++
	id := fmt.Sprintf("item_%d", f.itemN)
	f.mu.Unlock()
	it := map[string]any{"type": kind, "id": id}
	for k, v := range fields {
		it[k] = v
	}
	return it
}

func (f *fake) started(turn string, it map[string]any) {
	f.note("item/started", map[string]any{"threadId": f.thread, "turnId": turn, "item": it, "startedAtMs": time.Now().UnixMilli()})
}

func (f *fake) completed(turn string, it map[string]any) {
	f.note("item/completed", map[string]any{"threadId": f.thread, "turnId": turn, "item": it, "completedAtMs": time.Now().UnixMilli()})
}

func (f *fake) runTurn(turn, input string) {
	f.record("cx_turn", map[string]any{"input": input, "model": f.model, "turn": turn})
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
		f.text(turn, "I have nothing scripted for this.")
		f.end(turn, "completed", nil)
		return
	}
	for _, st := range rule.Steps {
		switch {
		case st.SleepMs > 0:
			select {
			case <-time.After(time.Duration(st.SleepMs) * time.Millisecond):
			case <-f.stop:
				f.record("interrupted", map[string]any{})
				f.end(turn, "interrupted", nil)
				return
			}
		case st.Refresh:
			raw := f.ask("account/chatgptAuthTokens/refresh", map[string]any{"reason": "unauthorized", "previousAccountId": "acct-fake"})
			var r struct {
				Access  string `json:"accessToken"`
				Account string `json:"chatgptAccountId"`
			}
			_ = json.Unmarshal(raw, &r)
			if r.Access != "" {
				f.tokens = r.Access
			}
			f.record("cx_tokens_refreshed", map[string]any{"hash": hashOf(r.Access), "account": r.Account})
		case st.Text != "":
			f.text(turn, f.expand(st.Text))
		case st.Think != "":
			it := f.item("reasoning", map[string]any{"summary": []string{}, "content": []string{}})
			f.started(turn, it)
			f.note("item/reasoning/summaryTextDelta", map[string]any{"threadId": f.thread, "turnId": turn, "itemId": it["id"], "delta": st.Think, "summaryIndex": 0})
			it["summary"] = []string{st.Think}
			f.completed(turn, it)
		case st.Cmd != "":
			f.command(turn, f.expand(st.Cmd))
		case st.Write != nil:
			f.write(turn, st.Write["path"], f.expand(st.Write["content"]))
		case st.MCP != "":
			f.callMCP(turn, st.MCP, f.expandMap(st.Args))
		case st.Todo != nil:
			plan := []any{}
			for _, t := range st.Todo {
				status := "pending"
				switch t["status"] {
				case "completed":
					status = "completed"
				case "in_progress":
					status = "inProgress"
				}
				plan = append(plan, map[string]any{"step": t["content"], "status": status})
			}
			f.note("turn/plan/updated", map[string]any{"threadId": f.thread, "turnId": turn, "explanation": nil, "plan": plan})
		case st.Usage > 0:
			f.rateLimits(st.Usage*100, false)
		case st.Limit:
			f.rateLimits(100, true)
			f.end(turn, "failed", map[string]any{"message": "You've hit your usage limit.", "codexErrorInfo": "usageLimitExceeded"})
			return
		case st.Fail != "":
			fmt.Fprintln(os.Stderr, st.Fail)
			os.Exit(1)
		case st.Exit:
			f.end(turn, "completed", nil)
			time.Sleep(300 * time.Millisecond)
			os.Exit(0)
		}
	}
	f.end(turn, "completed", nil)
}

func (f *fake) rateLimits(used float64, reached bool) {
	rl := map[string]any{"limitId": "codex", "primary": map[string]any{"usedPercent": used, "windowDurationMins": 300, "resetsAt": time.Now().Add(time.Hour).Unix()},
		"secondary": nil, "credits": nil, "planType": "plus", "rateLimitReachedType": nil}
	if reached {
		rl["rateLimitReachedType"] = "primary"
	}
	f.note("account/rateLimits/updated", map[string]any{"rateLimits": rl})
}

func (f *fake) end(turn, status string, err map[string]any) {
	f.note("thread/tokenUsage/updated", map[string]any{"threadId": f.thread, "turnId": turn, "tokenUsage": map[string]any{
		"last":  map[string]any{"totalTokens": 30, "inputTokens": 10, "cachedInputTokens": 0, "cacheWriteInputTokens": 0, "outputTokens": 20, "reasoningOutputTokens": 0},
		"total": map[string]any{"totalTokens": 30, "inputTokens": 10, "cachedInputTokens": 0, "cacheWriteInputTokens": 0, "outputTokens": 20, "reasoningOutputTokens": 0}}})
	f.mu.Lock()
	f.running = false
	f.mu.Unlock()
	t := map[string]any{"id": turn, "status": status, "items": []any{}, "error": nil}
	if err != nil {
		t["error"] = err
		f.note("error", map[string]any{"error": err, "willRetry": false, "threadId": f.thread, "turnId": turn})
	}
	f.note("turn/completed", map[string]any{"threadId": f.thread, "turn": t})
}

func (f *fake) text(turn, t string) {
	it := f.item("agentMessage", map[string]any{"text": ""})
	f.started(turn, it)
	words := strings.SplitAfter(t, " ")
	for i := 0; i < len(words); i += 3 {
		f.note("item/agentMessage/delta", map[string]any{"threadId": f.thread, "turnId": turn, "itemId": it["id"], "delta": strings.Join(words[i:min(i+3, len(words))], "")})
	}
	it["text"] = t
	f.completed(turn, it)
}

func decision(raw json.RawMessage) string {
	var r struct {
		Decision string `json:"decision"`
	}
	_ = json.Unmarshal(raw, &r)
	return r.Decision
}

func (f *fake) command(turn, command string) {
	it := f.item("commandExecution", map[string]any{"command": command, "cwd": f.cwd, "status": "inProgress", "commandActions": []any{},
		"aggregatedOutput": nil, "exitCode": nil, "source": "agent", "processId": nil, "durationMs": nil})
	f.started(turn, it)
	d := decision(f.ask("item/commandExecution/requestApproval", map[string]any{"threadId": f.thread, "turnId": turn, "itemId": it["id"],
		"startedAtMs": time.Now().UnixMilli(), "environmentId": nil, "command": command, "cwd": f.cwd, "reason": "run " + command}))
	f.record("cx_approval", map[string]any{"command": command, "decision": d})
	if d != "accept" && d != "acceptForSession" {
		it["status"] = "declined"
		f.completed(turn, it)
		return
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = f.cwd
	out, err := cmd.CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		code = 127
	}
	f.record("exec", map[string]any{"command": command, "ok": err == nil})
	it["aggregatedOutput"], it["exitCode"] = string(out), code
	it["status"] = "completed"
	if code != 0 {
		it["status"] = "failed"
	}
	f.completed(turn, it)
}

func (f *fake) write(turn, path, content string) {
	full := path
	if !filepath.IsAbs(full) {
		full = filepath.Join(f.cwd, path)
	}
	diff := ""
	for _, l := range strings.Split(strings.TrimSuffix(content, "\n"), "\n") {
		diff += "+" + l + "\n"
	}
	it := f.item("fileChange", map[string]any{"changes": []any{map[string]any{"path": full, "kind": map[string]any{"type": "add"}, "diff": diff}}, "status": "inProgress"})
	f.started(turn, it)
	d := decision(f.ask("item/fileChange/requestApproval", map[string]any{"threadId": f.thread, "turnId": turn, "itemId": it["id"], "startedAtMs": time.Now().UnixMilli(), "reason": nil}))
	f.record("cx_approval", map[string]any{"write": path, "decision": d})
	if d != "accept" && d != "acceptForSession" {
		it["status"] = "declined"
		f.completed(turn, it)
		return
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		it["status"] = "failed"
	} else {
		it["status"] = "completed"
	}
	f.completed(turn, it)
}

func (f *fake) callMCP(turn, tool string, args map[string]any) {
	it := f.item("mcpToolCall", map[string]any{"server": f.mcpName, "tool": tool, "status": "inProgress", "arguments": args, "result": nil, "error": nil})
	f.started(turn, it)
	if f.mcp == nil {
		it["status"], it["error"] = "failed", map[string]any{"message": "no MCP server"}
		f.completed(turn, it)
		return
	}
	res, err := f.mcp.CallTool(f.ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		f.record("mcp", map[string]any{"tool": tool, "error": err.Error()})
		it["status"], it["error"] = "failed", map[string]any{"message": err.Error()}
		f.completed(turn, it)
		return
	}
	var sb strings.Builder
	content := []any{}
	for _, c := range res.Content {
		if x, ok := c.(*mcp.TextContent); ok {
			sb.WriteString(x.Text)
			content = append(content, map[string]any{"type": "text", "text": x.Text})
		}
	}
	f.last = map[string]any{}
	_ = json.Unmarshal([]byte(sb.String()), &f.last)
	for k, v := range f.last {
		f.vars[k] = v
	}
	f.record("mcp", map[string]any{"tool": tool, "args": args, "result": sb.String(), "is_error": res.IsError})
	it["status"], it["result"] = "completed", map[string]any{"content": content, "structuredContent": nil}
	if res.IsError {
		it["status"] = "failed"
	}
	f.completed(turn, it)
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
		out[k] = f.expandAny(v)
	}
	return out
}

func (f *fake) expandAny(v any) any {
	switch x := v.(type) {
	case string:
		return f.expand(x)
	case map[string]any:
		return f.expandMap(x)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = f.expandAny(e)
		}
		return out
	}
	return v
}
