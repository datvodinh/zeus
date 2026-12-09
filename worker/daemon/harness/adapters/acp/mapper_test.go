package acp

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// sink collects what a mapper puts out.
type sink struct {
	mu  sync.Mutex
	evs []*pb.StreamEvent
}

func (s *sink) out(it harness.Item) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evs = append(s.evs, it.Event)
}

func (s *sink) events() []*pb.StreamEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*pb.StreamEvent{}, s.evs...)
}

func newTestMapper(t *testing.T) (*mapper, *sink) {
	t.Helper()
	s := &sink{}
	m := newMapper(s.out, "fake")
	t.Cleanup(m.end)
	return m, s
}

func chunkUpdate(kind, text string) json.RawMessage {
	b, _ := json.Marshal(map[string]any{"sessionUpdate": kind, "content": map[string]any{"type": "text", "text": text}})
	return b
}

// spoken joins the pieces of each message or thought by event id, in the order the ids first appeared. The mapper
// flushes on a timer, so one message may arrive in one piece or several.
func spoken(t *testing.T, evs []*pb.StreamEvent) (ids []string, text map[string]string) {
	t.Helper()
	text = map[string]string{}
	for _, ev := range evs {
		var piece string
		var appended bool
		switch {
		case ev.GetAgentMessage() != nil:
			piece, appended = ev.GetAgentMessage().GetText(), ev.GetAgentMessage().GetAppend()
		case ev.GetThought() != nil:
			piece, appended = ev.GetThought().GetText(), ev.GetThought().GetAppend()
		default:
			continue
		}
		_, seen := text[ev.GetId()]
		if seen != appended {
			t.Errorf("%s: piece %q has append=%v but seen-before=%v", ev.GetId(), piece, appended, seen)
		}
		if !seen {
			ids = append(ids, ev.GetId())
		}
		text[ev.GetId()] += piece
	}
	return ids, text
}

func TestMessageChunksOfOneTurnJoinIntoOneMessage(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	m.begin()
	m.update(chunkUpdate("agent_message_chunk", "Hel"))
	m.update(chunkUpdate("agent_message_chunk", "lo "))
	m.update(chunkUpdate("agent_message_chunk", "world"))
	m.end()
	evs := s.events()
	if evs[0].GetSessionState().GetState() != "running" || evs[0].GetId() != "state" {
		t.Errorf("a turn opens with the running state, got %v", evs[0])
	}
	ids, text := spoken(t, evs)
	if len(ids) != 1 || ids[0] != "m:1:0" || text["m:1:0"] != "Hello world" {
		t.Errorf("messages = %v %v", ids, text)
	}
	for _, ev := range evs {
		if ev.GetTurn() != "1" || ev.GetTsMs() == 0 {
			t.Errorf("event %s: turn %q, ts %d", ev.GetId(), ev.GetTurn(), ev.GetTsMs())
		}
	}
}

func TestThoughtsAndMessagesKeepTheirOwnEvents(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	m.begin()
	m.update(chunkUpdate("agent_thought_chunk", "let me "))
	m.update(chunkUpdate("agent_message_chunk", "Answer"))
	m.update(chunkUpdate("agent_thought_chunk", "think"))
	m.end()
	_, text := spoken(t, s.events())
	if text["r:1:0"] != "let me think" || text["m:1:0"] != "Answer" || len(text) != 2 {
		t.Errorf("spoken = %v", text)
	}
	for _, ev := range s.events() {
		if ev.GetId() == "r:1:0" && ev.GetThought() == nil {
			t.Errorf("r:1:0 is not a thought: %v", ev)
		}
	}
}

func TestAToolCallBetweenChunksStartsANewMessage(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	m.begin()
	m.update(chunkUpdate("agent_message_chunk", "before"))
	m.update(json.RawMessage(`{"sessionUpdate":"tool_call","toolCallId":"c1","title":"Read a.go","kind":"read"}`))
	m.update(chunkUpdate("agent_message_chunk", "after"))
	m.end()
	evs := s.events()
	ids, text := spoken(t, evs)
	if strings.Join(ids, ",") != "m:1:0,m:1:1" || text["m:1:0"] != "before" || text["m:1:1"] != "after" {
		t.Errorf("messages = %v %v", ids, text)
	}
	var order []string
	for _, ev := range evs {
		order = append(order, ev.GetId())
	}
	if got := strings.Join(order, ","); got != "state,m:1:0,t:c1,m:1:1" {
		t.Errorf("order = %s: the text before a tool call must come out before it", got)
	}
}

func TestEachTurnNumbersItsEventsAfresh(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	m.begin()
	m.update(chunkUpdate("agent_message_chunk", "one"))
	m.update(json.RawMessage(`{"sessionUpdate":"tool_call","toolCallId":"c1","kind":"read"}`))
	m.finish("completed")
	m.begin()
	m.update(chunkUpdate("agent_message_chunk", "two"))
	m.finish("interrupted")
	evs := s.events()
	_, text := spoken(t, evs)
	if text["m:1:0"] != "one" || text["m:2:0"] != "two" {
		t.Errorf("spoken = %v", text)
	}
	var ends []string
	for i, ev := range evs {
		if te := ev.GetTurnEnd(); te != nil {
			ends = append(ends, ev.GetId()+"="+te.GetReason()+"@"+ev.GetTurn())
			if te.GetDurationMs() < 0 {
				t.Errorf("turn lasted %d ms", te.GetDurationMs())
			}
			if next := evs[i+1]; next.GetSessionState().GetState() != "idle" {
				t.Errorf("a turn end is followed by %v, want the idle state", next)
			}
		}
	}
	if strings.Join(ends, ",") != "turn:1=completed@1,turn:2=interrupted@2" {
		t.Errorf("turn ends = %v", ends)
	}
}

func TestPlanEntriesBecomeChecklistSteps(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	m.update(json.RawMessage(`{"sessionUpdate":"plan","entries":[
		{"content":"look","status":"completed"},{"content":"fix","status":"in_progress"},
		{"content":"test","status":"pending"},{"content":"ship","status":"something new"},{"content":"rest"}]}`))
	evs := s.events()
	if len(evs) != 1 || evs[0].GetId() != "plan" {
		t.Fatalf("events = %v", evs)
	}
	var got []string
	for _, st := range evs[0].GetPlan().GetSteps() {
		got = append(got, st.GetText()+"="+st.GetState())
	}
	if strings.Join(got, ",") != "look=done,fix=now,test=todo,ship=todo,rest=todo" {
		t.Errorf("steps = %v", got)
	}
}

func TestAnEmptyPlanClearsTheChecklist(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	m.update(json.RawMessage(`{"sessionUpdate":"plan","entries":[]}`))
	if evs := s.events(); len(evs) != 1 || evs[0].GetPlan() == nil || len(evs[0].GetPlan().GetSteps()) != 0 {
		t.Errorf("events = %v", evs)
	}
}

func TestHistoryReplayedWhileASessionLoadsIsDropped(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	m.loading(true)
	m.update(chunkUpdate("agent_message_chunk", "old answer"))
	m.update(json.RawMessage(`{"sessionUpdate":"tool_call","toolCallId":"old","kind":"read"}`))
	m.update(json.RawMessage(`{"sessionUpdate":"plan","entries":[{"content":"old"}]}`))
	m.loading(false)
	m.update(chunkUpdate("agent_message_chunk", "new answer"))
	m.end()
	evs := s.events()
	_, text := spoken(t, evs)
	if len(evs) != 1 || len(text) != 1 || !strings.HasSuffix(text[evs[0].GetId()], "new answer") || strings.Contains(text[evs[0].GetId()], "old") {
		t.Errorf("events = %v", evs)
	}
}

func TestUpdatesTheMapperCannotReadPutNothingOut(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	for _, raw := range []string{
		``, `null`, `42`, `"text"`, `[1,2]`, `{`, `{"sessionUpdate":`, `{"sessionUpdate":7}`, `{}`,
		`{"sessionUpdate":"unknown_kind","content":{"type":"text","text":"x"}}`,
		`{"sessionUpdate":"agent_message_chunk"}`, `{"sessionUpdate":"agent_message_chunk","content":null}`,
		`{"sessionUpdate":"agent_message_chunk","content":"bare"}`, `{"sessionUpdate":"agent_message_chunk","content":{"type":"image","data":"AA"}}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":7}}`, `{"sessionUpdate":"agent_thought_chunk","content":[]}`,
		`{"sessionUpdate":"plan","entries":"none"}`, `{"sessionUpdate":"plan","entries":[1]}`,
		`{"sessionUpdate":"tool_call"}`, `{"sessionUpdate":"tool_call","toolCallId":""}`, `{"sessionUpdate":"tool_call","toolCallId":9}`,
		`{"sessionUpdate":"tool_call","toolCallId":"c","content":"text"}`, `{"sessionUpdate":"tool_call_update","toolCallId":"c","locations":{}}`,
		`{"sessionUpdate":"current_mode_update","currentModeId":"x"}`,
	} {
		m.update(json.RawMessage(raw))
	}
	m.end()
	if evs := s.events(); len(evs) != 0 {
		t.Errorf("unreadable updates put out %d events: %v", len(evs), evs)
	}
}

func TestEndFlushesWhatIsPendingAndMayBeCalledTwice(t *testing.T) {
	t.Parallel()
	s := &sink{}
	m := newMapper(s.out, "fake")
	m.update(chunkUpdate("agent_message_chunk", "last words"))
	m.end()
	m.end()
	_, text := spoken(t, s.events())
	if len(text) != 1 || text["m:0:0"] != "last words" {
		t.Errorf("spoken = %v", text)
	}
}

func TestMergeKeepsWhatEarlierUpdatesSaid(t *testing.T) {
	t.Parallel()
	old := toolCall{ID: "c", Title: "Run tests", Kind: "execute", Status: "pending", RawInput: json.RawMessage(`{"command":"go test"}`)}
	old.Locations = append(old.Locations, struct {
		Path string `json:"path"`
	}{"a.go"})
	for _, empty := range []string{``, `null`, `{}`} {
		got := merge(old, toolCall{ID: "c", RawInput: json.RawMessage(empty)})
		if got.Title != "Run tests" || got.Kind != "execute" || got.Status != "pending" || string(got.RawInput) != `{"command":"go test"}` || len(got.Locations) != 1 {
			t.Errorf("merge with empty input %q lost fields: %+v", empty, got)
		}
	}
	got := merge(old, toolCall{ID: "c", Title: "Run all tests", Kind: "other", Status: "completed", RawInput: json.RawMessage(`{"command":"go test ./..."}`)})
	if got.Title != "Run all tests" || got.Kind != "other" || got.Status != "completed" || string(got.RawInput) != `{"command":"go test ./..."}` {
		t.Errorf("merge did not take the newer fields: %+v", got)
	}
	if got := merge(toolCall{}, toolCall{ID: "n"}); got.ID != "n" || got.Title != "" {
		t.Errorf("merge with nothing before: %+v", got)
	}
}

func TestAgentToolSpotsOurOwnToolsInAnAgentsTitles(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title string
		tool  string
		ok    bool
	}{
		{"mcp__agent__post_progress", "post_progress", true},
		{"agent_report_output", "report_output", true},
		{"agent.react", "react", true},
		{"mcp__agent__", "", false},
		{"agent_", "", false},
		{"agent.", "", false},
		{"agent_run the tests", "", false},
		{"agent.md/readme", "", false},
		{"Read agent_notes.txt", "", false},
		{"mcp__github__create_issue", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		tool, ok := agentTool(c.title)
		if tool != c.tool || ok != c.ok {
			t.Errorf("agentTool(%q) = %q, %v; want %q, %v", c.title, tool, ok, c.tool, c.ok)
		}
	}
}

func TestDiffMarksRemovedAndAddedLines(t *testing.T) {
	t.Parallel()
	cases := []struct{ old, nu, want string }{
		{"", "", ""},
		{"", "a\nb\n", "+a\n+b\n"},
		{"a\nb", "", "-a\n-b\n"},
		{"a\n", "b\n", "-a\n+b\n"},
		{"x\n\ny", "x", "-x\n-\n-y\n+x\n"},
	}
	for _, c := range cases {
		if got := diff(c.old, c.nu); got != c.want {
			t.Errorf("diff(%q, %q) = %q, want %q", c.old, c.nu, got, c.want)
		}
	}
}

func TestTruncateCutsOnlyTextOverTheLimit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		s    string
		n    int
		want string
	}{
		{"", 3, ""}, {"abc", 3, "abc"}, {"abcd", 3, "abc…"}, {"abcdef", 0, "…"},
	}
	for _, c := range cases {
		if got := truncate(c.s, c.n); got != c.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", c.s, c.n, got, c.want)
		}
	}
}
