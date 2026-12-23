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
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/procgroup"
)

// Adapter runs `claude -p` in stream-json mode, one process per session across turns.
type Adapter struct{}

// Name is the harness id.
func (Adapter) Name() string { return "claude-code" }

// Binary is the CLI name.
func (Adapter) Binary() string { return "claude" }

// Start launches the session and sends the prompt, if there is one.
func (a Adapter) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	bin := s.Binary
	if bin == "" {
		bin = a.Binary()
	}
	dir, err := os.MkdirTemp("", "cc-")
	if err != nil {
		return nil, err
	}
	args := []string{
		"-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
		"--include-partial-messages", "--permission-mode", "bypassPermissions", "--setting-sources", "project,local",
	}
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
		args = append(args, "--disallowedTools", strings.Join(ownTools, ","))
	}
	if s.AllowedTools != nil {
		builtin, mcp := splitTools(s.AllowedTools)
		args = append(args, "--tools", strings.Join(builtin, ","))
		if len(mcp) > 0 {
			args = append(args, "--allowedTools", strings.Join(mcp, ","))
		}
	}
	mcpFile := filepath.Join(dir, "mcp.json")
	if err := writeJSON(mcpFile, mcpConfig(s)); err != nil {
		return nil, err
	}
	args = append(args, "--strict-mcp-config", "--mcp-config", mcpFile)
	settings := map[string]any{}
	if len(s.HookCommand) > 0 {
		settings["hooks"] = map[string]any{"PreToolUse": []any{map[string]any{
			"matcher": "*",
			"hooks":   []any{hookEntry(s.HookCommand, runtime.GOOS)},
		}}}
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
	procgroup.OwnIn(cmd, s.Group)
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
	if s.Prompt != "" {
		if err := p.Send(ctx, s.Prompt); err != nil {
			p.Kill()
			return nil, err
		}
	}
	return p, nil
}

// ownTools are Claude Code's own tools a run never has: it asks the person with ask_user, which reaches the chat and
// the Inbox, and publishes with artifact_publish, never to claude.ai on the account the computer signed in with.
var ownTools = []string{"AskUserQuestion", "Artifact", "ArtifactComments", "ArtifactData", "ArtifactCheck"}

func splitTools(ts []string) (builtin, mcp []string) {
	for _, t := range ts {
		switch {
		case strings.HasPrefix(t, "mcp__"):
			mcp = append(mcp, t)
		case t != "" && !slices.Contains(ownTools, t):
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
}

var _ harness.Reader = (*proc)(nil)

func (p *proc) Items() <-chan harness.Item { return p.items }

func (p *proc) emit(it harness.Item) { p.items <- it }

// Send writes one user message; while a turn runs, Claude Code reads it at the next step.
func (p *proc) Send(ctx context.Context, text string) error { return p.SendAs(ctx, "", text) }

// SendAs names the message, so that Claude Code says when it reads it (mapper) and reads one that comes twice once.
func (p *proc) SendAs(_ context.Context, id, text string) error {
	msg := map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": text}}}}
	if id != "" {
		msg["uuid"] = id
	}
	return p.write(msg)
}

// SetModel uses the stream-json control request; it applies from the next turn.
func (p *proc) SetModel(_ context.Context, model string) error {
	return p.control("m", map[string]any{"subtype": "set_model", "model": model})
}

func (p *proc) Interrupt(_ context.Context) error {
	return p.control("i", map[string]any{"subtype": "interrupt"})
}

func (p *proc) control(id string, req map[string]any) error {
	return p.write(map[string]any{"type": "control_request", "request_id": fmt.Sprintf("%s%d", id, time.Now().UnixNano()), "request": req})
}

func (p *proc) write(v any) error {
	b, _ := json.Marshal(v)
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
