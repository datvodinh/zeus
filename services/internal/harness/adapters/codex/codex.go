package codex

import (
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

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/harness"
	"example.com/app/services/internal/harness/procgroup"
	"example.com/app/services/internal/harness/rpc"
)

func init() { harness.Register(Adapter{}) }

// ErrSignedOut: this computer's Codex has no ChatGPT sign-in and the run has no API key.
var ErrSignedOut = errors.New("codex is not signed in to ChatGPT on this computer")

// Adapter runs `codex app-server`, one process per session across turns.
type Adapter struct{}

// Name is the harness id.
func (Adapter) Name() string { return "codex" }

// Binary is the CLI name.
func (Adapter) Binary() string { return "codex" }

// KeyEnv carries a leased API key; the adapter signs in with it over the protocol and keeps it out of the process.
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

// launch starts the app-server with CODEX_HOME at home and finishes the initialize handshake.
func launch(ctx context.Context, bin, home string, sandbox []string, env map[string]string, onNote func(string, json.RawMessage),
	onReq func(json.RawMessage, string, json.RawMessage),
) (*server, error) {
	return launchWith(ctx, bin, home, sandbox, env, onNote, onReq, false)
}

// launchWith starts the app-server; tokens turns on the experimental API that chatgptAuthTokens needs and keeps the
// sign-in in memory (cli_auth_credentials_store = "ephemeral" in the home's config).
func launchWith(ctx context.Context, bin, home string, sandbox []string, env map[string]string, onNote func(string, json.RawMessage),
	onReq func(json.RawMessage, string, json.RawMessage), tokens bool,
) (*server, error) {
	if bin == "" {
		bin = "codex"
	}
	argv := append(append([]string{}, sandbox...), bin, "app-server")
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = os.Environ()
	if home != "" {
		if err := os.MkdirAll(home, 0o700); err != nil {
			return nil, err
		}
		if tokens {
			if err := os.WriteFile(filepath.Join(home, "config.toml"), []byte("cli_auth_credentials_store = \"ephemeral\"\n"), 0o600); err != nil {
				return nil, err
			}
		}
		cmd.Env = append(cmd.Env, "CODEX_HOME="+home)
	}
	for k, v := range env {
		if k != KeyEnv {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	procgroup.Own(cmd)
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
	if tokens {
		init["capabilities"] = map[string]any{"experimentalApi": true}
	}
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

// Start launches the session and sends the first prompt.
func (a Adapter) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	p := &proc{
		items: make(chan harness.Item, 256), done: make(chan struct{}), ask: s.Ask, model: s.Model,
		noTools: s.AllowedTools != nil && !hasBuiltin(s.AllowedTools),
	}
	p.m = newMapper(p.emit)
	p.refresh = s.RefreshChatGPT
	srv, err := launchWith(ctx, s.Binary, s.HomeDir, s.Sandbox, s.Env, p.note, p.request, s.ChatGPT != nil)
	if err != nil {
		return nil, err
	}
	p.srv = srv
	sctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if t := s.ChatGPT; t != nil {
		if err := srv.c.Call(sctx, "account/login/start", tokensLogin(t), nil); err != nil {
			srv.kill()
			return nil, srv.why(err)
		}
	} else if key := s.Env[KeyEnv]; key != "" {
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
	if err := p.Send(ctx, s.Prompt); err != nil {
		p.Kill()
		return nil, err
	}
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

// config gives the session only our MCP server, never the account's own, and no web search when tools are limited.
func config(s harness.Spec) map[string]any {
	servers := map[string]any{}
	switch {
	case s.MCP != nil && s.MCP.URL != "":
		srv := map[string]any{"url": s.MCP.URL}
		if len(s.MCP.Headers) > 0 {
			srv["http_headers"] = s.MCP.Headers
		}
		servers[s.MCP.Name] = srv
	case s.MCP != nil:
		// Config overrides become TOML, which has no null: empty fields are left out.
		srv := map[string]any{"command": s.MCP.Command, "args": append([]string{}, s.MCP.Args...)}
		if len(s.MCP.Env) > 0 {
			srv["env"] = s.MCP.Env
		}
		servers[s.MCP.Name] = srv
	}
	cfg := map[string]any{"mcp_servers": servers}
	if s.AllowedTools != nil && !hasBuiltin(s.AllowedTools) {
		cfg["tools"] = map[string]any{"web_search": false}
	}
	return cfg
}

type proc struct {
	srv     *server
	items   chan harness.Item
	m       *mapper
	done    chan struct{}
	err     error
	ask     func(ctx context.Context, a *pb.Approval) (bool, string)
	noTools bool
	keyAuth string
	thread  string
	refresh func(ctx context.Context) (*harness.ChatGPTTokens, error)

	mu     sync.Mutex
	model  string
	active bool
	turnID string
	queue  []string
}

func (p *proc) Items() <-chan harness.Item { return p.items }

func (p *proc) emit(it harness.Item) { p.items <- it }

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
	close(p.items)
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
		go func() {
			if err := p.start(context.Background(), next); err != nil {
				p.m.failed(err.Error())
			}
		}()
	}
}

// request answers the server's approval requests through the Inbox's rules; anything else is refused.
func tokensLogin(t *harness.ChatGPTTokens) map[string]any {
	plan := t.Plan
	if plan == "" {
		plan = "plus"
	}
	return map[string]any{"type": "chatgptAuthTokens", "accessToken": t.Access, "chatgptAccountId": t.Account, "chatgptPlanType": plan}
}

// refreshTokens answers Codex's account/chatgptAuthTokens/refresh with the shared sign-in's current token.
func (p *proc) refreshTokens(id json.RawMessage) {
	if p.refresh == nil {
		p.srv.c.Refuse(id, "this run has no shared sign-in")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	t, err := p.refresh(ctx)
	if err != nil || t == nil {
		p.srv.c.Refuse(id, "no current sign-in")
		return
	}
	r := tokensLogin(t)
	delete(r, "type")
	p.srv.c.Respond(id, r)
}

func (p *proc) request(id json.RawMessage, method string, params json.RawMessage) {
	var r struct {
		ItemID  string `json:"itemId"`
		Command string `json:"command"`
		Cwd     string `json:"cwd"`
		Reason  string `json:"reason"`
	}
	_ = json.Unmarshal(params, &r)
	if method == "account/chatgptAuthTokens/refresh" {
		p.refreshTokens(id)
		return
	}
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
