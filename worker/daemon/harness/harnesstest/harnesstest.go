// Package harnesstest is a harness whose programs do what the texts they are sent say, for the tests of what starts and
// hears programs.
package harnesstest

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

	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/procgroup"
)

// Step is one thing that a program does. A text for it is a list of them.
type Step struct {
	Do   string          `json:"do"`
	Text string          `json:"text,omitempty"`
	Args json.RawMessage `json:"args,omitempty"`
	Ms   int             `json:"ms,omitempty"`
	// Once has the first program that comes to it do it, and none after it.
	Once string `json:"once,omitempty"`
}

// Script is a text with those steps.
func Script(steps ...Step) string {
	b, _ := json.Marshal(steps)
	return string(b)
}

// Say is a step with a word for whoever listens.
func Say(text string) Step { return Step{Do: "say", Text: text} }

// Wait is a step that is over once the test lets it go on, for programs that are goroutines.
func Wait(name string) Step { return Step{Do: "wait", Text: name} }

// Go lets every program go on that waits for that name, now or later.
func Go(name string) { close(gate(name)) }

var gates sync.Map

func gate(name string) chan struct{} {
	g, _ := gates.LoadOrStore(name, make(chan struct{}))
	return g.(chan struct{})
}

// toProgram is what a program reads, fromProgram what it writes.
type toProgram struct {
	ID        string `json:"id,omitempty"`
	Text      string `json:"text,omitempty"`
	Model     string `json:"model,omitempty"`
	Interrupt bool   `json:"interrupt,omitempty"`
}

type fromProgram struct {
	Event   json.RawMessage `json:"event,omitempty"`
	Usage   *pb.Usage       `json:"usage,omitempty"`
	Took    string          `json:"took,omitempty"`
	Session string          `json:"session,omitempty"`
}

// act is a program: a goroutine in most tests, and a process where that is what the test is about.
type act struct {
	in    chan toProgram
	out   *json.Encoder
	sock  string // of its tools
	cwd   string
	next  []toProgram
	model string
	cut   bool
	n     int
	// starts is for a program that is a process: it leaves a trace in a folder, or starts something that does.
	starts func(what, dir string) error
	// said is for one that is not: it hears each word.
	said func(word string)
}

func (a *act) say(id string, ev *pb.StreamEvent) {
	ev.Id = id
	b, _ := protojson.Marshal(ev)
	_ = a.out.Encode(fromProgram{Event: b})
}

func (a *act) state(s string) {
	a.say("state", &pb.StreamEvent{Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: s}}})
}

func (a *act) words(text string) {
	if a.said != nil {
		a.said(text)
	}
	a.n++
	a.say(fmt.Sprintf("m:%d", a.n), &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text}}})
}

// hears takes what has come, or waits so long for something. It is false when nothing comes any more.
func (a *act) hears(wait time.Duration) (ok bool) {
	for ok = true; ok; {
		select {
		case m, open := <-a.in:
			a.hear(m)
			ok, wait = open, 0
			continue
		default:
		}
		if wait == 0 {
			break
		}
		select {
		case m, open := <-a.in:
			a.hear(m)
			ok = open
		case <-time.After(wait):
		}
		wait = 0
	}
	return ok
}

func (a *act) hear(m toProgram) {
	switch {
	case m.Interrupt:
		a.cut = true
	case m.Model != "":
		a.model = m.Model
	case m.ID != "" || m.Text != "":
		a.next = append(a.next, m)
	}
}

func (a *act) run() error {
	for turn := 1; ; turn++ {
		for len(a.next) == 0 {
			a.cut = false
			if !a.hears(time.Hour) {
				return nil
			}
		}
		a.state("running")
		_ = a.out.Encode(fromProgram{Session: "s1"})
		reason := ""
		for len(a.next) > 0 && reason == "" && !a.cut {
			m := a.next[0]
			a.next = a.next[1:]
			_ = a.out.Encode(fromProgram{Took: m.ID})
			steps := read(m.Text)
			for k := 0; k < len(steps) && !a.cut && reason == ""; k++ {
				var err error
				if reason, err = a.do(&steps[k]); err != nil {
					return err
				}
				if !a.hears(0) {
					return nil
				}
			}
		}
		switch {
		case a.cut && reason == "":
			// As Claude Code calls it.
			reason = "error"
		case reason == "":
			reason = "completed"
		}
		a.cut = false
		a.say(fmt.Sprintf("turn:%d", turn), &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason, OutputTokens: 1}}})
		a.state("idle")
	}
}

// read is what a text wants done: every script in it that stands behind the app's own note.
func read(text string) (steps []Step) {
	scripts := 0
	for line := range strings.Lines(text[strings.LastIndex(text, "</app-note>")+1:]) {
		var some []Step
		if json.Unmarshal([]byte(line), &some) == nil {
			steps = append(steps, some...)
			scripts++
		}
	}
	if scripts == 0 {
		steps = []Step{Say(text)}
	}
	return steps
}

var once sync.Map

func (a *act) do(s *Step) (reason string, err error) {
	if _, did := once.LoadOrStore(s.Once, true); did && s.Once != "" {
		return "", nil
	}
	switch s.Do {
	case "say":
		a.words(s.Text)
	case "model":
		a.words("model " + a.model)
	case "usage":
		u := &pb.Usage{Window: s.Text}
		_ = json.Unmarshal(s.Args, &u.Status)
		_ = a.out.Encode(fromProgram{Usage: u})
	case "env":
		a.words(os.Getenv(s.Text))
	case "write":
		if err := a.write(s.Text); err != nil {
			return "", err
		}
		a.words("wrote " + s.Text)
	case "sleep":
		if s.Text != "" {
			a.words(s.Text)
		}
		for end := time.Now().Add(time.Duration(s.Ms) * time.Millisecond); time.Now().Before(end) && !a.cut; {
			if !a.hears(time.Until(end)) {
				return "", io.EOF
			}
		}
	case "wait":
		for open := gate(s.Text); open != nil && !a.cut; {
			select {
			case <-open:
				open = nil
			case <-time.After(time.Millisecond):
				if !a.hears(0) {
					return "", io.EOF
				}
			}
		}
	case "calling":
		a.n++
		a.say(fmt.Sprintf("t:%d", a.n), &pb.StreamEvent{Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: "in_progress", Tool: &pb.ToolInfo{Native: s.Text}}}})
	case "call":
		res := a.ask(toolsock.Request{Op: "tool", Tool: s.Text, Args: s.Args})
		a.words("call: " + res.Text + res.Error)
	case "step":
		hook, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": s.Text}})
		res := a.ask(toolsock.Request{Op: "hook", Hook: hook})
		var out struct {
			H struct {
				Decision string `json:"permissionDecision"`
				Reason   string `json:"permissionDecisionReason"`
			} `json:"hookSpecificOutput"`
		}
		_ = json.Unmarshal(res.Hook, &out)
		a.words("step: " + out.H.Decision + " " + out.H.Reason + res.Error)
	case "git":
		res := a.ask(toolsock.Request{Op: "git_credential", Args: s.Args})
		a.words(fmt.Sprintf("git: %d %s", len(res.Text), res.Error))
	case "here", "child", "session", "holds", "orders":
		return "", a.starts(s.Do, s.Text)
	case "end":
		return s.Text, nil
	case "die":
		return "", errors.New(s.Text)
	}
	return "", nil
}

// Work is the file in its folder that a program writes to, a line for each step that does.
const Work = "work.txt"

func (a *act) write(line string) error {
	f, err := os.OpenFile(filepath.Join(a.cwd, Work), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(line + "\n")
	return errors.Join(err, f.Close())
}

// ask waits for an answer, and gives up when its turn is interrupted.
func (a *act) ask(r toolsock.Request) toolsock.Response {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	got := make(chan toolsock.Response, 1)
	go func() {
		res, err := toolsock.Call(ctx, a.sock, r, time.Minute)
		if err != nil {
			res.Error = err.Error()
		}
		got <- res
	}()
	for {
		select {
		case res := <-got:
			return res
		case <-time.After(time.Millisecond):
			if a.hears(0); a.cut {
				return toolsock.Response{Error: "interrupted"}
			}
		}
	}
}

func newAct(in io.Reader, out io.Writer, sock string) *act {
	a := &act{in: make(chan toProgram), out: json.NewEncoder(out), sock: sock}
	go func() {
		defer close(a.in)
		sc := bufio.NewScanner(in)
		sc.Buffer(nil, 64<<20)
		for sc.Scan() {
			var m toProgram
			_ = json.Unmarshal(sc.Bytes(), &m)
			a.in <- m
		}
	}()
	return a
}

// Main is the life of a program that is a process, and Fake.Process has the test's binary call it. starts is what it
// does for a step that leaves a trace in a folder, or starts something that does.
func Main(starts func(what, dir string) error) error {
	a := newAct(os.Stdin, os.Stdout, os.Getenv("DAEMON_SOCK"))
	a.starts = starts
	return a.run()
}

// Fake is its adapter.
type Fake struct {
	// Process is the entry in its environment that makes the test's binary a program. Without one a program is a
	// goroutine.
	Process string
	// Said hears each word of such a goroutine.
	Said func(program, word string)
	// Ends is how long its end takes.
	Ends time.Duration
}

// Name is that of a harness that no one has.
func (Fake) Name() string { return "fake" }

// Binary is not there either.
func (Fake) Binary() string { return "fake" }

type proc struct {
	in    io.WriteCloser
	mu    sync.Mutex
	items chan harness.Item
	err   error
	kill  func()
	done  chan struct{}
}

// Start starts a program.
func (f Fake) Start(_ context.Context, s harness.Spec) (harness.Process, error) {
	p := &proc{items: make(chan harness.Item), done: make(chan struct{})}
	if f.Process != "" {
		err := p.process(&s, f.Process)
		return p, err
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	p.in, p.kill = inW, func() { _ = inR.CloseWithError(io.ErrClosedPipe); _ = outR.CloseWithError(io.ErrClosedPipe) }
	over := make(chan error, 1)
	sock := s.Env["DAEMON_SOCK"]
	if sock == "" && s.MCP != nil {
		sock = s.MCP.Args[len(s.MCP.Args)-1]
	}
	a := newAct(inR, outW, sock)
	a.cwd = s.Cwd
	if f.Said != nil {
		id := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(a.sock), "ad-"), ".sock")
		a.said = func(word string) { f.Said(id, word) }
	}
	go func() {
		err := a.run()
		_, _ = inR.CloseWithError(io.ErrClosedPipe), outW.Close()
		over <- err
	}()
	go p.read(outR, func() error { defer time.Sleep(f.Ends); return <-over })
	return p, nil
}

func (p *proc) process(s *harness.Spec, role string) error {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), role)
	for name, v := range s.Env {
		cmd.Env = append(cmd.Env, name+"="+v)
	}
	procgroup.OwnIn(cmd, s.Group)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	said := &strings.Builder{}
	cmd.Stderr = said
	if err := cmd.Start(); err != nil {
		return err
	}
	p.in, p.kill = in, func() { _ = procgroup.Kill(cmd) }
	go p.read(out, func() error {
		err := cmd.Wait()
		if err != nil && said.Len() > 0 {
			err = errors.New(strings.TrimSpace(said.String()))
		}
		return err
	})
	return nil
}

func (p *proc) read(out io.Reader, wait func() error) {
	sc := bufio.NewScanner(out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var m fromProgram
		_ = json.Unmarshal(sc.Bytes(), &m)
		it := harness.Item{Took: m.Took, Session: m.Session, Usage: m.Usage}
		if m.Event != nil {
			it.Event = &pb.StreamEvent{}
			_ = protojson.Unmarshal(m.Event, it.Event)
		}
		p.items <- it
	}
	p.err = wait()
	close(p.items)
	close(p.done)
}

func (p *proc) write(m toProgram) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return json.NewEncoder(p.in).Encode(m)
}

func (p *proc) Items() <-chan harness.Item { return p.items }
func (p *proc) Kill()                      { p.kill() }
func (p *proc) Wait() error                { <-p.done; return p.err }

func (p *proc) SendAs(_ context.Context, id, text string) error {
	return p.write(toProgram{ID: id, Text: text})
}
func (p *proc) Send(ctx context.Context, text string) error { return p.SendAs(ctx, "", text) }
func (p *proc) SetModel(_ context.Context, model string) error {
	return p.write(toProgram{Model: model})
}
func (p *proc) Interrupt(context.Context) error { return p.write(toProgram{Interrupt: true}) }

// Deaf is a harness that does not say when it has read something.
type Deaf struct{ Fake }

type deafProc struct{ p harness.Process }

// Start starts a program.
func (d Deaf) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	p, err := d.Fake.Start(ctx, s)
	if err != nil {
		return nil, err
	}
	return deafProc{p}, nil
}

func (d deafProc) Items() <-chan harness.Item                       { return d.p.Items() }
func (d deafProc) Send(ctx context.Context, text string) error      { return d.p.Send(ctx, text) }
func (d deafProc) SetModel(ctx context.Context, model string) error { return d.p.SetModel(ctx, model) }
func (d deafProc) Interrupt(ctx context.Context) error              { return d.p.Interrupt(ctx) }
func (d deafProc) Kill()                                            { d.p.Kill() }
func (d deafProc) Wait() error                                      { return d.p.Wait() }
