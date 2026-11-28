package daemon

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/capability"
	"example.com/app/services/internal/harness/procgroup"
)

// Command is one typed command a capability node answers, as its commands file declares it.
type Command struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Args        []Arg    `json:"args"`
	Returns     string   `json:"returns"`
	Write       bool     `json:"write"`
	Run         []string `json:"run"`
	Secrets     []string `json:"secrets"`
	TimeoutS    int      `json:"timeout_s"`
	MaxRows     int      `json:"max_rows"`
}

// Arg is one typed argument.
type Arg struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Min      int64    `json:"min"`
	Max      int64    `json:"max"`
	Enum     []string `json:"enum"`
	Pattern  string   `json:"pattern"`
	Optional bool     `json:"optional"`
}

func (c Command) spec() *pb.CapabilityCommand {
	out := &pb.CapabilityCommand{Name: c.Name, Description: c.Description, Returns: c.Returns, Write: c.Write, Argv: c.Run, Secrets: c.Secrets}
	for _, a := range c.Args {
		out.Args = append(out.Args, &pb.CapabilityArg{Name: a.Name, Type: a.Type, Min: a.Min, Max: a.Max, Enum: a.Enum, Pattern: a.Pattern, Optional: a.Optional})
	}
	if out.Returns == "" {
		out.Returns = fmt.Sprintf("rows, max %d", c.maxRows())
	}
	return out
}

func (c Command) maxRows() int {
	if c.MaxRows > 0 {
		return c.MaxRows
	}
	return 100
}

// LoadCommands reads a commands file: {"commands": [...]}.
func LoadCommands(path string) ([]Command, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Commands []Command `json:"commands"`
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, c := range f.Commands {
		if err := capability.Check(c.spec()); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if seen[c.Name] {
			return nil, fmt.Errorf("%s: %s is declared twice", path, c.Name)
		}
		seen[c.Name] = true
		for _, k := range c.Secrets {
			if _, ok := os.LookupEnv(k); !ok {
				return nil, fmt.Errorf("%s: %s needs %s, which is not set for the daemon", path, c.Name, k)
			}
		}
	}
	return f.Commands, nil
}

// capabilityRun answers one call: arguments checked again here, the program run with no shell, a small environment
// and the command's own secrets, its output capped and those secrets redacted.
func (d *Daemon) capabilityRun(ctx context.Context, cr *pb.CapabilityRun) {
	res := d.runCommand(ctx, cr)
	res.Call = cr.Call
	cctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if _, err := d.call(cctx, &pb.Request{Params: &pb.Request_CapabilityResult{CapabilityResult: res}}); err != nil {
		d.log.Warn("capability result", "call", cr.Call, "err", err)
	}
}

func (d *Daemon) runCommand(ctx context.Context, cr *pb.CapabilityRun) *pb.CapabilityResult {
	var cmd *Command
	for i := range d.cfg.Commands {
		if d.cfg.Commands[i].Name == cr.Command {
			cmd = &d.cfg.Commands[i]
		}
	}
	if cmd == nil {
		return &pb.CapabilityResult{Exit: -1, Error: "this node has no command " + cr.Command}
	}
	spec := cmd.spec()
	raw := map[string]any{}
	for k, v := range cr.Args {
		raw[k] = v
	}
	args, err := capability.Args(spec, raw)
	if err != nil {
		return &pb.CapabilityResult{Exit: -1, Error: err.Error()}
	}
	argv := capability.Argv(spec, args)
	timeout := time.Duration(cmd.TimeoutS) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	rctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	c := exec.Command(argv[0], argv[1:]...)
	c.Dir = os.TempDir()
	c.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "LANG=C.UTF-8", "TZ=UTC"}
	var secrets []string
	for _, k := range cmd.Secrets {
		v := os.Getenv(k)
		c.Env = append(c.Env, k+"="+v)
		if len(v) >= 4 {
			secrets = append(secrets, v)
		}
	}
	redact := func(s string) string {
		for _, v := range secrets {
			s = strings.ReplaceAll(s, v, "[redacted]")
		}
		return s
	}
	stdout, err := c.StdoutPipe()
	if err != nil {
		return &pb.CapabilityResult{Exit: -1, Error: err.Error()}
	}
	var stderr capped
	stderr.max = 8 << 10
	c.Stderr = &stderr
	procgroup.Own(c)
	if err := c.Start(); err != nil {
		return &pb.CapabilityResult{Exit: -1, Error: redact(err.Error())}
	}
	stop := context.AfterFunc(rctx, func() { _ = procgroup.Kill(c) })
	defer stop()
	res := &pb.CapabilityResult{}
	sc := bufio.NewScanner(io.LimitReader(stdout, capability.MaxOutput+1))
	sc.Buffer(make([]byte, 64<<10), capability.MaxOutput+1)
	size := 0
	for sc.Scan() {
		line := sc.Text()
		size += len(line) + 1
		if size > capability.MaxOutput || len(res.Rows) >= cmd.maxRows() {
			res.Truncated = true
			break
		}
		res.Rows = append(res.Rows, redact(line))
	}
	if sc.Err() != nil {
		res.Truncated = true
	}
	_, _ = io.Copy(io.Discard, stdout)
	werr := c.Wait()
	var ee *exec.ExitError
	switch {
	case rctx.Err() != nil && ctx.Err() == nil:
		res.Exit, res.Error = -1, fmt.Sprintf("%s took longer than %s and was stopped", cmd.Name, timeout)
	case errors.As(werr, &ee):
		res.Exit = int32(ee.ExitCode())
		res.Error = redact(strings.TrimSpace(lastLine(stderr.String())))
		if res.Error == "" {
			res.Error = fmt.Sprintf("%s ended with exit code %d", cmd.Name, res.Exit)
		}
	case werr != nil:
		res.Exit, res.Error = -1, redact(werr.Error())
	}
	return res
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "\n"); i >= 0 {
		return s[i+1:]
	}
	return s
}

type capped struct {
	bytes.Buffer
	max int
}

func (c *capped) Write(p []byte) (int, error) {
	if room := c.max - c.Len(); room > 0 {
		c.Buffer.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// agentTool sends one of the agent's own tool calls to the broker. The run's events ship in batches on their own
// loop, so the call first waits for the ones already spooled: what the tool posts (an output, a checklist) then
// lands after the steps that came before it, not in the middle of them.
func (r *run) agentTool(ctx context.Context, tool string, args []byte) (*pb.Response, error) {
	r.spool.Drain(2 * time.Second)
	return r.d.call(ctx, &pb.Request{Params: &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{Run: r.id, Tool: tool, ArgsJson: string(args)}}})
}
