package acp

import (
	"encoding/json"
	"fmt"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/internal/harness"
)

// mapper turns session/update notifications into stream events. Message and thought chunks are coalesced and
// flushed every 100 ms; a tool call between chunks starts a new message.
type mapper struct {
	out     func(harness.Item)
	harness string
	mu      sync.Mutex
	turn    int
	started time.Time
	seg     int
	text    *chunk
	thought *chunk
	tools   map[string]toolCall
	replay  bool
	stop    chan struct{}
	ended   bool
}

type chunk struct {
	id    string
	began bool
	buf   strings.Builder
}

type toolCall struct {
	ID        string          `json:"toolCallId"`
	Title     string          `json:"title"`
	Kind      string          `json:"kind"`
	Status    string          `json:"status"`
	RawInput  json.RawMessage `json:"rawInput"`
	RawOutput json.RawMessage `json:"rawOutput"`
	Content   []struct {
		Type    string  `json:"type"`
		Path    string  `json:"path"`
		OldText *string `json:"oldText"`
		NewText string  `json:"newText"`
		Content struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"content"`
	Locations []struct {
		Path string `json:"path"`
	} `json:"locations"`
}

func newMapper(out func(harness.Item), name string) *mapper {
	m := &mapper{out: out, harness: name, tools: map[string]toolCall{}, stop: make(chan struct{})}
	go func() {
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				m.mu.Lock()
				m.flush()
				m.mu.Unlock()
			case <-m.stop:
				return
			}
		}
	}()
	return m
}

func (m *mapper) end() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.ended {
		m.ended = true
		m.flush()
		close(m.stop)
	}
}

// loading drops the history an agent replays while a session loads.
func (m *mapper) loading(on bool) {
	m.mu.Lock()
	m.replay = on
	m.mu.Unlock()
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
	}
	return ev
}

func (m *mapper) send(ev *pb.StreamEvent) {
	m.flush()
	m.out(harness.Item{Event: ev})
}

func (m *mapper) flush() {
	for _, c := range []*chunk{m.thought, m.text} {
		if c == nil || c.buf.Len() == 0 {
			continue
		}
		txt := c.buf.String()
		c.buf.Reset()
		var body any = &pb.AgentMessage{Text: txt, Append: c.began}
		if c == m.thought {
			body = &pb.Thought{Text: txt, Append: c.began}
		}
		c.began = true
		m.out(harness.Item{Event: m.ev(c.id, body)})
	}
}

func (m *mapper) begin() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.turn++
	m.seg = 0
	m.text, m.thought = nil, nil
	m.started = time.Now()
	m.send(m.ev("state", &pb.SessionState{State: "running"}))
}

func (m *mapper) finish(reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.send(m.ev(fmt.Sprintf("turn:%d", m.turn), &pb.TurnEnd{DurationMs: time.Since(m.started).Milliseconds(), Reason: reason}))
	m.send(m.ev("state", &pb.SessionState{State: "idle"}))
}

// merged is a tool call with what earlier updates said about it.
func (m *mapper) merged(tc toolCall) toolCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	return merge(m.tools[tc.ID], tc)
}

func merge(old, nu toolCall) toolCall {
	if nu.Title == "" {
		nu.Title = old.Title
	}
	if nu.Kind == "" {
		nu.Kind = old.Kind
	}
	if len(nu.RawInput) == 0 || string(nu.RawInput) == "null" || string(nu.RawInput) == "{}" {
		nu.RawInput = old.RawInput
	}
	if nu.Content == nil {
		nu.Content = old.Content
	}
	if nu.Locations == nil {
		nu.Locations = old.Locations
	}
	if nu.Status == "" {
		nu.Status = old.Status
	}
	return nu
}

func (m *mapper) piece(kind, text string) {
	c := &m.text
	prefix := "m"
	if kind == "thought" {
		c, prefix = &m.thought, "r"
	}
	if *c == nil {
		*c = &chunk{id: fmt.Sprintf("%s:%d:%d", prefix, m.turn, m.seg)}
	}
	(*c).buf.WriteString(text)
}

func (m *mapper) update(raw json.RawMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.replay {
		return
	}
	var u struct {
		Kind    string          `json:"sessionUpdate"`
		Content json.RawMessage `json:"content"`
		Entries []struct {
			Content string `json:"content"`
			Status  string `json:"status"`
		} `json:"entries"`
	}
	if json.Unmarshal(raw, &u) != nil {
		return
	}
	var c struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	switch u.Kind {
	case "agent_message_chunk":
		if json.Unmarshal(u.Content, &c) == nil && c.Type == "text" {
			m.piece("text", c.Text)
		}
	case "agent_thought_chunk":
		if json.Unmarshal(u.Content, &c) == nil && c.Type == "text" {
			m.piece("thought", c.Text)
		}
	case "plan":
		p := &pb.PlanUpdate{}
		for _, e := range u.Entries {
			state := "todo"
			switch e.Status {
			case "completed":
				state = "done"
			case "in_progress":
				state = "now"
			}
			p.Steps = append(p.Steps, &pb.ChecklistStep{Text: e.Content, State: state})
		}
		m.send(m.ev("plan", p))
	case "tool_call", "tool_call_update":
		var tc toolCall
		if json.Unmarshal(raw, &tc) != nil || tc.ID == "" {
			return
		}
		tc = merge(m.tools[tc.ID], tc)
		m.tools[tc.ID] = tc
		m.flush()
		m.seg++
		m.text, m.thought = nil, nil
		m.out(harness.Item{Event: m.ev("t:"+tc.ID, m.toolEvent(tc))})
	}
}

func (m *mapper) toolEvent(tc toolCall) *pb.ToolCall {
	var in map[string]any
	_ = json.Unmarshal(tc.RawInput, &in)
	category := map[string]string{
		"read": "read", "edit": "edit", "delete": "edit", "move": "edit", "search": "search",
		"execute": "execute", "fetch": "fetch",
	}[tc.Kind]
	if category == "" {
		category = "other"
	}
	title, native := tc.Title, tc.Kind
	if tool, ok := agentTool(tc.Title); ok {
		title, native, category = harness.AgentToolTitle(tool, in), "mcp__agent__"+tool, "mcp"
		if strings.HasPrefix(tool, "computer_") {
			category = "computer"
		}
	}
	status := "in_progress"
	switch tc.Status {
	case "completed":
		status = "completed"
	case "failed":
		status = "failed"
	}
	out := &pb.ToolCall{Status: status, Tool: &pb.ToolInfo{Category: category, Title: truncate(title, 120), Native: native, InputJson: truncate(string(tc.RawInput), 8000)}}
	var text strings.Builder
	for _, c := range tc.Content {
		switch c.Type {
		case "diff":
			old := ""
			if c.OldText != nil {
				old = *c.OldText
			}
			out.Content = append(out.Content, &pb.Content{Type: "diff", Path: c.Path, Diff: truncate(diff(old, c.NewText), 16000)})
			if tc.Kind == "edit" && out.Tool.Title == tc.Title && c.Path != "" && !strings.Contains(tc.Title, path.Base(c.Path)) {
				out.Tool.Title = "Edit " + path.Base(c.Path)
			}
		case "content":
			if c.Content.Type == "text" {
				text.WriteString(c.Content.Text)
			}
		}
	}
	if text.Len() == 0 && len(tc.RawOutput) > 0 && string(tc.RawOutput) != "null" {
		var o struct {
			Output string `json:"output"`
		}
		if json.Unmarshal(tc.RawOutput, &o) == nil && o.Output != "" {
			text.WriteString(o.Output)
		}
	}
	out.Output = truncate(text.String(), 16000)
	if tc.Kind == "execute" {
		cmd, _ := in["command"].(string)
		t := "$ " + cmd
		if out.Output != "" {
			t += "\n" + out.Output
		}
		out.Content = append(out.Content, &pb.Content{Type: "terminal", Text: truncate(t, 16000)})
	}
	if status == "failed" {
		out.ExitCode = 1
	}
	return out
}

// agentTool spots a call to our own agent MCP server in the titles ACP agents give MCP tools.
func agentTool(title string) (string, bool) {
	for _, p := range []string{"mcp__agent__", "agent_", "agent."} {
		if t, ok := strings.CutPrefix(title, p); ok && t != "" && !strings.ContainsAny(t, " /") {
			return t, true
		}
	}
	return "", false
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
