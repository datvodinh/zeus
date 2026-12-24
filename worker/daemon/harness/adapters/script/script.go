// Package script runs a scheduled script as a session: one shell command, its output streamed as one terminal
// tool call, then a turn end. The exit code decides completed or error.
package script

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/common/modelkeys"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/procgroup"
)

// Adapter is this harness's adapter.
type Adapter struct{}

func (Adapter) Name() string   { return "script" }
func (Adapter) Binary() string { return "sh" }

// maxOutput keeps the log readable; the tail is what matters on failure.
const maxOutput = 64 << 10

// Start runs the command that is its prompt. Without one the first text that it is sent is the command.
func (Adapter) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	p := &proc{spec: s, items: make(chan harness.Item, 64), done: make(chan struct{})}
	p.ctx, p.cancel = context.WithCancel(ctx)
	if s.Prompt != "" {
		if err := p.begin(s.Prompt); err != nil {
			p.cancel()
			return nil, err
		}
	}
	context.AfterFunc(p.ctx, p.unused)
	return p, nil
}

type proc struct {
	spec   harness.Spec
	ctx    context.Context
	cancel context.CancelFunc
	items  chan harness.Item
	done   chan struct{}

	mu    sync.Mutex
	begun bool
}

// begin starts the command. There is one in its life.
func (p *proc) begin(command string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch {
	case p.begun:
		return errors.New("a script takes no messages")
	case command == "":
		return errors.New("a script needs a command")
	}
	bin, timeout := p.spec.Binary, p.spec.Timeout
	if bin == "" {
		bin = "sh"
	}
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(p.ctx, timeout)
	argv := append(append([]string{}, p.spec.Sandbox...), bin, "-c", command)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = p.spec.Cwd
	// A script has no agent: the model keys in the daemon's own environment are not its to read. One its schedule
	// named as a secret comes in the Spec's Env.
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !modelkeys.Is(k) {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	for k, v := range p.spec.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	procgroup.OwnIn(cmd, p.spec.Group)
	cmd.Cancel = func() error { return procgroup.Kill(cmd) }
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}
	p.begun = true
	go func() {
		defer cancel()
		p.run(ctx, cmd, pr, pw, command)
	}()
	return nil
}

// unused ends one that had to end before it had a command.
func (p *proc) unused() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.begun {
		p.begun = true
		close(p.items)
		close(p.done)
	}
}

func (p *proc) run(ctx context.Context, cmd *exec.Cmd, pr *io.PipeReader, pw *io.PipeWriter, command string) {
	defer close(p.done)
	defer close(p.items)
	p.items <- harness.Item{Session: fmt.Sprintf("script-%d", cmd.Process.Pid)}
	tool := func(status, out string, exit int32) *pb.StreamEvent {
		return &pb.StreamEvent{Id: "t:script", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{
			Status: status, Tool: &pb.ToolInfo{Category: "execute", Title: command, Native: "script"}, Output: out, ExitCode: exit,
			Content: []*pb.Content{{Type: "terminal", Text: out}},
		}}}
	}
	p.items <- harness.Item{Event: tool("in_progress", "", 0)}
	var mu sync.Mutex
	var out strings.Builder
	readDone := make(chan struct{})
	go func() {
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			mu.Lock()
			out.WriteString(sc.Text())
			out.WriteByte('\n')
			if out.Len() > maxOutput {
				s := out.String()
				out.Reset()
				out.WriteString(s[len(s)-maxOutput/2:])
			}
			mu.Unlock()
		}
		close(readDone)
	}()
	tick := time.NewTicker(500 * time.Millisecond)
	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait(); _ = pw.Close() }()
	last := ""
	var err error
loop:
	for {
		select {
		case err = <-waitErr:
			break loop
		case <-tick.C:
			mu.Lock()
			cur := out.String()
			mu.Unlock()
			if cur != last {
				last = cur
				p.items <- harness.Item{Event: tool("in_progress", cur, 0)}
			}
		}
	}
	tick.Stop()
	<-readDone
	mu.Lock()
	final := out.String()
	mu.Unlock()
	exit := int32(0)
	var ee *exec.ExitError
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		exit = 124
		final += "timed out\n"
	case errors.As(err, &ee):
		exit = int32(ee.ExitCode())
	case err != nil:
		exit = 127
		final += err.Error() + "\n"
	}
	status, reason := "completed", "completed"
	if exit != 0 {
		status, reason = "failed", "error"
	}
	p.items <- harness.Item{Event: tool(status, final, exit)}
	p.items <- harness.Item{Event: &pb.StreamEvent{Id: "m:summary", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: summary(exit, final)}}}}
	p.items <- harness.Item{Event: &pb.StreamEvent{Id: "turn:1", Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason}}}}
}

func summary(exit int32, out string) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	tail := lines[len(lines)-1]
	if exit == 0 {
		return "Succeeded"
	}
	return fmt.Sprintf("Failed · exit %d · %s", exit, tail)
}

func (p *proc) Items() <-chan harness.Item             { return p.items }
func (p *proc) Send(_ context.Context, s string) error { return p.begin(s) }
func (p *proc) SetModel(context.Context, string) error { return nil }
func (p *proc) Interrupt(context.Context) error        { p.Kill(); return nil }
func (p *proc) Kill()                                  { p.cancel() }
func (p *proc) Wait() error                            { <-p.done; return nil }
