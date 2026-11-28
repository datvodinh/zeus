// Command claude is a stand-in for the Claude Code CLI in end-to-end tests. It speaks the same stream-json protocol,
// runs the PreToolUse hook from --settings and calls the MCP server from --mcp-config, following a scenario file
// (FAKE_SCENARIO) instead of a model. Shapes match the recordings in proto/testdata/claudecode.
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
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

// Scenario is a list of rules; the first rule whose match strings all occur in the turn's prompt runs.
type Scenario struct {
	Rules []Rule `json:"rules"`
}

// Rule is one scripted turn.
type Rule struct {
	Match []string `json:"match"`
	// Once rules run at most once per session.
	Once bool `json:"once"`
	// Model, when set, must equal the session's current model.
	Model string `json:"model"`
	Steps []Step `json:"steps"`
}

// Step is one model action.
type Step struct {
	Text    string              `json:"text,omitempty"`
	Think   string              `json:"think,omitempty"`
	Tool    string              `json:"tool,omitempty"`
	Input   map[string]any      `json:"input,omitempty"`
	MCP     string              `json:"mcp,omitempty"`
	Args    map[string]any      `json:"args,omitempty"`
	Todo    []map[string]string `json:"todo,omitempty"`
	SleepMs int                 `json:"sleep_ms,omitempty"`
	// ChunkMs paces a text or think step: a pause after every three words, as a model streams.
	ChunkMs int    `json:"chunk_ms,omitempty"`
	Limit   bool   `json:"limit,omitempty"`
	Fail    string `json:"fail,omitempty"`
	// Usage sends a rate_limit_event with this utilization.
	Usage float64 `json:"usage,omitempty"`
	// Exit ends the turn and then the process (a crash or timeout between turns).
	Exit bool `json:"exit,omitempty"`
}

type fake struct {
	out     *bufio.Writer
	session string
	model   string
	cwd     string
	hook    string
	mcpName string
	mcp     *mcp.ClientSession
	scen    Scenario
	used    map[int]bool
	outMu   sync.Mutex
	recMu   sync.Mutex
	// interrupt is signalled by a control_request interrupt from stdin.
	interrupt chan struct{}
	turn      int
	env       map[string]any
	last      map[string]any
	// vars holds every MCP result's fields; start_thread also keeps each new thread as thread1, thread2, ...
	vars     map[string]any
	starts   int
	msgN     int
	toolN    int
	ctx      context.Context
	stateDir string
}

// setupToken acts like `claude setup-token` in a terminal when FAKE_SETUP_TOKEN is set: a sign-in link, then the
// pasted code; GOOD-CODE prints a long-lived token, anything else fails. Each start gets a fresh link.
func setupToken() {
	if os.Getenv("FAKE_SETUP_TOKEN") == "" {
		fmt.Println("setup-token is not available here")
		os.Exit(1)
	}
	state := os.Getenv("FAKE_STATE")
	n := 1
	if b, err := os.ReadFile(filepath.Join(state, "setup-starts")); err == nil {
		_, _ = fmt.Sscan(string(b), &n)
		n++
	}
	_ = os.WriteFile(filepath.Join(state, "setup-starts"), []byte(fmt.Sprint(n)), 0o600)
	url := fmt.Sprintf("https://claude.com/cai/oauth/authorize?code=true&client_id=fake&state=s%d", n)
	fmt.Print("Welcome to Claude Code\r\n\x1b[2mOpening browser to sign in\x1b[0m\r\n")
	fmt.Printf("Browser didn't open? Use the URL below to sign in\r\n\x1b]8;id=1;%s\x07%s\x1b]8;;\x07\r\nPaste code here if prompted > ", url, url[:60])
	var line []byte
	in := bufio.NewReader(os.Stdin)
	for {
		c, err := in.ReadByte()
		if err != nil || c == '\r' || c == '\n' {
			break
		}
		line = append(line, c)
	}
	code := strings.TrimSpace(string(line))
	if code != "GOOD-CODE" {
		fmt.Print("\r\nOAuth error: Invalid code\r\n")
		os.Exit(1)
	}
	fmt.Print("\r\n\x1b[32m✓ Long-lived authentication token created successfully!\x1b[0m\r\n\r\nYour OAuth token (valid for 1 year):\r\n\r\n\x1b[1msk-ant-oat01-fake-setup-token-0123456789abcdefghij\x1b[0m\r\n\r\nStore this token securely.\r\n")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "setup-token" {
		setupToken()
		return
	}
	fs := flag.NewFlagSet("claude", flag.ContinueOnError)
	var mcpConfig, settings, resume, model, appendSys, tools, allowed, disallowed, inFmt, outFmt, perm, sources string
	var verbose, partial, strict, print bool
	fs.BoolVar(&print, "p", false, "")
	fs.StringVar(&inFmt, "input-format", "", "")
	fs.StringVar(&outFmt, "output-format", "", "")
	fs.BoolVar(&verbose, "verbose", false, "")
	fs.BoolVar(&partial, "include-partial-messages", false, "")
	fs.StringVar(&perm, "permission-mode", "", "")
	fs.StringVar(&sources, "setting-sources", "", "")
	fs.StringVar(&model, "model", "claude-sonnet-5-5", "")
	fs.StringVar(&resume, "resume", "", "")
	fs.StringVar(&appendSys, "append-system-prompt", "", "")
	fs.StringVar(&tools, "tools", "", "")
	fs.StringVar(&allowed, "allowedTools", "", "")
	fs.StringVar(&disallowed, "disallowedTools", "", "")
	fs.BoolVar(&strict, "strict-mcp-config", false, "")
	fs.StringVar(&mcpConfig, "mcp-config", "", "")
	fs.StringVar(&settings, "settings", "", "")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if os.Getenv("FAKE_REQUIRE_TOKEN") != "" && os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") == "" && os.Getenv("ANTHROPIC_API_KEY") == "" {
		fmt.Fprintln(os.Stderr, "Not logged in")
		os.Exit(1)
	}
	f := &fake{out: bufio.NewWriter(os.Stdout), model: model, used: map[int]bool{}, interrupt: make(chan struct{}, 1), last: map[string]any{}, ctx: context.Background()}
	f.cwd, _ = os.Getwd()
	f.stateDir = os.Getenv("FAKE_STATE")
	f.session = resume
	if f.session == "" {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		f.session = hex.EncodeToString(b)
	}
	b, err := os.ReadFile(os.Getenv("FAKE_SCENARIO"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "no scenario:", err)
		os.Exit(1)
	}
	if err := json.Unmarshal(b, &f.scen); err != nil {
		fmt.Fprintln(os.Stderr, "bad scenario:", err)
		os.Exit(1)
	}
	helperKey := ""
	if settings != "" {
		var s struct {
			APIKeyHelper string `json:"apiKeyHelper"`
			Hooks        struct {
				PreToolUse []struct {
					Hooks []struct {
						Command string `json:"command"`
					} `json:"hooks"`
				} `json:"PreToolUse"`
			} `json:"hooks"`
		}
		if b, err := os.ReadFile(settings); err == nil && json.Unmarshal(b, &s) == nil && len(s.Hooks.PreToolUse) > 0 && len(s.Hooks.PreToolUse[0].Hooks) > 0 {
			f.hook = s.Hooks.PreToolUse[0].Hooks[0].Command
		}
		if s.APIKeyHelper != "" {
			// Like Claude Code: the key comes from the helper's stdout.
			out, err := exec.Command("sh", "-c", s.APIKeyHelper).Output()
			if err != nil {
				helperKey = "error"
			} else {
				helperKey = strings.TrimSpace(string(out))
			}
		}
	}
	// FAKE_OWN_SIGN_IN names the folder holding the machine's own sign-in. Like the real one, any other config folder
	// with no token, key or helper is not logged in, and sessions live in the config folder: a resume finds only the
	// sessions there.
	if own := os.Getenv("FAKE_OWN_SIGN_IN"); own != "" {
		dir := os.Getenv("CLAUDE_CONFIG_DIR")
		if dir != own && os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") == "" && os.Getenv("ANTHROPIC_API_KEY") == "" && helperKey == "" {
			fmt.Println(`{"type":"result","subtype":"success","is_error":true,"result":"Not logged in · Please run /login"}`)
			os.Exit(1)
		}
		file := filepath.Join(dir, "projects", regexp.MustCompile(`[^a-zA-Z0-9]`).ReplaceAllString(f.cwd, "-"), f.session+".jsonl")
		if _, err := os.Stat(file); resume != "" && err != nil {
			fmt.Fprintln(os.Stderr, "No conversation found with session ID: "+resume)
			os.Exit(1)
		}
		_ = os.MkdirAll(filepath.Dir(file), 0o700)
		_ = os.WriteFile(file, []byte("{}\n"), 0o600)
	}
	if mcpConfig != "" {
		f.connectMCP(mcpConfig)
	}
	// Which logins reached the process (never their values).
	f.record("start", map[string]any{"args": os.Args[1:], "resume": resume, "system": appendSys, "tools": tools, "allowed": allowed, "disallowed": disallowed, "model": model,
		"has_oauth": os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "", "has_api_key": os.Getenv("ANTHROPIC_API_KEY") != "", "isolated": os.Getenv("CLAUDE_CONFIG_DIR") != "", "config_dir": os.Getenv("CLAUDE_CONFIG_DIR"),
		"oauth_hash": hashOf(os.Getenv("CLAUDE_CODE_OAUTH_TOKEN")), "api_key_hash": hashOf(os.Getenv("ANTHROPIC_API_KEY")),
		"key_helper": helperKey != "", "helper_key_hash": hashOf(helperKey), "auto_memory_off": os.Getenv("CLAUDE_CODE_DISABLE_AUTO_MEMORY") == "1"})
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 16<<20)
	// stdin is read alongside the turn, so an interrupt lands while a step is still sleeping.
	lines := make(chan []byte, 64)
	go func() {
		for in.Scan() {
			b := append([]byte(nil), in.Bytes()...)
			var l struct {
				Type    string `json:"type"`
				Request struct {
					Subtype string `json:"subtype"`
				} `json:"request"`
				RequestID string `json:"request_id"`
			}
			if json.Unmarshal(b, &l) == nil && l.Type == "control_request" && l.Request.Subtype == "interrupt" {
				f.record("interrupt", map[string]any{})
				f.emit(map[string]any{"type": "control_response", "response": map[string]any{"subtype": "success", "request_id": l.RequestID}})
				select {
				case f.interrupt <- struct{}{}:
				default:
				}
				continue
			}
			lines <- b
		}
		close(lines)
	}()
	for b := range lines {
		var l struct {
			Type    string `json:"type"`
			Request struct {
				Subtype string `json:"subtype"`
				Model   string `json:"model"`
			} `json:"request"`
			RequestID string `json:"request_id"`
			Message   struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(b, &l) != nil {
			continue
		}
		switch l.Type {
		case "control_request":
			if l.Request.Subtype == "initialize" {
				f.record("models_probe", map[string]any{"has_oauth": os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "", "config_dir": os.Getenv("CLAUDE_CONFIG_DIR")})
				f.emit(map[string]any{"type": "control_response", "response": map[string]any{"subtype": "success", "request_id": l.RequestID,
					"response": map[string]any{"models": f.models(), "claude_code_version": "0.0.0-fake"}}})
				continue
			}
			if l.Request.Subtype == "set_model" {
				f.model = l.Request.Model
				f.record("set_model", map[string]any{"model": f.model})
			}
			f.emit(map[string]any{"type": "control_response", "response": map[string]any{"subtype": "success", "request_id": l.RequestID}})
		case "user":
			var sb strings.Builder
			for _, c := range l.Message.Content {
				sb.WriteString(c.Text)
			}
			f.runTurn(sb.String())
		}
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

// models is what initialize lists: $FAKE_STATE/models-claude-code.json when a test wrote one (the CLI's list
// changing between probes), else a small list of its own.
func (f *fake) models() any {
	if b, err := os.ReadFile(filepath.Join(f.stateDir, "models-claude-code.json")); err == nil {
		var v any
		if json.Unmarshal(b, &v) == nil {
			return v
		}
	}
	efforts := []string{"low", "medium", "high"}
	return []map[string]any{
		{"value": "default", "displayName": "Default (recommended)", "description": "The fake's default", "supportsEffort": true, "supportedEffortLevels": efforts},
		{"value": "opus", "displayName": "Opus", "description": "Fake large model", "supportsEffort": true, "supportedEffortLevels": efforts},
		{"value": "sonnet", "displayName": "Sonnet", "description": "Fake middle model", "supportsEffort": true, "supportedEffortLevels": efforts},
		{"value": "haiku", "displayName": "Haiku", "description": "Fake small model"},
	}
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

func (f *fake) connectMCP(path string) {
	var cfg struct {
		Servers map[string]struct {
			Type    string            `json:"type"`
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
			Command string            `json:"command"`
			Args    []string          `json:"args"`
			Env     map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &cfg) != nil {
		return
	}
	// Like Claude Code: a server whose config has a null field is dropped without a word.
	var raw struct {
		Servers map[string]map[string]json.RawMessage `json:"mcpServers"`
	}
	_ = json.Unmarshal(b, &raw)
	for name, fields := range raw.Servers {
		for _, v := range fields {
			if string(v) == "null" {
				delete(cfg.Servers, name)
				f.record("mcp_dropped", map[string]any{"name": name})
			}
		}
	}
	for name, s := range cfg.Servers {
		c := mcp.NewClient(&mcp.Implementation{Name: "fake-claude", Version: "0"}, nil)
		var tr mcp.Transport
		if s.Type == "http" {
			// Record what a caller without the token gets, so tests can check the server refuses it.
			if r, err := http.Post(s.URL, "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)); err == nil {
				f.record("mcp_probe", map[string]any{"status": r.StatusCode, "local": strings.HasPrefix(s.URL, "http://127.0.0.1:")})
				_ = r.Body.Close()
			}
			tr = &mcp.StreamableClientTransport{Endpoint: s.URL, HTTPClient: &http.Client{Transport: headerRT{s.Headers}}}
		} else {
			cmd := exec.Command(s.Command, s.Args...)
			cmd.Env = os.Environ()
			for k, v := range s.Env {
				cmd.Env = append(cmd.Env, k+"="+v)
			}
			cmd.Stderr = os.Stderr
			tr = &mcp.CommandTransport{Command: cmd}
		}
		sess, err := c.Connect(f.ctx, tr, nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, "mcp connect:", err)
			f.record("mcp_connect", map[string]any{"type": s.Type, "error": err.Error()})
			continue
		}
		f.record("mcp_connect", map[string]any{"type": s.Type, "name": name})
		f.mcp, f.mcpName = sess, name
		return
	}
}

// headerRT adds the MCP server's headers (the bearer token) to every request.
type headerRT struct{ h map[string]string }

func (t headerRT) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	for k, v := range t.h {
		r.Header.Set(k, v)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func (f *fake) emit(v any) {
	f.outMu.Lock()
	defer f.outMu.Unlock()
	b, _ := json.Marshal(v)
	_, _ = f.out.Write(append(b, '\n'))
	_ = f.out.Flush()
}

func (f *fake) runTurn(prompt string) {
	select {
	case <-f.interrupt:
	default:
	}
	f.turn++
	f.record("turn", map[string]any{"prompt": prompt, "model": f.model})
	f.env = map[string]any{}
	lines := strings.Split(prompt, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); strings.HasPrefix(l, "{") && json.Unmarshal([]byte(l), &f.env) == nil {
			break
		}
	}
	f.emit(map[string]any{"type": "system", "subtype": "init", "cwd": f.cwd, "session_id": f.session, "model": f.model, "tools": []string{"Bash", "Read", "Write", "Edit"}, "permissionMode": "bypassPermissions"})
	var rule *Rule
	for i := range f.scen.Rules {
		r := &f.scen.Rules[i]
		if (r.Once && f.used[i]) || (r.Model != "" && r.Model != f.model) {
			continue
		}
		ok := true
		for _, m := range r.Match {
			if !strings.Contains(prompt, m) {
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
	start := time.Now()
	if rule == nil {
		f.text("I have nothing scripted for this.")
		f.result(start, false, "")
		return
	}
	for _, s := range rule.Steps {
		switch {
		case s.SleepMs > 0:
			select {
			case <-time.After(time.Duration(s.SleepMs) * time.Millisecond):
			case <-f.interrupt:
				f.record("interrupted", map[string]any{})
				f.result(start, false, "")
				return
			}
		case s.Text != "":
			f.stream("text", f.expand(s.Text), s.ChunkMs)
		case s.Think != "":
			f.stream("thinking", s.Think, s.ChunkMs)
		case s.Tool != "":
			f.tool(s.Tool, f.expandMap(s.Input))
		case s.MCP != "":
			f.callMCP(s.MCP, f.expandMap(s.Args))
		case s.Todo != nil:
			todos := []any{}
			for _, t := range s.Todo {
				todos = append(todos, map[string]any{"content": t["content"], "status": t["status"], "activeForm": t["content"]})
			}
			id := f.toolUse("TodoWrite", map[string]any{"todos": todos})
			f.toolResult(id, "Todos have been modified successfully.", false)
		case s.Usage > 0:
			f.rateLimit("allowed", s.Usage)
		case s.Limit:
			f.rateLimit("rejected", 1)
			f.result(start, true, "Claude usage limit reached. Your limit will reset at 5pm.")
			return
		case s.Fail != "":
			fmt.Fprintln(os.Stderr, s.Fail)
			_ = f.out.Flush()
			os.Exit(1)
		case s.Exit:
			f.result(start, false, "")
			_ = f.out.Flush()
			time.Sleep(300 * time.Millisecond)
			os.Exit(0)
		}
	}
	f.result(start, false, "")
}

func (f *fake) rateLimit(status string, util float64) {
	reset := time.Now().Add(time.Hour).Unix()
	f.emit(map[string]any{"type": "rate_limit_event", "rate_limit_info": map[string]any{"status": status, "resetsAt": reset, "rateLimitType": "five_hour",
		"unifiedWindows": map[string]any{"five_hour": map[string]any{"utilization": util, "resetsAt": reset, "status": status}}}, "session_id": f.session})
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

func (f *fake) msgID() string {
	f.msgN++
	return fmt.Sprintf("msg_%s_%d", f.session[:8], f.msgN)
}

func (f *fake) stream(kind string, text string, chunkMs int) {
	id := f.msgID()
	f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "message_start", "message": map[string]any{"id": id}}})
	f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": kind}}})
	words := strings.SplitAfter(text, " ")
	for i := 0; i < len(words); i += 3 {
		chunk := strings.Join(words[i:min(i+3, len(words))], "")
		delta := map[string]any{"type": "text_delta", "text": chunk}
		if kind == "thinking" {
			delta = map[string]any{"type": "thinking_delta", "thinking": chunk}
		}
		f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "content_block_delta", "index": 0, "delta": delta}})
		if chunkMs > 0 {
			time.Sleep(time.Duration(chunkMs) * time.Millisecond)
		}
	}
	block := map[string]any{"type": kind, "text": text}
	if kind == "thinking" {
		block = map[string]any{"type": kind, "thinking": text}
	}
	f.emit(map[string]any{"type": "assistant", "message": map[string]any{"id": id, "content": []any{block}}, "session_id": f.session})
	f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "content_block_stop", "index": 0}})
	f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "message_stop"}})
}

func (f *fake) text(t string) { f.stream("text", t, 0) }

func (f *fake) toolUse(name string, input map[string]any) string {
	f.toolN++
	id := fmt.Sprintf("toolu_%s_%d", f.session[:8], f.toolN)
	f.emit(map[string]any{"type": "assistant", "message": map[string]any{"id": f.msgID(), "content": []any{map[string]any{"type": "tool_use", "id": id, "name": name, "input": input}}}, "session_id": f.session})
	return id
}

func (f *fake) toolResult(id, content string, isErr bool) {
	f.emit(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": []any{map[string]any{"type": "tool_result", "tool_use_id": id, "content": content, "is_error": isErr}}}, "session_id": f.session})
}

// allowed runs the PreToolUse hook like Claude Code does.
func (f *fake) allowed(name string, input map[string]any, id string) (bool, string) {
	if f.hook == "" {
		return true, ""
	}
	in, _ := json.Marshal(map[string]any{"session_id": f.session, "cwd": f.cwd, "hook_event_name": "PreToolUse", "tool_name": name, "tool_input": input, "tool_use_id": id, "permission_mode": "bypassPermissions"})
	cmd := exec.Command("sh", "-c", f.hook)
	cmd.Stdin = strings.NewReader(string(in))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return false, "hook failed: " + err.Error()
	}
	var res struct {
		H struct {
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	_ = json.Unmarshal(out, &res)
	f.record("hook", map[string]any{"tool": name, "decision": res.H.Decision, "reason": res.H.Reason})
	return res.H.Decision == "allow", res.H.Reason
}

func (f *fake) tool(name string, input map[string]any) {
	id := f.toolUse(name, input)
	if ok, reason := f.allowed(name, input, id); !ok {
		f.toolResult(id, fmt.Sprintf("PreToolUse:%s hook error: %s", name, reason), true)
		return
	}
	s := func(k string) string { v, _ := input[k].(string); return v }
	switch name {
	case "Bash":
		cmd := exec.Command("sh", "-c", s("command"))
		cmd.Dir = f.cwd
		out, err := cmd.CombinedOutput()
		f.record("exec", map[string]any{"command": s("command"), "ok": err == nil})
		f.toolResult(id, string(out), err != nil)
	case "Write":
		p := s("file_path")
		if !filepath.IsAbs(p) {
			p = filepath.Join(f.cwd, p)
		}
		err := os.WriteFile(p, []byte(s("content")), 0o644)
		if err != nil {
			f.toolResult(id, err.Error(), true)
			return
		}
		f.toolResult(id, "File created successfully at: "+p, false)
	case "Read":
		p := s("file_path")
		if !filepath.IsAbs(p) {
			p = filepath.Join(f.cwd, p)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			f.toolResult(id, err.Error(), true)
			return
		}
		f.toolResult(id, string(b), false)
	default:
		f.toolResult(id, "ok", false)
	}
}

func (f *fake) callMCP(tool string, args map[string]any) {
	name := "mcp__" + f.mcpName + "__" + tool
	id := f.toolUse(name, args)
	if ok, reason := f.allowed(name, args, id); !ok {
		f.toolResult(id, fmt.Sprintf("PreToolUse:%s hook error: %s", name, reason), true)
		return
	}
	if f.mcp == nil {
		f.toolResult(id, "no MCP server", true)
		return
	}
	res, err := f.mcp.CallTool(f.ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		f.record("mcp", map[string]any{"tool": tool, "error": err.Error()})
		f.toolResult(id, err.Error(), true)
		return
	}
	var sb strings.Builder
	images := 0
	for _, c := range res.Content {
		switch x := c.(type) {
		case *mcp.TextContent:
			sb.WriteString(x.Text)
		case *mcp.ImageContent:
			images++
		}
	}
	f.last = map[string]any{}
	_ = json.Unmarshal([]byte(sb.String()), &f.last)
	if f.vars == nil {
		f.vars = map[string]any{}
	}
	for k, v := range f.last {
		f.vars[k] = v
	}
	if id, ok := f.last["thread"]; ok && tool == "start_thread" {
		f.starts++
		f.vars[fmt.Sprintf("thread%d", f.starts)] = id
	}
	f.record("mcp", map[string]any{"tool": tool, "args": args, "result": sb.String(), "is_error": res.IsError, "images": images})
	f.toolResult(id, sb.String(), res.IsError)
}

func (f *fake) result(start time.Time, isErr bool, msg string) {
	r := map[string]any{"type": "result", "subtype": "success", "is_error": isErr, "duration_ms": time.Since(start).Milliseconds(), "total_cost_usd": 0.01,
		"session_id": f.session, "terminal_reason": "completed", "result": msg, "usage": map[string]any{"input_tokens": 10, "output_tokens": 20}}
	if isErr {
		r["subtype"] = "error_during_execution"
	}
	f.emit(r)
}
