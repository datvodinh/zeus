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

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/modelkeys"
	"example.com/app/services/internal/harness"
	"example.com/app/services/internal/harness/procgroup"
)

func init() { harness.Register(adapter{}) }

type adapter struct{}

func (adapter) Name() string   { return "script" }
func (adapter) Binary() string { return "sh" }

// maxOutput keeps the log readable; the tail is what matters on failure.
const maxOutput = 64 << 10

func (adapter) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	bin := s.Binary
	if bin == "" {
		bin = "sh"
	}
	timeout := s.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	argv := append(append([]string{}, s.Sandbox...), bin, "-c", s.Prompt)
	cmd := exec.CommandContext(cctx, argv[0], argv[1:]...)
	cmd.Dir = s.Cwd
	// A script has no agent: the model keys in the daemon's own environment are not its to read. One its schedule
	// named as a secret comes in s.Env.
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !modelkeys.Is(k) {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	for k, v := range s.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	procgroup.Own(cmd)
	cmd.Cancel = func() error { return procgroup.Kill(cmd) }
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, err
	}
	p := &proc{items: make(chan harness.Item, 64), cancel: cancel, done: make(chan struct{})}
	go p.run(cctx, cmd, pr, pw, s.Prompt)
	return p, nil
}

type proc struct {
	items  chan harness.Item
	cancel context.CancelFunc
	done   chan struct{}
	once   sync.Once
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
func (p *proc) Send(context.Context, string) error     { return errors.New("a script takes no messages") }
func (p *proc) SetModel(context.Context, string) error { return nil }
func (p *proc) Interrupt(context.Context) error        { p.Kill(); return nil }
func (p *proc) Kill()                                  { p.once.Do(p.cancel) }
func (p *proc) Wait() error                            { <-p.done; return nil }
