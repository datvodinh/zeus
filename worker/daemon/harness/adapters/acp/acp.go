package acp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters/acp/quirks"
	"example.com/app/worker/daemon/harness/procgroup"
	"example.com/app/worker/daemon/harness/rpc"
)

// Adapter runs one ACP agent over stdio, one process per session across turns.
type Adapter struct{ a quirks.Agent }

// New is the adapter of one ACP agent.
func New(a quirks.Agent) Adapter { return Adapter{a: a} }

// Name is the harness id.
func (a Adapter) Name() string { return a.a.Name }

// Binary is the CLI name.
func (a Adapter) Binary() string { return a.a.Binary }

type agentInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type caps struct {
	LoadSession bool `json:"loadSession"`
	MCP         struct {
		HTTP bool `json:"http"`
	} `json:"mcpCapabilities"`
}

// Start launches the agent, opens or loads the session and sends the prompt, if there is one. ACP has no system
// prompt, so the instructions lead the first message of a new session.
func (a Adapter) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	p, fresh, err := a.open(ctx, s)
	if err != nil {
		return nil, err
	}
	if fresh && s.SystemPrompt != "" {
		p.lead = "Instructions for this session:\n" + s.SystemPrompt + "\n\n"
	}
	if s.Model != "" {
		sctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		err := p.SetModel(sctx, s.Model)
		cancel()
		if err != nil {
			p.Kill()
			return nil, err
		}
	}
	p.emit(harness.Item{Session: p.session})
	if s.Prompt != "" {
		p.send(s.Prompt)
	}
	return p, nil
}

// open launches the agent, signs it in and loads or opens the session; fresh says the session is new.
func (a Adapter) open(ctx context.Context, s harness.Spec) (*proc, bool, error) {
	bin := s.Binary
	if bin == "" {
		bin = a.a.Binary
	}
	noTools := s.AllowedTools != nil && !hasBuiltin(s.AllowedTools)
	argv := append(append(append([]string{}, s.Sandbox...), bin), a.a.Args...)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = s.Cwd
	if s.HomeDir != "" {
		if err := os.MkdirAll(s.HomeDir, 0o700); err != nil {
			return nil, false, err
		}
	}
	// Provider keys never reach the process environment, the person's own included.
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !quirks.IsKeyVar(k) {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	keys := map[string]string{}
	for k, v := range s.Env {
		if p, isKey := a.a.KeyVars[k]; isKey {
			keys[p] = v
			continue
		}
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	keyDir, err := os.MkdirTemp(s.HomeDir, "keys-")
	if err != nil {
		return nil, false, err
	}
	extra, err := a.a.Setup(s.HomeDir, keyDir, noTools, keys)
	if err != nil {
		_ = os.RemoveAll(keyDir)
		return nil, false, err
	}
	for k, v := range extra {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	procgroup.OwnIn(cmd, s.Group)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, false, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, false, err
	}
	var stderr strings.Builder
	cmd.Stderr = &limitWriter{w: &stderr, n: 16 << 10}
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(keyDir)
		return nil, false, fmt.Errorf("start %s: %w", bin, err)
	}
	p := &proc{
		cmd: cmd, c: rpc.New(stdin, true), items: make(chan harness.Item, 256), done: make(chan struct{}), ask: s.Ask,
		noTools: noTools, harness: a.a.Name, stderr: &stderr,
	}
	p.m = newMapper(p.emit, a.a.Name)
	p.c.OnNote, p.c.OnRequest = p.note, p.request
	go func() {
		p.c.Read(stdout)
		_ = stdin.Close()
		err := cmd.Wait()
		if err != nil {
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				err = errors.New(lastLines(msg, 5))
			}
		}
		p.m.end()
		_ = os.RemoveAll(keyDir)
		p.err = err
		p.closeItems()
		close(p.done)
	}()
	sctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var init struct {
		Caps caps      `json:"agentCapabilities"`
		Info agentInfo `json:"agentInfo"`
	}
	if err := p.c.Call(sctx, "initialize", map[string]any{
		"protocolVersion":    1,
		"clientCapabilities": map[string]any{"fs": map[string]any{"readTextFile": false, "writeTextFile": false}, "terminal": false},
	}, &init); err != nil {
		p.Kill()
		return nil, false, p.why(err)
	}
	if a.a.Auth != nil {
		if method := a.a.Auth(keys); method != "" {
			if err := p.c.Call(sctx, "authenticate", map[string]any{"methodId": method}, nil); err != nil {
				p.Kill()
				return nil, false, p.why(err)
			}
		}
	}
	p.agent = init.Info
	servers := mcpServers(s.MCP, init.Caps.MCP.HTTP)
	if s.Resume != "" && init.Caps.LoadSession {
		p.m.loading(true)
		err = p.c.Call(sctx, "session/load", map[string]any{"sessionId": s.Resume, "cwd": s.Cwd, "mcpServers": servers}, nil)
		p.m.loading(false)
		if err == nil {
			p.session = s.Resume
		}
	}
	if p.session == "" {
		var res struct {
			ID     string      `json:"sessionId"`
			Models *sessModels `json:"models"`
		}
		if err := p.c.Call(sctx, "session/new", map[string]any{"cwd": s.Cwd, "mcpServers": servers}, &res); err != nil {
			p.Kill()
			return nil, false, p.why(err)
		}
		p.session, p.listed = res.ID, res.Models
		return p, true, nil
	}
	return p, false, nil
}

var providers = map[string]string{"gemini-cli": "google", "grok-build": "xai"}

func hasBuiltin(ts []string) bool {
	for _, t := range ts {
		if t != "" && !strings.HasPrefix(t, "mcp__") {
			return true
		}
	}
	return false
}

// mcpServers is our server only, over HTTP when the agent takes it.
func mcpServers(m *harness.MCPServer, http bool) []any {
	if m == nil {
		return []any{}
	}
	pairs := func(kv map[string]string) []any {
		keys := make([]string, 0, len(kv))
		for k := range kv {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := []any{}
		for _, k := range keys {
			out = append(out, map[string]string{"name": k, "value": kv[k]})
		}
		return out
	}
	if m.URL != "" && (http || m.Command == "") {
		return []any{map[string]any{"type": "http", "name": m.Name, "url": m.URL, "headers": pairs(m.Headers)}}
	}
	args := m.Args
	if args == nil {
		args = []string{}
	}
	return []any{map[string]any{"name": m.Name, "command": m.Command, "args": args, "env": pairs(m.Env)}}
}

type proc struct {
	cmd     *exec.Cmd
	c       *rpc.Conn
	items   chan harness.Item
	m       *mapper
	done    chan struct{}
	err     error
	ask     func(ctx context.Context, a *pb.Approval) (bool, string)
	noTools bool
	harness string
	stderr  *strings.Builder
	session string
	// agent and listed are what initialize and session/new reported: the CLI's name and version, its models.
	agent  agentInfo
	listed *sessModels

	mu     sync.Mutex
	active bool
	queue  []string
	// lead goes in front of the next message.
	lead string

	// emu orders every send on items before its close: a turn can still be ending when the agent exits.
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

func (p *proc) why(err error) error {
	if errors.Is(err, rpc.ErrClosed) {
		select {
		case <-p.done:
		case <-time.After(2 * time.Second):
		}
		if p.err != nil {
			return p.err
		}
	}
	return err
}

// Send starts a prompt turn, or queues the message as the next turn while one runs.
func (p *proc) Send(_ context.Context, text string) error {
	p.send(text)
	return nil
}

func (p *proc) send(text string) {
	p.mu.Lock()
	text, p.lead = p.lead+text, ""
	if p.active {
		p.queue = append(p.queue, text)
		p.mu.Unlock()
		return
	}
	p.active = true
	p.mu.Unlock()
	go p.turns(p.prompt(text))
}

// prompt begins a turn. The agent drops a cancel that comes before the prompt, so that is written when this returns.
func (p *proc) prompt(text string) (end func(ctx context.Context, out any) error) {
	p.m.begin()
	return p.c.Ask("session/prompt", map[string]any{
		"sessionId": p.session,
		"prompt":    []any{map[string]any{"type": "text", "text": text}},
	})
}

// turns waits for a turn to end, and goes on with the messages that came meanwhile.
func (p *proc) turns(end func(ctx context.Context, out any) error) {
	for more := true; more; {
		var res struct {
			Stop string `json:"stopReason"`
		}
		err := end(context.Background(), &res)
		reason := "completed"
		switch {
		case errors.Is(err, rpc.ErrClosed):
			return
		case err != nil:
			reason = "error"
			if strings.Contains(strings.ToLower(err.Error()), "limit") {
				reason = "limited"
			}
		case res.Stop == "cancelled":
			reason = "interrupted"
		case res.Stop == "refusal":
			reason = "error"
		}
		if reason == "limited" {
			p.emit(harness.Item{Usage: &pb.Usage{Provider: providers[p.harness], Window: "plan", Status: "limited", ResetsMs: resetOf(err.Error(), time.Now()).UnixMilli()}})
		}
		p.m.finish(reason)
		var next string
		p.mu.Lock()
		if more = len(p.queue) > 0; more {
			next, p.queue = p.queue[0], p.queue[1:]
		}
		p.active = more
		p.mu.Unlock()
		if more {
			end = p.prompt(next)
		}
	}
}

// SetModel picks the session's model: the config option where the agent has one, else the older set_model.
func (p *proc) SetModel(ctx context.Context, model string) error {
	err := p.c.Call(ctx, "session/set_config_option", map[string]any{"sessionId": p.session, "configId": "model", "value": model}, nil)
	if err == nil {
		return nil
	}
	if err2 := p.c.Call(ctx, "session/set_model", map[string]any{"sessionId": p.session, "modelId": model}, nil); err2 != nil {
		return fmt.Errorf("set model %s: %w", model, err)
	}
	return nil
}

// Interrupt cancels the running prompt; it then ends with stopReason cancelled.
func (p *proc) Interrupt(_ context.Context) error {
	p.mu.Lock()
	active := p.active
	p.mu.Unlock()
	if !active {
		return nil
	}
	return p.c.Notify("session/cancel", map[string]any{"sessionId": p.session})
}

func (p *proc) Kill() { _ = procgroup.Kill(p.cmd) }

func (p *proc) Wait() error {
	<-p.done
	return p.err
}

func (p *proc) note(method string, params json.RawMessage) {
	if method != "session/update" {
		return
	}
	var n struct {
		Update json.RawMessage `json:"update"`
	}
	if json.Unmarshal(params, &n) == nil {
		p.m.update(n.Update)
	}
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
