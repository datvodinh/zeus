// Package computeruse is the daemon's own computer-use agent: a Messages API loop with the computer toolset, for
// computer threads on machines without Claude Code, on an Anthropic API key. Screens and input go through the same
// daemon calls Claude Code's computer tools use, so approvals, the live screen and taking over the real screen work the same way.
package computeruse

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	paramopt "github.com/anthropics/anthropic-sdk-go/v2/packages/param"

	"example.com/app/shared/common/ids"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// Adapter is this harness's adapter.
type Adapter struct{}

func (Adapter) Name() string { return "computer-use" }

// Binary is empty: the loop is built into the daemon.
func (Adapter) Binary() string { return "" }

const (
	defaultModel = "claude-opus-5-5"
	maxSteps     = 200
)

// enabled are the members this daemon can carry out on its screens; the rest are withheld from the model.
var enabled = map[string]bool{
	"screenshot": true, "left_click": true, "right_click": true, "double_click": true,
	"type": true, "key": true, "scroll": true, "wait": true,
}

func toolset() anthropic.BetaToolUnionParam {
	off := param(false)
	return anthropic.BetaToolUnionParam{OfComputerToolset20260801: &anthropic.BetaComputerToolset20260801Param{
		Configs: anthropic.BetaComputerToolsetConfigsParam{
			Zoom:           anthropic.BetaComputerZoomConfigParam{Enabled: off},
			MiddleClick:    anthropic.BetaComputerMiddleClickConfigParam{Enabled: off},
			TripleClick:    anthropic.BetaComputerTripleClickConfigParam{Enabled: off},
			LeftClickDrag:  anthropic.BetaComputerLeftClickDragConfigParam{Enabled: off},
			MouseMove:      anthropic.BetaComputerMouseMoveConfigParam{Enabled: off},
			LeftMouseDown:  anthropic.BetaComputerLeftMouseDownConfigParam{Enabled: off},
			LeftMouseUp:    anthropic.BetaComputerLeftMouseUpConfigParam{Enabled: off},
			CursorPosition: anthropic.BetaComputerCursorPositionConfigParam{Enabled: off},
			HoldKey:        anthropic.BetaComputerHoldKeyConfigParam{Enabled: off},
		},
	}}
}

func param(b bool) paramopt.Opt[bool] { return anthropic.Bool(b) }

func (Adapter) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	key := s.Env["ANTHROPIC_API_KEY"]
	if key == "" {
		return nil, errors.New("the computer-use agent needs an Anthropic API key")
	}
	if s.Call == nil {
		return nil, errors.New("no computer to drive")
	}
	opts := []option.RequestOption{option.WithAPIKey(key)}
	if u := s.Env["ANTHROPIC_BASE_URL"]; u != "" {
		opts = append(opts, option.WithBaseURL(u))
	}
	model := s.Model
	if model == "" || !strings.HasPrefix(model, "claude-") {
		model = defaultModel
	}
	dir := s.HomeDir
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "computer-use")
	}
	_ = os.MkdirAll(filepath.Join(dir, "sessions"), 0o700)
	p := &proc{
		client: anthropic.NewClient(opts...), spec: s, model: model, dir: dir,
		items: make(chan harness.Item, 256), inbox: make(chan string, 16), done: make(chan struct{}),
	}
	p.session = s.Resume
	if p.session == "" || !p.load() {
		if s.Resume != "" && s.Prompt == "" {
			// Whoever starts it like this tells a new session more than a message.
			return nil, fmt.Errorf("there is no session %s on this computer", s.Resume)
		}
		p.session = ids.New("cus")
	}
	p.ctx, p.cancel = context.WithCancel(context.WithoutCancel(ctx)) //nolint:gosec // G118: Close calls p.cancel
	for _, t := range s.Tools {
		p.tools = append(p.tools, anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{
			Name: t.Name, Description: anthropic.String(t.Description),
			InputSchema: anthropic.BetaToolInputSchemaParam{Properties: t.Schema["properties"], Required: required(t.Schema)},
		}})
	}
	p.tools = append(p.tools, toolset())
	if s.Prompt != "" {
		p.inbox <- s.Prompt
	}
	go p.run()
	return p, nil
}

func required(schema map[string]any) []string {
	var out []string
	if r, ok := schema["required"].([]string); ok {
		return r
	}
	if r, ok := schema["required"].([]any); ok {
		for _, x := range r {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

type proc struct {
	client  anthropic.Client
	spec    harness.Spec
	dir     string
	session string
	tools   []anthropic.BetaToolUnionParam

	mu       sync.Mutex
	model    string
	msgs     []anthropic.BetaMessageParam
	turn     int
	turnStop context.CancelFunc
	w, h     int

	ctx    context.Context
	cancel context.CancelFunc
	items  chan harness.Item
	inbox  chan string
	done   chan struct{}
	once   sync.Once
}

func (p *proc) file() string { return filepath.Join(p.dir, "sessions", p.session+".json") }

// load resumes a session this machine ran before.
func (p *proc) load() bool {
	b, err := os.ReadFile(p.file())
	if err != nil {
		return false
	}
	return json.Unmarshal(b, &p.msgs) == nil
}

func (p *proc) save() {
	p.mu.Lock()
	b, err := json.Marshal(p.msgs)
	p.mu.Unlock()
	if err == nil {
		_ = os.WriteFile(p.file(), b, 0o600)
	}
}

func (p *proc) emit(id string, ev *pb.StreamEvent) {
	ev.Id, ev.TsMs, ev.Turn = id, time.Now().UnixMilli(), strconv.Itoa(p.turn)
	select {
	case p.items <- harness.Item{Event: ev}:
	case <-p.ctx.Done():
	}
}

func (p *proc) run() {
	defer close(p.done)
	defer close(p.items)
	p.items <- harness.Item{Session: p.session}
	for {
		select {
		case <-p.ctx.Done():
			return
		case text := <-p.inbox:
			p.mu.Lock()
			p.turn++
			p.msgs = append(p.msgs, anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(text)))
			tctx, stop := context.WithCancel(p.ctx)
			p.turnStop = stop
			p.mu.Unlock()
			reason, cost := p.loop(tctx)
			stop()
			p.save()
			p.emit(fmt.Sprintf("turn:%d", p.turn), &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason, CostUsd: cost}}})
		}
	}
}

// loop runs one turn: ask the model, carry out its tool calls, repeat until it answers without a tool.
func (p *proc) loop(ctx context.Context) (reason string, cost float64) {
	for step := range maxSteps {
		p.mu.Lock()
		params := anthropic.BetaMessageNewParams{
			Model: p.model, MaxTokens: 16000, Messages: p.msgs, Tools: p.tools,
			System: []anthropic.BetaTextBlockParam{{Text: p.spec.SystemPrompt}},
			Betas:  []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
			// A safety decline is retried on the model Anthropic recommends for its category.
			Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		}
		if p.spec.SystemPrompt == "" {
			params.System = nil
		}
		p.mu.Unlock()
		res, err := p.client.Beta.Messages.New(ctx, params)
		if err != nil {
			if ctx.Err() != nil {
				return "interrupted", cost
			}
			p.emit(fmt.Sprintf("m:%d:%d:error", p.turn, step), &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "The model could not be reached: " + short(err)}}})
			return "error", cost
		}
		cost += price(res.Model, &res.Usage)
		p.mu.Lock()
		p.msgs = append(p.msgs, res.ToParam())
		p.mu.Unlock()
		var uses []anthropic.BetaToolUseBlock
		for i := range res.Content {
			b := &res.Content[i]
			switch b.Type {
			case "text":
				if t := strings.TrimSpace(b.Text); t != "" {
					p.emit(fmt.Sprintf("m:%d:%d:%d", p.turn, step, i), &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: t}}})
				}
			case "tool_use":
				uses = append(uses, b.AsToolUse())
			}
		}
		if res.StopReason == "refusal" {
			p.emit(fmt.Sprintf("m:%d:%d:refusal", p.turn, step), &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "The model declined this step."}}})
			return "error", cost
		}
		if len(uses) == 0 {
			return "completed", cost
		}
		results := p.runTools(ctx, uses)
		p.mu.Lock()
		p.msgs = append(p.msgs, anthropic.NewBetaUserMessage(results...))
		p.mu.Unlock()
		p.save()
		if ctx.Err() != nil {
			return "interrupted", cost
		}
	}
	return "error", cost
}

// runTools carries out one turn's calls in order. A computer action that fails stops the rest of the batch.
func (p *proc) runTools(ctx context.Context, uses []anthropic.BetaToolUseBlock) []anthropic.BetaContentBlockParamUnion {
	var out []anthropic.BetaContentBlockParamUnion
	failed := false
	for _, u := range uses {
		in, _ := json.Marshal(u.Input)
		computer := u.ToolsetName == "computer"
		native := u.Name
		cat := "mcp"
		if computer {
			native, cat = "computer_"+u.Name, "computer"
		}
		id := "t:" + u.ID
		info := &pb.ToolInfo{Category: cat, Title: titleOf(u.Name, in), Native: native, InputJson: string(in)}
		r := anthropic.BetaToolResultBlockParam{ToolUseID: u.ID}
		if computer {
			r.ToolsetName = anthropic.String("computer")
		}
		if computer && failed {
			r.IsError = anthropic.Bool(true)
			r.Content = text("Not executed: an earlier computer action in this turn failed.")
			out = append(out, anthropic.BetaContentBlockParamUnion{OfToolResult: &r})
			continue
		}
		p.emit(id, &pb.StreamEvent{Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: "in_progress", Tool: info}}})
		var res harness.ToolResult
		var err error
		if computer {
			res, err = p.computer(ctx, u.Name, in)
		} else {
			res, err = p.spec.Call(ctx, u.Name, in)
		}
		status := "completed"
		if err != nil {
			status = "failed"
			r.IsError = anthropic.Bool(true)
			r.Content = text(err.Error())
			failed = failed || computer
		} else if computer && len(res.Image) > 0 && u.Name == "screenshot" {
			r.Content = []anthropic.BetaToolResultBlockParamContentUnion{{OfImage: &anthropic.BetaImageBlockParam{
				Source: anthropic.BetaImageBlockParamSourceUnion{OfBase64: &anthropic.BetaBase64ImageSourceParam{
					Data: base64.StdEncoding.EncodeToString(res.Image), MediaType: "image/jpeg",
				}},
			}}}
		} else if computer {
			r.Content = text("OK")
		} else {
			r.Content = text(res.Text)
		}
		output := res.Text
		if err != nil {
			output = err.Error()
		}
		p.emit(id, &pb.StreamEvent{Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: status, Tool: info, Output: output}}})
		out = append(out, anthropic.BetaContentBlockParamUnion{OfToolResult: &r})
	}
	return out
}

func text(s string) []anthropic.BetaToolResultBlockParamContentUnion {
	return []anthropic.BetaToolResultBlockParamContentUnion{{OfText: &anthropic.BetaTextBlockParam{Text: s}}}
}

// computer turns one toolset member into the daemon's screen actions.
func (p *proc) computer(ctx context.Context, member string, raw json.RawMessage) (harness.ToolResult, error) {
	var in struct {
		Coordinate      []float64 `json:"coordinate"`
		Text            string    `json:"text"`
		Repeat          int       `json:"repeat"`
		ScrollDirection string    `json:"scroll_direction"`
		ScrollAmount    int       `json:"scroll_amount"`
		Duration        float64   `json:"duration"`
	}
	_ = json.Unmarshal(raw, &in)
	call := func(action string, args map[string]any) (harness.ToolResult, error) {
		b, _ := json.Marshal(args)
		r, err := p.spec.Call(ctx, "computer_"+action, b)
		if err == nil && r.Width > 0 {
			p.mu.Lock()
			p.w, p.h = r.Width, r.Height
			p.mu.Unlock()
		}
		return r, err
	}
	at := func() (float64, float64, bool) {
		if len(in.Coordinate) == 2 {
			return in.Coordinate[0], in.Coordinate[1], true
		}
		return 0, 0, false
	}
	if !enabled[member] {
		return harness.ToolResult{}, fmt.Errorf("%s is not available on this computer", member)
	}
	switch member {
	case "screenshot":
		return call("screenshot", nil)
	case "left_click", "right_click", "double_click":
		x, y, ok := at()
		if !ok {
			return harness.ToolResult{}, errors.New("give a coordinate to click")
		}
		return call("click", map[string]any{"x": x, "y": y, "button": strings.TrimSuffix(member, "_click")})
	case "type":
		return call("type", map[string]any{"text": in.Text})
	case "key":
		n := min(max(in.Repeat, 1), 100)
		var r harness.ToolResult
		var err error
		for range n {
			if r, err = call("key", map[string]any{"keys": in.Text}); err != nil {
				break
			}
		}
		return r, err
	case "scroll":
		x, y, ok := at()
		if !ok {
			p.mu.Lock()
			x, y = float64(p.w)/2, float64(p.h)/2
			p.mu.Unlock()
		}
		amount := max(in.ScrollAmount, 1)
		switch in.ScrollDirection {
		case "down":
		case "up":
			amount = -amount
		default:
			return harness.ToolResult{}, errors.New("this computer scrolls up and down only")
		}
		return call("scroll", map[string]any{"x": x, "y": y, "dy": amount})
	case "wait":
		d := time.Duration(math.Min(in.Duration, 300) * float64(time.Second))
		select {
		case <-time.After(d):
		case <-ctx.Done():
		}
		return harness.ToolResult{Text: "OK"}, ctx.Err()
	}
	return harness.ToolResult{}, fmt.Errorf("%s is not available on this computer", member)
}

func titleOf(name string, in json.RawMessage) string {
	var m map[string]any
	_ = json.Unmarshal(in, &m)
	switch name {
	case "type", "key":
		if t, _ := m["text"].(string); t != "" {
			return name + " " + t
		}
	case "left_click", "right_click", "double_click":
		if c, ok := m["coordinate"].([]any); ok && len(c) == 2 {
			return fmt.Sprintf("%s at %v, %v", strings.ReplaceAll(name, "_", " "), c[0], c[1])
		}
	}
	return strings.ReplaceAll(name, "_", " ")
}

// price is the request's cost in dollars; the broker adds it to the API key's spend for the day.
func price(model string, u *anthropic.BetaUsage) float64 {
	in, out := 4.0, 20.0
	switch {
	case strings.HasPrefix(model, "claude-opus-5-5"):
	case strings.HasPrefix(model, "claude-fable-5-2"), strings.HasPrefix(model, "claude-mythos-5-2"):
		in, out = 8, 40
	case strings.HasPrefix(model, "claude-opus"), strings.HasPrefix(model, "claude-fable"), strings.HasPrefix(model, "claude-mythos"):
		in, out = 5, 25
	case strings.HasPrefix(model, "claude-sonnet"):
		in, out = 2, 10
	case strings.HasPrefix(model, "claude-haiku"):
		in, out = 0.1, 0.5
	}
	return (float64(u.InputTokens)*in + float64(u.CacheCreationInputTokens)*in*1.25 +
		float64(u.CacheReadInputTokens)*in*0.05 + float64(u.OutputTokens)*out) / 1e6
}

func short(err error) string {
	s := err.Error()
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}

func (p *proc) Items() <-chan harness.Item { return p.items }

func (p *proc) Send(_ context.Context, text string) error {
	select {
	case p.inbox <- text:
		return nil
	default:
		return errors.New("too many messages waiting")
	}
}

func (p *proc) SetModel(_ context.Context, model string) error {
	p.mu.Lock()
	p.model = model
	p.mu.Unlock()
	return nil
}

func (p *proc) Interrupt(context.Context) error {
	p.mu.Lock()
	stop := p.turnStop
	p.mu.Unlock()
	if stop != nil {
		stop()
	}
	return nil
}

func (p *proc) Kill()       { p.once.Do(p.cancel) }
func (p *proc) Wait() error { <-p.done; return nil }
