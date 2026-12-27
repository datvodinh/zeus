package claudecode

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// mapper turns stream-json lines into stream events. Text and thinking deltas are coalesced and flushed every 100 ms.
type mapper struct {
	out     func(harness.Item)
	turn    int
	msgID   string
	blocks  map[int]*block      // open streamed blocks of the current message
	queued  map[string][]string // msgID+type -> streamed item ids not yet confirmed by an assistant line
	pending []*pb.StreamEvent   // coalesced deltas
	tools   map[string]toolUse  // tool_use id -> call
	cost    float64             // of its program's turns so far, or since a /clear
	started time.Time
}

type block struct {
	kind  string // text | thinking | tool_use
	id    string
	began bool
	buf   strings.Builder
}

type toolUse struct {
	name  string
	input map[string]any
}

func newMapper(out func(harness.Item)) *mapper {
	return &mapper{out: out, blocks: map[int]*block{}, queued: map[string][]string{}, tools: map[string]toolUse{}}
}

func (m *mapper) ev(id string, body any) *pb.StreamEvent {
	ev := &pb.StreamEvent{Id: id, TsMs: time.Now().UnixMilli(), Turn: strconv.Itoa(m.turn)}
	switch b := body.(type) {
	case *pb.AgentMessage:
		ev.Body = &pb.StreamEvent_AgentMessage{AgentMessage: b}
	case *pb.Thought:
		ev.Body = &pb.StreamEvent_Thought{Thought: b}
	case *pb.ToolCall:
		ev.Body = &pb.StreamEvent_ToolCall{ToolCall: b}
	case *pb.PlanUpdate:
		ev.Body = &pb.StreamEvent_Plan{Plan: b}
	case *pb.TurnEnd:
		ev.Body = &pb.StreamEvent_TurnEnd{TurnEnd: b}
	case *pb.SessionState:
		ev.Body = &pb.StreamEvent_SessionState{SessionState: b}
	case *pb.Other:
		ev.Body = &pb.StreamEvent_Other{Other: b}
	}
	return ev
}

func (m *mapper) send(ev *pb.StreamEvent) {
	m.flush()
	m.out(harness.Item{Event: ev})
}

func (m *mapper) flush() {
	for _, b := range m.blocks {
		if b.buf.Len() == 0 {
			continue
		}
		txt := b.buf.String()
		b.buf.Reset()
		var body any
		if b.kind == "thinking" {
			body = &pb.Thought{Text: txt, Append: b.began}
		} else {
			body = &pb.AgentMessage{Text: txt, Append: b.began}
		}
		b.began = true
		m.pending = append(m.pending, m.ev(b.id, body))
	}
	for _, ev := range m.pending {
		m.out(harness.Item{Event: ev})
	}
	m.pending = m.pending[:0]
}

type line struct {
	Type      string          `json:"type"`
	Subtype   string          `json:"subtype"`
	SessionID string          `json:"session_id"`
	Event     json.RawMessage `json:"event"`
	Message   struct {
		ID      string          `json:"id"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	RateLimit *struct {
		Status    string `json:"status"`
		ResetsAt  int64  `json:"resetsAt"`
		LimitType string `json:"rateLimitType"`
		Windows   map[string]struct {
			Utilization float64 `json:"utilization"`
			ResetsAt    int64   `json:"resetsAt"`
			Status      string  `json:"status"`
		} `json:"unifiedWindows"`
	} `json:"rate_limit_info"`
	// command_lifecycle
	Command string `json:"command_uuid"`
	State   string `json:"state"`
	// result
	IsError        bool    `json:"is_error"`
	DurationMs     int64   `json:"duration_ms"`
	CostUSD        float64 `json:"total_cost_usd"`
	TerminalReason string  `json:"terminal_reason"`
	Result         string  `json:"result"`
	Usage          struct {
		Input       int64 `json:"input_tokens"`
		CacheCreate int64 `json:"cache_creation_input_tokens"`
		CacheRead   int64 `json:"cache_read_input_tokens"`
		Output      int64 `json:"output_tokens"`
	} `json:"usage"`
	Errors []string `json:"errors"`
}

type contentBlock struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Text      string          `json:"text"`
	Thinking  string          `json:"thinking"`
	Input     map[string]any  `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	IsError   bool            `json:"is_error"`
	Content   json.RawMessage `json:"content"`
}

func (m *mapper) line(raw []byte) {
	var l line
	if err := json.Unmarshal(raw, &l); err != nil {
		return
	}
	switch l.Type {
	case "system":
		if l.Subtype == "init" {
			m.out(harness.Item{Session: l.SessionID})
			m.turn++
			m.started = time.Now()
			m.send(m.ev("state", &pb.SessionState{State: "running"}))
		}
	case "stream_event":
		m.streamEvent(l.Event)
	case "assistant":
		m.assistant(l.Message.ID, l.Message.Content)
	case "user":
		m.user(l.Message.Content)
	case "command_lifecycle":
		// Only a message that was sent with an id has these lines.
		if l.State == "started" {
			m.flush()
			m.out(harness.Item{Took: l.Command})
		}
	case "rate_limit_event":
		if l.RateLimit != nil {
			m.out(harness.Item{Usage: usageOf(l.RateLimit.Status, l.RateLimit.LimitType, l.RateLimit.ResetsAt, l.RateLimit.Windows)})
		}
	case "result":
		reason := l.TerminalReason
		switch {
		case strings.HasPrefix(reason, "aborted_"):
			// The CLI calls a turn that we interrupted an error.
			reason = "interrupted"
		case l.IsError && strings.Contains(strings.ToLower(l.Result+strings.Join(l.Errors, " ")), "limit"):
			reason = "limited"
		case l.IsError:
			reason = "error"
		case reason == "":
			reason = "completed"
		}
		m.send(m.ev(fmt.Sprintf("turn:%d", m.turn), &pb.TurnEnd{
			InputTokens: l.Usage.Input + l.Usage.CacheCreate + l.Usage.CacheRead, OutputTokens: l.Usage.Output,
			CostUsd: m.costOfTurn(l.CostUSD), DurationMs: l.DurationMs, Reason: reason,
		}))
		m.send(m.ev("state", &pb.SessionState{State: "idle"}))
		// Each turn opens with its own init line.
		m.blocks = map[int]*block{}
	default:
		// Noise (status, task summaries) is dropped; anything else is kept for Details.
		if l.Type != "control_response" {
			m.send(m.ev("", &pb.Other{Harness: "claude-code", RawJson: truncate(string(raw), 4000)}))
		}
	}
}

func (m *mapper) costOfTurn(total float64) float64 {
	cost := total
	if total >= m.cost {
		cost -= m.cost
	}
	m.cost = total
	return cost
}

var windowNames = map[string]string{"five_hour": "session", "seven_day": "week"}

func usageOf(status, kind string, resets int64, windows map[string]struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    int64   `json:"resetsAt"`
	Status      string  `json:"status"`
},
) *pb.Usage {
	u := &pb.Usage{Provider: "anthropic", Window: kind, ResetsMs: resets * 1000, Status: "allowed"}
	if status == "rejected" {
		u.Status = "limited"
	}
	for name, w := range windows {
		if w.Utilization >= u.Utilization {
			u.Utilization, u.Window = w.Utilization, name
			if w.ResetsAt > 0 {
				u.ResetsMs = w.ResetsAt * 1000
			}
		}
		if w.Status == "rejected" {
			u.Status = "limited"
		}
		if n := windowNames[name]; n != "" {
			u.Windows = append(u.Windows, &pb.UsageWindow{Name: n, Utilization: w.Utilization, ResetsMs: w.ResetsAt * 1000})
		}
	}
	return u
}

func (m *mapper) streamEvent(raw json.RawMessage) {
	var e struct {
		Type    string `json:"type"`
		Index   int    `json:"index"`
		Message struct {
			ID string `json:"id"`
		} `json:"message"`
		Block contentBlock `json:"content_block"`
		Delta struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			Thinking string `json:"thinking"`
		} `json:"delta"`
	}
	if json.Unmarshal(raw, &e) != nil {
		return
	}
	switch e.Type {
	case "message_start":
		m.flush()
		m.msgID = e.Message.ID
		m.blocks = map[int]*block{}
	case "content_block_start":
		if e.Block.Type == "text" || e.Block.Type == "thinking" {
			id := fmt.Sprintf("m:%s:%d", m.msgID, e.Index)
			m.blocks[e.Index] = &block{kind: e.Block.Type, id: id}
			k := m.msgID + e.Block.Type
			m.queued[k] = append(m.queued[k], id)
		}
	case "content_block_delta":
		b := m.blocks[e.Index]
		if b == nil {
			return
		}
		switch e.Delta.Type {
		case "text_delta":
			b.buf.WriteString(e.Delta.Text)
		case "thinking_delta":
			b.buf.WriteString(e.Delta.Thinking)
		}
	case "content_block_stop":
		m.flush()
	}
}

// assistant lines carry complete blocks. Streamed text is already out; tool calls start here with their full input.
func (m *mapper) assistant(msgID string, raw json.RawMessage) {
	var blocks []contentBlock
	if json.Unmarshal(raw, &blocks) != nil {
		return
	}
	for i, b := range blocks {
		switch b.Type {
		case "text", "thinking":
			k := msgID + b.Type
			if q := m.queued[k]; len(q) > 0 {
				m.queued[k] = q[1:]
				continue
			}
			txt := b.Text
			var body any = &pb.AgentMessage{Text: txt}
			if b.Type == "thinking" {
				body = &pb.Thought{Text: b.Thinking}
				if b.Thinking == "" {
					continue
				}
			}
			m.send(m.ev(fmt.Sprintf("m:%s:a%d", msgID, i), body))
		case "tool_use":
			m.tools[b.ID] = toolUse{name: b.Name, input: b.Input}
			if b.Name == "TodoWrite" {
				m.send(m.ev("plan", planOf(b.Input)))
				continue
			}
			in, _ := json.Marshal(b.Input)
			m.send(m.ev("t:"+b.ID, &pb.ToolCall{Status: "in_progress", Tool: &pb.ToolInfo{
				Category: category(b.Name), Title: title(b.Name, b.Input), Native: b.Name, InputJson: truncate(string(in), 8000),
			}, Content: contentOf(b.Name, b.Input)}))
		}
	}
}

func (m *mapper) user(raw json.RawMessage) {
	var blocks []contentBlock
	if json.Unmarshal(raw, &blocks) != nil {
		return
	}
	for _, b := range blocks {
		if b.Type != "tool_result" {
			continue
		}
		tu, ok := m.tools[b.ToolUseID]
		if !ok || tu.name == "TodoWrite" {
			continue
		}
		out := resultText(b.Content)
		status := "completed"
		var exit int32
		if b.IsError || strings.HasPrefix(out, "PreToolUse:") {
			status, exit = "failed", 1
		}
		tc := &pb.ToolCall{Status: status, Tool: &pb.ToolInfo{Category: category(tu.name), Title: title(tu.name, tu.input), Native: tu.name}, ExitCode: exit, Output: truncate(out, 16000)}
		if tu.name == "Bash" {
			tc.Content = []*pb.Content{{Type: "terminal", Text: truncate(out, 16000)}}
		}
		m.send(m.ev("t:"+b.ToolUseID, tc))
	}
}

func resultText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	_ = json.Unmarshal(raw, &parts)
	var sb strings.Builder
	for _, p := range parts {
		switch p.Type {
		case "text":
			sb.WriteString(p.Text)
		case "image":
			sb.WriteString("[image]")
		}
	}
	return sb.String()
}

func planOf(in map[string]any) *pb.PlanUpdate {
	p := &pb.PlanUpdate{}
	todos, _ := in["todos"].([]any)
	for _, t := range todos {
		o, _ := t.(map[string]any)
		txt, _ := o["content"].(string)
		st, _ := o["status"].(string)
		state := "todo"
		switch st {
		case "completed":
			state = "done"
		case "in_progress":
			state = "now"
		}
		p.Steps = append(p.Steps, &pb.ChecklistStep{Text: txt, State: state})
	}
	return p
}

func category(name string) string {
	switch name {
	case "Read", "NotebookRead":
		return "read"
	case "Edit", "Write", "MultiEdit", "NotebookEdit":
		return "edit"
	case "Bash", "BashOutput", "KillShell":
		return "execute"
	case "Grep", "Glob", "LS":
		return "search"
	case "WebFetch", "WebSearch":
		return "fetch"
	}
	if strings.HasPrefix(name, "mcp__agent__computer_") {
		return "computer"
	}
	if strings.HasPrefix(name, "mcp__") {
		return "mcp"
	}
	return "other"
}

func str(in map[string]any, k string) string {
	v, _ := in[k].(string)
	return v
}

func title(name string, in map[string]any) string {
	base := func(p string) string { return path.Base(strings.ReplaceAll(p, "\\", "/")) }
	switch name {
	case "Read":
		return "Read " + base(str(in, "file_path"))
	case "Write":
		return "Write " + base(str(in, "file_path"))
	case "Edit", "MultiEdit":
		return "Edit " + base(str(in, "file_path"))
	case "NotebookEdit":
		return "Edit " + base(str(in, "notebook_path"))
	case "Bash":
		if d := str(in, "description"); d != "" {
			return d
		}
		return truncate(str(in, "command"), 80)
	case "Grep":
		return "Search for " + truncate(str(in, "pattern"), 60)
	case "Glob":
		return "Find " + truncate(str(in, "pattern"), 60)
	case "WebFetch":
		if u, err := url.Parse(str(in, "url")); err == nil && u.Host != "" {
			return "Fetch " + u.Host
		}
		return "Fetch a page"
	case "WebSearch":
		return "Search the web for " + truncate(str(in, "query"), 60)
	case "Task", "Agent":
		return "Run a helper: " + truncate(str(in, "description"), 60)
	}
	if t, ok := strings.CutPrefix(name, "mcp__agent__"); ok {
		return harness.AgentToolTitle(t, in)
	}
	if t, ok := strings.CutPrefix(name, "mcp__coordinator__"); ok {
		return harness.CoordToolTitle(t, in)
	}
	if rest, ok := strings.CutPrefix(name, "mcp__"); ok {
		server, tool, _ := strings.Cut(rest, "__")
		return server + ": " + strings.ReplaceAll(tool, "_", " ")
	}
	return name
}

func contentOf(name string, in map[string]any) []*pb.Content {
	switch name {
	case "Edit":
		return []*pb.Content{{Type: "diff", Path: str(in, "file_path"), Diff: diff(str(in, "old_string"), str(in, "new_string"))}}
	case "Write":
		return []*pb.Content{{Type: "diff", Path: str(in, "file_path"), Diff: diff("", truncate(str(in, "content"), 16000))}}
	case "Bash":
		return []*pb.Content{{Type: "terminal", Text: "$ " + str(in, "command")}}
	}
	return nil
}

func diff(old, nu string) string {
	old, nu = strings.TrimSuffix(old, "\n"), strings.TrimSuffix(nu, "\n")
	var sb strings.Builder
	if old != "" {
		for l := range strings.SplitSeq(old, "\n") {
			sb.WriteString("-" + l + "\n")
		}
	}
	if nu != "" {
		for l := range strings.SplitSeq(nu, "\n") {
			sb.WriteString("+" + l + "\n")
		}
	}
	return sb.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
