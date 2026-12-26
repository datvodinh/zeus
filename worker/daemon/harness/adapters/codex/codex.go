package codex

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/procgroup"
	"example.com/app/worker/daemon/harness/rpc"
)

// ErrSignedOut: this computer's Codex has no ChatGPT sign-in and the run has no API key.
var ErrSignedOut = errors.New("codex is not signed in to ChatGPT on this machine")

// Adapter runs `codex app-server`, one process per session across turns.
type Adapter struct{}

// Name is the harness id.
func (Adapter) Name() string { return "codex" }

// Binary is the CLI name.
func (Adapter) Binary() string { return "codex" }

// KeyEnv carries an API key from the daemon's environment; the adapter signs in with it over the protocol and keeps
// it out of the process.
const KeyEnv = "OPENAI_API_KEY"

type server struct {
	cmd    *exec.Cmd
	c      *rpc.Conn
	stdin  io.WriteCloser
	stderr *strings.Builder
	done   chan struct{}
	err    error
	// userAgent is what initialize answered; it names the CLI version.
	userAgent string
}

// launch starts the app-server for a spec. A key in its Env (KeyEnv) is never in the process's environment, the
// daemon's own included: the adapter signs in with it over the protocol.
func launch(ctx context.Context, spec *harness.Spec, onNote func(string, json.RawMessage), onReq func(json.RawMessage, string, json.RawMessage)) (*server, error) {
	bin := cmp.Or(spec.Binary, "codex")
	argv := append(append([]string{}, spec.Sandbox...), bin, "app-server")
	cmd := exec.Command(argv[0], argv[1:]...)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, KeyEnv+"=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	if spec.HomeDir != "" {
		if err := os.MkdirAll(spec.HomeDir, 0o700); err != nil {
			return nil, err
		}
		cmd.Env = append(cmd.Env, "CODEX_HOME="+spec.HomeDir)
	}
	for k, v := range spec.Env {
		if k != KeyEnv {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	procgroup.OwnIn(cmd, spec.Group)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr strings.Builder
	cmd.Stderr = &limitWriter{w: &stderr, n: 16 << 10}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", bin, err)
	}
	s := &server{cmd: cmd, c: rpc.New(stdin, false), stdin: stdin, stderr: &stderr, done: make(chan struct{})}
	s.c.OnNote, s.c.OnRequest = onNote, onReq
	go func() {
		s.c.Read(stdout)
		_ = stdin.Close()
		err := cmd.Wait()
		if err != nil {
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				err = errors.New(lastLines(msg, 5))
			}
		}
		s.err = err
		close(s.done)
	}()
	ictx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	init := map[string]any{"clientInfo": map[string]any{"name": "daemon", "version": "1"}, "capabilities": nil}
	var res struct {
		UserAgent string `json:"userAgent"`
	}
	if err := s.c.Call(ictx, "initialize", init, &res); err != nil {
		s.kill()
		return nil, s.why(err)
	}
	s.userAgent = res.UserAgent
	_ = s.c.Notify("initialized", nil)
	return s, nil
}

func (s *server) kill() { _ = procgroup.Kill(s.cmd) }

// why prefers what the server printed when a call failed because it exited.
func (s *server) why(err error) error {
	if errors.Is(err, rpc.ErrClosed) {
		select {
		case <-s.done:
		case <-time.After(2 * time.Second):
		}
		if s.err != nil {
			return s.err
		}
	}
	return err
}

type account struct {
	Account *struct {
		Type string `json:"type"`
	} `json:"account"`
	RequiresAuth bool `json:"requiresOpenaiAuth"`
}

func (a account) signedIn() bool { return a.Account != nil || !a.RequiresAuth }

// Start launches the session and sends the prompt, if there is one.
func (a Adapter) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	p := &proc{
		items: make(chan harness.Item, 256), done: make(chan struct{}), ask: s.Ask, model: s.Model,
		noTools: s.AllowedTools != nil && !hasBuiltin(s.AllowedTools),
	}
	if s.MCP != nil {
		p.mcp = s.MCP.Name
	}
	p.m = newMapper(p.emit)
	srv, err := launch(ctx, &s, p.note, p.request)
	if err != nil {
		return nil, err
	}
	p.srv = srv
	sctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if key := s.Env[KeyEnv]; key != "" {
		if err := srv.c.Call(sctx, "account/login/start", map[string]any{"type": "apiKey", "apiKey": key}, nil); err != nil {
			srv.kill()
			return nil, srv.why(err)
		}
		p.keyAuth = filepath.Join(s.HomeDir, "auth.json")
	} else {
		var acc account
		if err := srv.c.Call(sctx, "account/read", map[string]any{"refreshToken": false}, &acc); err != nil {
			srv.kill()
			return nil, srv.why(err)
		}
		if !acc.signedIn() {
			srv.kill()
			return nil, ErrSignedOut
		}
	}
	params := map[string]any{
		"cwd": s.Cwd, "approvalPolicy": "untrusted", "sandbox": "danger-full-access",
		"developerInstructions": s.SystemPrompt, "config": config(s),
	}
	if s.Model != "" {
		params["model"] = s.Model
	}
	var res struct {
		Thread struct {
			ID string `json:"id"`
		} `json:"thread"`
	}
	err = errors.New("no session")
	if s.Resume != "" {
		params["threadId"] = s.Resume
		err = srv.c.Call(sctx, "thread/resume", params, &res)
		delete(params, "threadId")
	}
	if err != nil {
		if err = srv.c.Call(sctx, "thread/start", params, &res); err != nil {
			srv.kill()
			return nil, srv.why(err)
		}
	}
	p.thread = res.Thread.ID
	p.emit(harness.Item{Session: p.thread})
	go p.wait()
	return p, nil
}

func hasBuiltin(ts []string) bool {
	for _, t := range ts {
		if t != "" && !strings.HasPrefix(t, "mcp__") {
			return true
		}
	}
	return false
}

// config gives the session only our MCP server, never the account's own, and no web search when tools are limited. Two of
// Codex's own tools it never has: one sleeps for up to 12 hours, in a turn that no message reaches, and one asks the
// person past ask_user, which reaches the chat and the Inbox.
func config(s harness.Spec) map[string]any {
	servers := map[string]any{}
	if s.MCP != nil {
		srv := map[string]any{"tool_timeout_sec": harness.ToolWait.Seconds()}
		// Config overrides become TOML, which has no null: empty fields are left out.
		if s.MCP.URL != "" {
			srv["url"] = s.MCP.URL
			if len(s.MCP.Headers) > 0 {
				srv["http_headers"] = s.MCP.Headers
			}
		} else {
			srv["command"], srv["args"] = s.MCP.Command, append([]string{}, s.MCP.Args...)
			if len(s.MCP.Env) > 0 {
				srv["env"] = s.MCP.Env
			}
		}
		servers[s.MCP.Name] = srv
	}
	tools := map[string]any{"experimental_request_user_input": map[string]any{"enabled": false}}
	if s.AllowedTools != nil && !hasBuiltin(s.AllowedTools) {
		tools["web_search"] = false
	}
	return map[string]any{"mcp_servers": servers, "features": map[string]any{"sleep_tool": false}, "tools": tools}
}

type proc struct {
	srv     *server
	items   chan harness.Item
	m       *mapper
	done    chan struct{}
	err     error
	ask     func(ctx context.Context, a *pb.Approval) (bool, string)
	noTools bool
	mcp     string
	keyAuth string
	thread  string

	mu     sync.Mutex
	model  string
	active bool
	turnID string
	queue  []string

	// emu orders every send on items before its close: a turn can still be starting when the server exits.
	emu    sync.Mutex
	closed bool
}

func (p *proc) Items() <-chan harness.Item { return p.items }

func (p *proc) emit(it harness.Item) {
	p.emu.Lock()
	defer p.emu.Unlock()
	if !p.closed {
		p.items <- it
	}
}

func (p *proc) closeItems() {
	p.emu.Lock()
	defer p.emu.Unlock()
	p.closed = true
	close(p.items)
}

// Send starts a turn, or queues the message as the next turn while one runs.
func (p *proc) Send(ctx context.Context, text string) error {
	p.mu.Lock()
	if p.active {
		p.queue = append(p.queue, text)
		p.mu.Unlock()
		return nil
	}
	p.active = true
	p.mu.Unlock()
	return p.start(ctx, text)
}

func (p *proc) start(ctx context.Context, text string) error {
	p.mu.Lock()
	model := p.model
	p.mu.Unlock()
	params := map[string]any{"threadId": p.thread, "input": []any{map[string]any{"type": "text", "text": text, "text_elements": []any{}}}}
	if model != "" {
		params["model"] = model
	}
	var res struct {
		Turn struct {
			ID string `json:"id"`
		} `json:"turn"`
	}
	if err := p.srv.c.Call(ctx, "turn/start", params, &res); err != nil {
		p.mu.Lock()
		p.active = false
		p.mu.Unlock()
		return err
	}
	p.mu.Lock()
	if p.turnID == "" {
		p.turnID = res.Turn.ID
	}
	p.mu.Unlock()
	return nil
}

// SetModel applies from the next turn.
func (p *proc) SetModel(_ context.Context, model string) error {
	p.mu.Lock()
	p.model = model
	p.mu.Unlock()
	return nil
}

// Interrupt stops the running turn; a message queued meanwhile starts the next one.
func (p *proc) Interrupt(ctx context.Context) error {
	p.mu.Lock()
	id, active := p.turnID, p.active
	p.mu.Unlock()
	if !active || id == "" {
		return nil
	}
	return p.srv.c.Call(ctx, "turn/interrupt", map[string]any{"threadId": p.thread, "turnId": id}, nil)
}

func (p *proc) Kill() { p.srv.kill() }

func (p *proc) Wait() error {
	<-p.done
	return p.err
}

func (p *proc) wait() {
	<-p.srv.done
	p.m.end()
	if p.keyAuth != "" {
		_ = os.Remove(p.keyAuth)
	}
	p.err = p.srv.err
	p.closeItems()
	close(p.done)
}

// note handles one notification in order.
func (p *proc) note(method string, params json.RawMessage) {
	if method == "turn/started" {
		var n struct {
			Turn struct {
				ID string `json:"id"`
			} `json:"turn"`
		}
		_ = json.Unmarshal(params, &n)
		p.mu.Lock()
		p.turnID = n.Turn.ID
		p.mu.Unlock()
	}
	p.m.note(method, params)
	if method != "turn/completed" {
		return
	}
	p.mu.Lock()
	p.turnID = ""
	var next string
	if len(p.queue) > 0 {
		next, p.queue = p.queue[0], p.queue[1:]
	} else {
		p.active = false
	}
	p.mu.Unlock()
	if next != "" {
		go p.next(next)
	}
}

// next starts the turn of a message that waited.
func (p *proc) next(text string) {
	if err := p.start(context.Background(), text); err != nil && !errors.Is(err, rpc.ErrClosed) {
		p.m.failed(err.Error())
	}
}

// request answers the server's approval requests through the Inbox's rules and lets the session's own MCP server
// run its tools; anything else is refused.
func (p *proc) request(id json.RawMessage, method string, params json.RawMessage) {
	var r struct {
		ItemID  string `json:"itemId"`
		Command string `json:"command"`
		Cwd     string `json:"cwd"`
		Reason  string `json:"reason"`
	}
	_ = json.Unmarshal(params, &r)
	var ap *pb.Approval
	switch method {
	case "item/commandExecution/requestApproval":
		cmd := r.Command
		if cmd == "" {
			cmd = p.m.command(r.ItemID)
		}
		ap = &pb.Approval{Action: "shell", Detail: cmd, Cwd: r.Cwd, Why: r.Reason}
	case "item/fileChange/requestApproval":
		ap = &pb.Approval{Action: "file_write", Detail: strings.Join(p.m.paths(r.ItemID), ", "), Why: r.Reason}
	case "mcpServer/elicitation/request":
		p.srv.c.Respond(id, elicited(p.mcp, params))
		return
	default:
		p.srv.c.Refuse(id, method+" is not supported here")
		return
	}
	if p.noTools {
		p.srv.c.Respond(id, map[string]any{"decision": "decline"})
		return
	}
	allow := true
	if p.ask != nil {
		allow, _ = p.ask(context.Background(), ap)
	}
	d := "decline"
	if allow {
		d = "accept"
	}
	p.srv.c.Respond(id, map[string]any{"decision": d})
}

func lastLines(s string, n int) string {
	ls := strings.Split(s, "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}

type limitWriter struct {
	w io.Writer
	n int
}

func (l *limitWriter) Write(b []byte) (int, error) {
	if l.n <= 0 {
		return len(b), nil
	}
	k := min(len(b), l.n)
	l.n -= k
	_, _ = l.w.Write(b[:k])
	return len(b), nil
}
