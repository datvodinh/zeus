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
		{"interrupted in a step", `{"type":"result","subtype":"error_during_execution","is_error":true,"terminal_reason":"aborted_tools","errors":["[ede_diagnostic] result_type=user"]}`, "interrupted"},
		{"interrupted in a word", `{"type":"result","subtype":"error_during_execution","is_error":true,"terminal_reason":"aborted_streaming"}`, "interrupted"},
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

func TestUsageNamesTheSessionAndTheWeek(t *testing.T) {
	t.Parallel()
	got := feed(t, `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","rateLimitType":"five_hour","unifiedWindows":{"five_hour":{"utilization":0.4,"resetsAt":5},"seven_day":{"utilization":0.1,"resetsAt":9},"seven_day_opus":{"utilization":0.9}}}}`)
	if len(got) != 1 {
		t.Fatalf("got %v", got)
	}
	windows := map[string]*pb.UsageWindow{}
	for _, w := range got[0].Usage.GetWindows() {
		windows[w.Name] = w
	}
	session, week := windows["session"], windows["week"]
	if len(windows) != 2 || session.GetUtilization() != 0.4 || session.GetResetsMs() != 5000 || week.GetUtilization() != 0.1 || week.GetResetsMs() != 9000 {
		t.Errorf("windows = %v", got[0].Usage.GetWindows())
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
