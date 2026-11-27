package claudecode

import (
	"bufio"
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
)

func init() { harness.Register(Adapter{}) }

// Adapter runs `claude -p` in stream-json mode, one process per session across turns.
type Adapter struct{}

// Name is the harness id.
func (Adapter) Name() string { return "claude-code" }

// Binary is the CLI name.
func (Adapter) Binary() string { return "claude" }

// Start launches the session and sends the first prompt.
func (a Adapter) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	bin := s.Binary
	if bin == "" {
		bin = a.Binary()
	}
	dir, err := os.MkdirTemp("", "cc-")
	if err != nil {
		return nil, err
	}
	args := []string{"-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
		"--include-partial-messages", "--permission-mode", "bypassPermissions", "--setting-sources", "project,local"}
	if s.Model != "" {
		args = append(args, "--model", s.Model)
	}
	if s.Resume != "" {
		args = append(args, "--resume", s.Resume)
	}
	if s.SystemPrompt != "" {
		args = append(args, "--append-system-prompt", s.SystemPrompt)
	}
	if s.AllowedTools == nil {
		// Workers ask the person through the agent server's ask_user, which reaches the chat and the Inbox.
		args = append(args, "--disallowedTools", "AskUserQuestion")
	}
	if s.AllowedTools != nil {
		builtin, mcp := splitTools(s.AllowedTools)
		args = append(args, "--tools", strings.Join(builtin, ","))
		if len(mcp) > 0 {
			args = append(args, "--allowedTools", strings.Join(mcp, ","))
		}
	}
	// Only our MCP server: never the account's own connectors.
	mcp := map[string]any{"mcpServers": map[string]any{}}
	switch {
	case s.MCP != nil && s.MCP.URL != "":
		srv := map[string]any{"type": "http", "url": s.MCP.URL}
		if len(s.MCP.Headers) > 0 {
			srv["headers"] = s.MCP.Headers
		}
		mcp["mcpServers"] = map[string]any{s.MCP.Name: srv}
	case s.MCP != nil:
		// Claude Code drops a server whose config has a null field, so empty fields are left out.
		srv := map[string]any{"type": "stdio", "command": s.MCP.Command, "args": append([]string{}, s.MCP.Args...)}
		if len(s.MCP.Env) > 0 {
			srv["env"] = s.MCP.Env
		}
		mcp["mcpServers"] = map[string]any{s.MCP.Name: srv}
	}
	mcpFile := filepath.Join(dir, "mcp.json")
	if err := writeJSON(mcpFile, mcp); err != nil {
		return nil, err
	}
	args = append(args, "--strict-mcp-config", "--mcp-config", mcpFile)
	settings := map[string]any{}
	if len(s.HookCommand) > 0 {
		settings["hooks"] = map[string]any{"PreToolUse": []any{map[string]any{
			"matcher": "*",
			"hooks":   []any{map[string]any{"type": "command", "command": shellJoin(s.HookCommand), "timeout": 1800}},
		}}}
	}
	if len(s.APIKeyHelper) > 0 {
		settings["apiKeyHelper"] = shellJoin(s.APIKeyHelper)
	}
	if len(settings) > 0 {
		f := filepath.Join(dir, "settings.json")
		if err := writeJSON(f, settings); err != nil {
			return nil, err
		}
		args = append(args, "--settings", f)
	}
	argv := append(append([]string{}, s.Sandbox...), bin)
	cmd := exec.Command(argv[0], append(argv[1:], args...)...)
	cmd.Dir = s.Cwd
	cmd.Env = os.Environ()
	if s.HomeDir != "" {
		cmd.Env = append(cmd.Env, "CLAUDE_CONFIG_DIR="+s.HomeDir)
	}
	for k, v := range s.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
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
	p := &proc{cmd: cmd, stdin: stdin, items: make(chan harness.Item, 256), dir: dir, stderr: &stderr, done: make(chan struct{})}
	p.m = newMapper(p.emit)
	go p.read(stdout)
	if err := p.Send(ctx, s.Prompt); err != nil {
		p.Kill()
		return nil, err
	}
	return p, nil
}

func splitTools(ts []string) (builtin, mcp []string) {
	for _, t := range ts {
		if strings.HasPrefix(t, "mcp__") {
			mcp = append(mcp, t)
		} else if t != "" {
			builtin = append(builtin, t)
		}
	}
	return
}

type proc struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	wmu    sync.Mutex
	items  chan harness.Item
	m      *mapper
	dir    string
	stderr *strings.Builder
	done   chan struct{}
	err    error
	model  string
}

func (p *proc) Items() <-chan harness.Item { return p.items }

func (p *proc) emit(it harness.Item) { p.items <- it }

// Send writes one user message; Claude Code queues it as the next turn if one is running.
func (p *proc) Send(_ context.Context, text string) error {
	msg := map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": text}}}}
	b, _ := json.Marshal(msg)
	p.wmu.Lock()
	defer p.wmu.Unlock()
	_, err := p.stdin.Write(append(b, '\n'))
	return err
}

// SetModel uses the stream-json control request; it applies from the next turn.
func (p *proc) SetModel(_ context.Context, model string) error {
	req := map[string]any{"type": "control_request", "request_id": fmt.Sprintf("m%d", time.Now().UnixNano()), "request": map[string]any{"subtype": "set_model", "model": model}}
	b, _ := json.Marshal(req)
	p.wmu.Lock()
	defer p.wmu.Unlock()
	p.model = model
	_, err := p.stdin.Write(append(b, '\n'))
	return err
}

func (p *proc) Interrupt(_ context.Context) error {
	req := map[string]any{"type": "control_request", "request_id": fmt.Sprintf("i%d", time.Now().UnixNano()), "request": map[string]any{"subtype": "interrupt"}}
	b, _ := json.Marshal(req)
	p.wmu.Lock()
	defer p.wmu.Unlock()
	_, err := p.stdin.Write(append(b, '\n'))
	return err
}

func (p *proc) Kill() {
	_ = procgroup.Kill(p.cmd)
}

func (p *proc) Wait() error {
	<-p.done
	return p.err
}

func (p *proc) read(r io.Reader) {
	lines := make(chan []byte, 64)
	go func() {
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 1<<20), 64<<20)
		for sc.Scan() {
			lines <- append([]byte(nil), sc.Bytes()...)
		}
		close(lines)
	}()
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
loop:
	for {
		select {
		case l, ok := <-lines:
			if !ok {
				break loop
			}
			p.m.line(l)
		case <-t.C:
			p.m.flush()
		}
	}
	p.m.flush()
	_ = p.stdin.Close()
	err := p.cmd.Wait()
	if err != nil {
		msg := strings.TrimSpace(p.stderr.String())
		if msg != "" {
			err = errors.New(lastLines(msg, 5))
		}
	}
	p.err = err
	_ = os.RemoveAll(p.dir)
	close(p.items)
	close(p.done)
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

func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

func shellJoin(args []string) string {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(q, " ")
}

var _ = pb.StreamEvent{}
