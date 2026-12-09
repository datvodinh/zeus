package claudecode

import (
	"encoding/json"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// feed maps the lines with a fresh mapper and returns everything it put out, flushed.
func feed(t *testing.T, lines ...string) []harness.Item {
	t.Helper()
	var got []harness.Item
	m := newMapper(func(it harness.Item) { got = append(got, it) })
	for _, l := range lines {
		m.line([]byte(l))
	}
	m.flush()
	return got
}

func events(items []harness.Item) []*pb.StreamEvent {
	var out []*pb.StreamEvent
	for _, it := range items {
		if it.Event != nil {
			out = append(out, it.Event)
		}
	}
	return out
}

func toolCalls(items []harness.Item) []*pb.StreamEvent {
	var out []*pb.StreamEvent
	for _, ev := range events(items) {
		if ev.GetToolCall() != nil {
			out = append(out, ev)
		}
	}
	return out
}

const initLine = `{"type":"system","subtype":"init","session_id":"sess-1"}`

func assistantLine(t *testing.T, msgID string, blocks ...map[string]any) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{"id": msgID, "content": blocks}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func resultLine(t *testing.T, toolUseID string, content any, isError bool) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"content": []any{
		map[string]any{"type": "tool_result", "tool_use_id": toolUseID, "content": content, "is_error": isError},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestInitLineGivesTheSessionAndARunningState(t *testing.T) {
	t.Parallel()
	got := feed(t, initLine)
	if len(got) != 2 {
		t.Fatalf("want the session and a state, got %d items", len(got))
	}
	if got[0].Session != "sess-1" {
		t.Errorf("session = %q", got[0].Session)
	}
	ev := got[1].Event
	if ev.GetSessionState().GetState() != "running" || ev.GetId() != "state" || ev.GetTurn() != "1" {
		t.Errorf("state event = %v", ev)
	}
}

func TestSystemLinesOtherThanInitAreDropped(t *testing.T) {
	t.Parallel()
	if got := feed(t, `{"type":"system","subtype":"status","session_id":"s"}`); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestEachInitLineStartsTheNextTurn(t *testing.T) {
	t.Parallel()
	got := events(feed(t, initLine, `{"type":"result"}`, initLine))
	last := got[len(got)-1]
	if last.GetTurn() != "2" || last.GetSessionState().GetState() != "running" {
		t.Fatalf("second init = %v", last)
	}
}

func TestStreamedTextIsCoalescedAndNotRepeatedByTheAssistantLine(t *testing.T) {
	t.Parallel()
	var got []harness.Item
	m := newMapper(func(it harness.Item) { got = append(got, it) })
	for _, l := range []string{
		initLine,
		`{"type":"stream_event","event":{"type":"message_start","message":{"id":"msg1"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_start","index":0,"content_block":{"type":"text"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hel"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"lo"}}}`,
	} {
		m.line([]byte(l))
	}
	if n := len(events(got)); n != 1 {
		t.Fatalf("deltas went out before a flush: %d events", n)
	}
	m.flush()
	m.line([]byte(`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":" there"}}}`))
	m.line([]byte(`{"type":"stream_event","event":{"type":"content_block_stop","index":0}}`))
	m.line([]byte(assistantLine(t, "msg1", map[string]any{"type": "text", "text": "Hello there"})))
	m.flush()
	evs := events(got)[1:]
	if len(evs) != 2 {
		t.Fatalf("want two text events, got %v", evs)
	}
	first, second := evs[0], evs[1]
	if first.GetId() != "m:msg1:0" || first.GetAgentMessage().GetText() != "Hello" || first.GetAgentMessage().GetAppend() {
		t.Errorf("first = %v", first)
	}
	if second.GetId() != "m:msg1:0" || second.GetAgentMessage().GetText() != " there" || !second.GetAgentMessage().GetAppend() {
		t.Errorf("second = %v", second)
	}
}

func TestStreamedThinkingBecomesAThought(t *testing.T) {
	t.Parallel()
	got := events(feed(
		t,
		`{"type":"stream_event","event":{"type":"message_start","message":{"id":"m"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_start","index":2,"content_block":{"type":"thinking"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":2,"delta":{"type":"thinking_delta","thinking":"hmm"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_stop","index":2}}`,
		assistantLine(t, "m", map[string]any{"type": "thinking", "thinking": "hmm"}),
	))
	if len(got) != 1 || got[0].GetThought().GetText() != "hmm" || got[0].GetId() != "m:m:2" {
		t.Fatalf("got %v", got)
	}
}

func TestDeltaForABlockThatNeverStartedIsDropped(t *testing.T) {
	t.Parallel()
	got := feed(
		t,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":7,"delta":{"type":"text_delta","text":"x"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_start","index":1,"content_block":{"type":"tool_use"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta"}}}`,
	)
	if len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestAssistantTextThatWasNotStreamedIsSentWhole(t *testing.T) {
	t.Parallel()
	got := events(feed(t, assistantLine(
		t, "msg2",
		map[string]any{"type": "thinking", "thinking": ""},
		map[string]any{"type": "thinking", "thinking": "plan"},
		map[string]any{"type": "text", "text": "done"},
	)))
	if len(got) != 2 {
		t.Fatalf("want a thought and a message (the empty thought skipped), got %v", got)
	}
	if got[0].GetThought().GetText() != "plan" || got[0].GetId() != "m:msg2:a1" {
		t.Errorf("thought = %v", got[0])
	}
	if got[1].GetAgentMessage().GetText() != "done" || got[1].GetId() != "m:msg2:a2" || got[1].GetAgentMessage().GetAppend() {
		t.Errorf("message = %v", got[1])
	}
}

func TestToolUseThenResultIsOneCallThatCompletes(t *testing.T) {
	t.Parallel()
	got := toolCalls(feed(
		t,
		assistantLine(t, "m", map[string]any{"type": "tool_use", "id": "tu1", "name": "Bash", "input": map[string]any{"command": "ls -la", "description": "List files"}}),
		resultLine(t, "tu1", "a.txt\nb.txt", false),
	))
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	start, end := got[0], got[1]
	if start.GetId() != "t:tu1" || end.GetId() != "t:tu1" {
		t.Errorf("ids = %q, %q", start.GetId(), end.GetId())
	}
	st := start.GetToolCall()
	if st.GetStatus() != "in_progress" || st.GetTool().GetCategory() != "execute" || st.GetTool().GetTitle() != "List files" || st.GetTool().GetNative() != "Bash" {
		t.Errorf("start = %v", st)
	}
	var in map[string]string
	if err := json.Unmarshal([]byte(st.GetTool().GetInputJson()), &in); err != nil || in["command"] != "ls -la" {
		t.Errorf("input json = %q (%v)", st.GetTool().GetInputJson(), err)
	}
	if c := st.GetContent(); len(c) != 1 || c[0].GetType() != "terminal" || c[0].GetText() != "$ ls -la" {
		t.Errorf("start content = %v", c)
	}
	en := end.GetToolCall()
	if en.GetStatus() != "completed" || en.GetExitCode() != 0 || en.GetOutput() != "a.txt\nb.txt" {
		t.Errorf("end = %v", en)
	}
	if c := en.GetContent(); len(c) != 1 || c[0].GetType() != "terminal" || c[0].GetText() != "a.txt\nb.txt" {
		t.Errorf("end content = %v", c)
	}
}

func TestToolResultFailsOnAnErrorOrARefusedHook(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		content any
		isError bool
		status  string
		exit    int32
	}{
		{"plain result", "ok", false, "completed", 0},
		{"is_error", "boom", true, "failed", 1},
		{"hook refusal", "PreToolUse:Bash hook blocked this", false, "failed", 1},
		{"text parts", []any{map[string]any{"type": "text", "text": "ok"}}, false, "completed", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := toolCalls(feed(
				t,
				assistantLine(t, "m", map[string]any{"type": "tool_use", "id": "x", "name": "Read", "input": map[string]any{"file_path": "/a/b.go"}}),
				resultLine(t, "x", c.content, c.isError),
			))
			if len(got) != 2 {
				t.Fatalf("got %v", got)
			}
			tc := got[1].GetToolCall()
			if tc.GetStatus() != c.status || tc.GetExitCode() != c.exit {
				t.Errorf("status %q exit %d, want %q %d", tc.GetStatus(), tc.GetExitCode(), c.status, c.exit)
			}
			if tc.GetTool().GetTitle() != "Read b.go" || len(tc.GetContent()) != 0 {
				t.Errorf("end = %v", tc)
			}
		})
	}
}

func TestToolResultForAnUnknownCallIsDropped(t *testing.T) {
	t.Parallel()
	got := feed(
		t,
		resultLine(t, "never-started", "x", false),
		`{"type":"user","message":{"content":[{"type":"text","text":"hi"}]}}`,
		`{"type":"user","message":{"content":"a plain string"}}`,
	)
	if len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestTodoWriteBecomesThePlanAndItsResultIsSilent(t *testing.T) {
	t.Parallel()
	got := events(feed(
		t,
		assistantLine(t, "m", map[string]any{"type": "tool_use", "id": "td", "name": "TodoWrite", "input": map[string]any{"todos": []any{
			map[string]any{"content": "one", "status": "completed"},
			map[string]any{"content": "two", "status": "in_progress"},
			map[string]any{"content": "three", "status": "pending"},
			"not an object",
		}}}),
		resultLine(t, "td", "Todos updated", false),
	))
	if len(got) != 1 || got[0].GetId() != "plan" {
		t.Fatalf("got %v", got)
	}
	steps := got[0].GetPlan().GetSteps()
	want := [][2]string{{"one", "done"}, {"two", "now"}, {"three", "todo"}, {"", "todo"}}
	if len(steps) != len(want) {
		t.Fatalf("steps = %v", steps)
	}
	for i, w := range want {
		if steps[i].GetText() != w[0] || steps[i].GetState() != w[1] {
			t.Errorf("step %d = %v, want %v", i, steps[i], w)
		}
	}
}

func TestResultLineEndsTheTurnWithItsReasonAndTotals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, line, reason string
	}{
		{"default", `{"type":"result"}`, "completed"},
		{"terminal reason kept", `{"type":"result","terminal_reason":"max_turns"}`, "max_turns"},
		{"error", `{"type":"result","is_error":true,"result":"it broke"}`, "error"},
		{"error overrides the terminal reason", `{"type":"result","is_error":true,"terminal_reason":"max_turns"}`, "error"},
		{"limit in the result text", `{"type":"result","is_error":true,"result":"Usage LIMIT reached"}`, "limited"},
		{"limit in the errors", `{"type":"result","is_error":true,"errors":["x","rate limit hit"]}`, "limited"},
		{"limit without an error stays completed", `{"type":"result","result":"the limit is fine"}`, "completed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := events(feed(t, initLine, c.line))
			if len(got) != 3 {
				t.Fatalf("got %v", got)
			}
			end := got[1]
			if end.GetId() != "turn:1" || end.GetTurnEnd().GetReason() != c.reason {
				t.Errorf("turn end = %v, want reason %q", end, c.reason)
			}
			if got[2].GetSessionState().GetState() != "idle" {
				t.Errorf("last = %v, want idle", got[2])
			}
		})
	}
}

func TestResultLineAddsCachedTokensToTheInput(t *testing.T) {
	t.Parallel()
	got := events(feed(t, `{"type":"result","duration_ms":1234,"total_cost_usd":0.25,
		"usage":{"input_tokens":10,"cache_creation_input_tokens":20,"cache_read_input_tokens":300,"output_tokens":7}}`))
	te := got[0].GetTurnEnd()
	if te.GetInputTokens() != 330 || te.GetOutputTokens() != 7 || te.GetCostUsd() != 0.25 || te.GetDurationMs() != 1234 {
		t.Fatalf("turn end = %v", te)
	}
}

func TestTextStreamedInTheNextTurnStartsANewMessage(t *testing.T) {
	t.Parallel()
	turn := func(id string) []string {
		return []string{
			initLine,
			`{"type":"stream_event","event":{"type":"message_start","message":{"id":"` + id + `"}}}`,
			`{"type":"stream_event","event":{"type":"content_block_start","index":0,"content_block":{"type":"text"}}}`,
			`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"hi"}}}`,
			`{"type":"stream_event","event":{"type":"content_block_stop","index":0}}`,
			`{"type":"result"}`,
		}
	}
	var msgs []*pb.StreamEvent
	for _, ev := range events(feed(t, append(turn("a"), turn("b")...)...)) {
		if ev.GetAgentMessage() != nil {
			msgs = append(msgs, ev)
		}
	}
	if len(msgs) != 2 {
		t.Fatalf("got %v", msgs)
	}
	if msgs[0].GetId() != "m:a:0" || msgs[1].GetId() != "m:b:0" || msgs[1].GetAgentMessage().GetAppend() || msgs[1].GetTurn() != "2" {
		t.Errorf("messages = %v", msgs)
	}
}

func TestRateLimitEventBecomesAUsageSample(t *testing.T) {
	t.Parallel()
	got := feed(t, `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","resetsAt":100,"rateLimitType":"five_hour",
		"unifiedWindows":{"five_hour":{"utilization":0.4,"resetsAt":200,"status":"allowed"},"seven_day":{"utilization":0.9,"resetsAt":300,"status":"allowed"}}}}`)
	if len(got) != 1 || got[0].Usage == nil {
		t.Fatalf("got %v", got)
	}
	u := got[0].Usage
	if u.GetProvider() != "anthropic" || u.GetWindow() != "seven_day" || u.GetUtilization() != 0.9 || u.GetResetsMs() != 300_000 || u.GetStatus() != "allowed" {
		t.Errorf("usage = %v", u)
	}
	if got := feed(t, `{"type":"rate_limit_event"}`); len(got) != 0 {
		t.Errorf("an event without info gave %v", got)
	}
}

func TestUsageIsLimitedWhenTheEventOrAnyWindowIsRejected(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, line, status, window string }{
		{"event rejected", `{"status":"rejected","resetsAt":5,"rateLimitType":"five_hour"}`, "limited", "five_hour"},
		{"window rejected", `{"status":"allowed","rateLimitType":"five_hour","unifiedWindows":{"seven_day":{"utilization":1,"status":"rejected"}}}`, "limited", "seven_day"},
		{"nothing rejected", `{"status":"allowed_warning","rateLimitType":"five_hour"}`, "allowed", "five_hour"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := feed(t, `{"type":"rate_limit_event","rate_limit_info":`+c.line+`}`)
			if len(got) != 1 || got[0].Usage.GetStatus() != c.status || got[0].Usage.GetWindow() != c.window {
				t.Fatalf("got %v", got)
			}
		})
	}
}

func TestUnknownLinesAreKeptAsOtherAndControlResponsesDropped(t *testing.T) {
	t.Parallel()
	got := events(feed(t, `{"type":"control_response","response":{}}`, `{"type":"tool_progress","n":1}`))
	if len(got) != 1 {
		t.Fatalf("got %v", got)
	}
	o := got[0].GetOther()
	if o.GetHarness() != "claude-code" || o.GetRawJson() != `{"type":"tool_progress","n":1}` {
		t.Errorf("other = %v", o)
	}
}

func TestMalformedAndTruncatedLinesAreDroppedWithoutAPanic(t *testing.T) {
	t.Parallel()
	whole := assistantLine(t, "m", map[string]any{"type": "tool_use", "id": "tu1", "name": "Bash", "input": map[string]any{"command": "ls"}})
	lines := []string{
		"", "   ", "not json", "[]", `"a string"`, "42", `{"type":`, `{"type":"assistant","message":`,
		`{"type":"assistant","message":{"content":"text, not blocks"}}`,
		`{"type":"assistant","message":{"content":{"type":"text"}}}`,
		`{"type":"assistant"}`,
		`{"type":"user"}`,
		`{"type":"stream_event"}`,
		`{"type":"stream_event","event":"x"}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":-1}}`,
		`{"type":"result","usage":"none"}`,
		`{"type":"system","subtype":3}`,
		"\x00\xff\xfe",
	}
	for i := 1; i < len(whole); i += 7 {
		lines = append(lines, whole[:i])
	}
	if got := feed(t, lines...); len(got) != 0 {
		t.Fatalf("got %d items, first %v", len(got), got[0])
	}
}

func TestOversizedPayloadsAreCutBeforeTheyAreSent(t *testing.T) {
	t.Parallel()
	big := strings.Repeat("x", 3<<20)
	got := events(feed(
		t,
		assistantLine(t, "m", map[string]any{"type": "tool_use", "id": "w", "name": "Write", "input": map[string]any{"file_path": "/a", "content": big}}),
		assistantLine(t, "m", map[string]any{"type": "tool_use", "id": "b", "name": "Bash", "input": map[string]any{"command": big}}),
		resultLine(t, "b", big, false),
		`{"type":"mystery","blob":"`+big+`"}`,
	))
	if len(got) != 4 {
		t.Fatalf("got %d events", len(got))
	}
	write, bash, res, other := got[0].GetToolCall(), got[1].GetToolCall(), got[2].GetToolCall(), got[3].GetOther()
	if n := len(write.GetTool().GetInputJson()); n > 8100 {
		t.Errorf("input json is %d bytes", n)
	}
	if n := len(write.GetContent()[0].GetDiff()); n > 16100 {
		t.Errorf("diff is %d bytes", n)
	}
	if n := len(bash.GetTool().GetTitle()); n > 90 {
		t.Errorf("title is %d bytes", n)
	}
	if n := len(res.GetOutput()); n > 16100 || !strings.HasSuffix(res.GetOutput(), "…") {
		t.Errorf("output is %d bytes", n)
	}
	if n := len(res.GetContent()[0].GetText()); n > 16100 {
		t.Errorf("terminal text is %d bytes", n)
	}
	if n := len(other.GetRawJson()); n > 4100 {
		t.Errorf("raw json is %d bytes", n)
	}
}
