package codex

import (
	"encoding/json"
	"fmt"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// mapper turns app-server notifications into stream events. Text and reasoning deltas are coalesced and flushed
// every 100 ms.
type mapper struct {
	out     func(harness.Item)
	mu      sync.Mutex
	turn    int
	started time.Time
	blocks  map[string]*block
	order   []string
	items   map[string]item
	tokens  struct{ in, out int64 }
	lastErr string
	stop    chan struct{}
	ended   bool
}

type block struct {
	kind  string
	id    string
	began bool
	buf   strings.Builder
}

type item struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Text    string `json:"text"`
	Command string `json:"command"`
	Cwd     string `json:"cwd"`
	Status  string `json:"status"`
	Output  string `json:"aggregatedOutput"`
	Exit    *int32 `json:"exitCode"`
	Changes []struct {
		Path string `json:"path"`
		Diff string `json:"diff"`
		Kind struct {
			Type string `json:"type"`
		} `json:"kind"`
	} `json:"changes"`
	Server    string          `json:"server"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
	Result    *struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"result"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
	Summary []string `json:"summary"`
	Content []string `json:"content"`
	Query   string   `json:"query"`
}

func newMapper(out func(harness.Item)) *mapper {
	m := &mapper{out: out, blocks: map[string]*block{}, items: map[string]item{}, stop: make(chan struct{})}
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
	if m.ended {
		return
	}
	m.ended = true
	m.flush()
	close(m.stop)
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
	for _, k := range m.order {
		b := m.blocks[k]
		if b == nil || b.buf.Len() == 0 {
			continue
		}
		txt := b.buf.String()
		b.buf.Reset()
		var body any = &pb.AgentMessage{Text: txt, Append: b.began}
		if b.kind == "thought" {
			body = &pb.Thought{Text: txt, Append: b.began}
		}
		b.began = true
		m.out(harness.Item{Event: m.ev(b.id, body)})
	}
}

func (m *mapper) delta(kind, itemID, text string) {
	k := kind + itemID
	b := m.blocks[k]
	if b == nil {
		prefix := "m:"
		if kind == "thought" {
			prefix = "r:"
		}
		b = &block{kind: kind, id: prefix + itemID}
		m.blocks[k] = b
		m.order = append(m.order, k)
	}
	b.buf.WriteString(text)
}

func (m *mapper) command(itemID string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.items[itemID].Command
}

func (m *mapper) paths(itemID string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for _, c := range m.items[itemID].Changes {
		out = append(out, c.Path)
	}
	return out
}

// failed ends a turn that could not start.
func (m *mapper) failed(why string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastErr = why
	m.send(m.ev(fmt.Sprintf("turn:%d", m.turn), &pb.TurnEnd{Reason: "error"}))
	m.send(m.ev("state", &pb.SessionState{State: "idle"}))
}

func (m *mapper) note(method string, raw json.RawMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch method {
	case "turn/started":
		m.turn++
		m.started = time.Now()
		m.tokens.in, m.tokens.out, m.lastErr = 0, 0, ""
		m.blocks, m.order = map[string]*block{}, nil
		m.send(m.ev("state", &pb.SessionState{State: "running"}))
	case "item/agentMessage/delta":
		var n struct {
			ItemID string `json:"itemId"`
			Delta  string `json:"delta"`
		}
		_ = json.Unmarshal(raw, &n)
		m.delta("text", n.ItemID, n.Delta)
	case "item/reasoning/summaryTextDelta", "item/reasoning/textDelta":
		var n struct {
			ItemID string `json:"itemId"`
			Delta  string `json:"delta"`
		}
		_ = json.Unmarshal(raw, &n)
		m.delta("thought", n.ItemID, n.Delta)
	case "item/started", "item/completed":
		var n struct {
			Item item `json:"item"`
		}
		if json.Unmarshal(raw, &n) != nil {
			return
		}
		m.item(n.Item, method == "item/completed")
	case "turn/plan/updated":
		var n struct {
			Plan []struct {
				Step   string `json:"step"`
				Status string `json:"status"`
			} `json:"plan"`
		}
		_ = json.Unmarshal(raw, &n)
		p := &pb.PlanUpdate{}
		for _, s := range n.Plan {
			state := "todo"
			switch s.Status {
			case "completed":
				state = "done"
			case "inProgress":
				state = "now"
			}
			p.Steps = append(p.Steps, &pb.ChecklistStep{Text: s.Step, State: state})
		}
		m.send(m.ev("plan", p))
	case "thread/tokenUsage/updated":
		var n struct {
			Usage struct {
				Last struct {
					In     int64 `json:"inputTokens"`
					Cached int64 `json:"cachedInputTokens"`
					Out    int64 `json:"outputTokens"`
				} `json:"last"`
			} `json:"tokenUsage"`
		}
		_ = json.Unmarshal(raw, &n)
		m.tokens.in += n.Usage.Last.In
		m.tokens.out += n.Usage.Last.Out
	case "account/rateLimits/updated":
		if u := usageOf(raw); u != nil {
			m.out(harness.Item{Usage: u})
		}
	case "error":
		var n struct {
			Error     turnError `json:"error"`
			WillRetry bool      `json:"willRetry"`
		}
		_ = json.Unmarshal(raw, &n)
		if !n.WillRetry {
			m.lastErr = n.Error.Message
		}
	case "turn/completed":
		var n struct {
			Turn struct {
				Status string     `json:"status"`
				Error  *turnError `json:"error"`
			} `json:"turn"`
		}
		_ = json.Unmarshal(raw, &n)
		reason := "completed"
		switch n.Turn.Status {
		case "interrupted":
			reason = "interrupted"
		case "failed":
			reason = "error"
			if n.Turn.Error != nil && n.Turn.Error.limited() {
				reason = "limited"
			}
		}
		m.send(m.ev(fmt.Sprintf("turn:%d", m.turn), &pb.TurnEnd{
			InputTokens: m.tokens.in, OutputTokens: m.tokens.out,
			DurationMs: time.Since(m.started).Milliseconds(), Reason: reason,
		}))
		m.send(m.ev("state", &pb.SessionState{State: "idle"}))
	}
}

type turnError struct {
	Message string          `json:"message"`
	Info    json.RawMessage `json:"codexErrorInfo"`
}

func (e turnError) limited() bool {
	s := string(e.Info)
	return strings.Contains(s, "usageLimitExceeded") || strings.Contains(s, "rateLimitExceeded") || strings.Contains(s, "sessionBudgetExceeded")
}

func usageOf(raw json.RawMessage) *pb.Usage {
	var n struct {
		R struct {
			Primary   *window         `json:"primary"`
			Secondary *window         `json:"secondary"`
			Reached   json.RawMessage `json:"rateLimitReachedType"`
		} `json:"rateLimits"`
	}
	if json.Unmarshal(raw, &n) != nil || (n.R.Primary == nil && n.R.Secondary == nil) {
		return nil
	}
	u := &pb.Usage{Provider: "openai", Status: "allowed"}
	for name, w := range map[string]*window{"primary": n.R.Primary, "secondary": n.R.Secondary} {
		if w == nil {
			continue
		}
		util := w.Used / 100
		if util >= u.Utilization {
			u.Utilization, u.Window = util, name
			if w.Resets != nil {
				u.ResetsMs = *w.Resets * 1000
			}
		}
		if util >= 1 {
			u.Status = "limited"
		}
		u.Windows = append(u.Windows, w.pb(name))
	}
	if len(n.R.Reached) > 0 && string(n.R.Reached) != "null" {
		u.Status = "limited"
	}
	return u
}

type window struct {
	Used    float64 `json:"usedPercent"`
	Resets  *int64  `json:"resetsAt"`
	Minutes int64   `json:"windowDurationMins"`
}

const day = 24 * 60

func (w *window) pb(place string) *pb.UsageWindow {
	out := &pb.UsageWindow{Name: "session", Utilization: w.Used / 100}
	if w.Minutes > day || (w.Minutes == 0 && place == "secondary") {
		out.Name = "week"
	}
	if w.Resets != nil {
		out.ResetsMs = *w.Resets * 1000
	}
	return out
}

func (m *mapper) item(it item, done bool) {
	if !done {
		m.items[it.ID] = it
	} else if prev, ok := m.items[it.ID]; ok && it.Command == "" {
		it.Command = prev.Command
	}
	switch it.Type {
	case "agentMessage":
		if !done {
			return
		}
		if b := m.blocks["text"+it.ID]; b != nil && (b.began || b.buf.Len() > 0) {
			m.flush()
			return
		}
		if it.Text != "" {
			m.send(m.ev("m:"+it.ID, &pb.AgentMessage{Text: it.Text}))
		}
	case "reasoning":
		if !done {
			return
		}
		if b := m.blocks["thought"+it.ID]; b != nil && (b.began || b.buf.Len() > 0) {
			m.flush()
			return
		}
		if t := strings.Join(append(it.Summary, it.Content...), "\n"); strings.TrimSpace(t) != "" {
			m.send(m.ev("r:"+it.ID, &pb.Thought{Text: t}))
		}
	case "commandExecution":
		tc := &pb.ToolCall{Status: status(it.Status, done), Tool: &pb.ToolInfo{Category: "execute", Title: truncate(it.Command, 80), Native: "shell"}}
		if !done {
			in, _ := json.Marshal(map[string]string{"command": it.Command, "cwd": it.Cwd})
			tc.Tool.InputJson = string(in)
			tc.Content = []*pb.Content{{Type: "terminal", Text: "$ " + it.Command}}
		} else {
			tc.Output = truncate(it.Output, 16000)
			tc.Content = []*pb.Content{{Type: "terminal", Text: truncate("$ "+it.Command+"\n"+it.Output, 16000)}}
			if it.Exit != nil {
				tc.ExitCode = *it.Exit
			}
			if tc.Status == "failed" && tc.ExitCode == 0 {
				tc.ExitCode = 1
			}
		}
		m.send(m.ev("t:"+it.ID, tc))
	case "fileChange":
		tc := &pb.ToolCall{Status: status(it.Status, done), Tool: &pb.ToolInfo{Category: "edit", Title: editTitle(it), Native: "apply_patch"}}
		for _, c := range it.Changes {
			tc.Content = append(tc.Content, &pb.Content{Type: "diff", Path: c.Path, Diff: truncate(c.Diff, 16000)})
		}
		m.send(m.ev("t:"+it.ID, tc))
	case "mcpToolCall":
		var in map[string]any
		_ = json.Unmarshal(it.Arguments, &in)
		native := "mcp__" + it.Server + "__" + it.Tool
		title := it.Server + ": " + strings.ReplaceAll(it.Tool, "_", " ")
		category := "mcp"
		if it.Server == "agent" {
			title = harness.AgentToolTitle(it.Tool, in)
			if strings.HasPrefix(it.Tool, "computer_") {
				category = "computer"
			}
		}
		if it.Server == "coordinator" {
			title = harness.CoordToolTitle(it.Tool, in)
		}
		tc := &pb.ToolCall{Status: status(it.Status, done), Tool: &pb.ToolInfo{Category: category, Title: title, Native: native}}
		if !done {
			tc.Tool.InputJson = truncate(string(it.Arguments), 8000)
		} else {
			var sb strings.Builder
			if it.Result != nil {
				for _, c := range it.Result.Content {
					if c.Type == "text" {
						sb.WriteString(c.Text)
					}
				}
			}
			if it.Error != nil {
				sb.WriteString(it.Error.Message)
			}
			tc.Output = truncate(sb.String(), 16000)
		}
		m.send(m.ev("t:"+it.ID, tc))
	case "webSearch":
		tc := &pb.ToolCall{Status: status(it.Status, done), Tool: &pb.ToolInfo{Category: "fetch", Title: "Search the web for " + truncate(it.Query, 60), Native: "web_search"}}
		m.send(m.ev("t:"+it.ID, tc))
	}
}

func status(s string, done bool) string {
	switch s {
	case "completed":
		return "completed"
	case "failed", "declined":
		return "failed"
	}
	if done {
		return "completed"
	}
	return "in_progress"
}

func editTitle(it item) string {
	if len(it.Changes) == 1 {
		return "Edit " + path.Base(strings.ReplaceAll(it.Changes[0].Path, "\\", "/"))
	}
	return fmt.Sprintf("Edit %d files", len(it.Changes))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
