package codex

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// sink collects what a mapper puts out; the mapper's own timer can call it too.
type sink struct {
	mu    sync.Mutex
	items []harness.Item
}

func (s *sink) add(it harness.Item) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, it)
}

func (s *sink) events() []*pb.StreamEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*pb.StreamEvent
	for _, it := range s.items {
		if it.Event != nil {
			out = append(out, it.Event)
		}
	}
	return out
}

type noted struct{ method, params string }

// feed maps the notifications with a fresh mapper, ends it, and returns what it put out.
func feed(t *testing.T, notes ...noted) *sink {
	t.Helper()
	s := &sink{}
	m := newMapper(s.add)
	for _, n := range notes {
		m.note(n.method, json.RawMessage(n.params))
	}
	m.end()
	return s
}

func itemNote(t *testing.T, done bool, it map[string]any) noted {
	t.Helper()
	b, err := json.Marshal(map[string]any{"item": it})
	if err != nil {
		t.Fatal(err)
	}
	if done {
		return noted{"item/completed", string(b)}
	}
	return noted{"item/started", string(b)}
}

func TestTurnStartedGivesARunningStateInTheNextTurn(t *testing.T) {
	t.Parallel()
	got := feed(t, noted{"turn/started", `{"turn":{"id":"t1"}}`}, noted{"turn/started", `{}`}).events()
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	for i, ev := range got {
		if ev.GetSessionState().GetState() != "running" || ev.GetId() != "state" || ev.GetTurn() != []string{"1", "2"}[i] {
			t.Errorf("event %d = %v", i, ev)
		}
	}
}

func TestMessageDeltasAreCoalescedAndNotRepeatedWhenTheItemCompletes(t *testing.T) {
	t.Parallel()
	got := feed(
		t,
		noted{"item/agentMessage/delta", `{"itemId":"i1","delta":"Hel"}`},
		noted{"item/agentMessage/delta", `{"itemId":"i1","delta":"lo"}`},
		itemNote(t, true, map[string]any{"type": "agentMessage", "id": "i1", "text": "Hello"}),
		noted{"item/agentMessage/delta", `{"itemId":"i1","delta":" there"}`},
	).events()
	var text strings.Builder
	for i, ev := range got {
		am := ev.GetAgentMessage()
		if am == nil || ev.GetId() != "m:i1" {
			t.Fatalf("event %d = %v", i, ev)
		}
		if am.GetAppend() != (i > 0) {
			t.Errorf("event %d append = %v", i, am.GetAppend())
		}
		text.WriteString(am.GetText())
	}
	if text.String() != "Hello there" {
		t.Fatalf("the text came out as %q", text.String())
	}
}

func TestReasoningDeltasBecomeThoughts(t *testing.T) {
	t.Parallel()
	got := feed(
		t,
		noted{"item/reasoning/summaryTextDelta", `{"itemId":"r1","delta":"think"}`},
		noted{"item/reasoning/textDelta", `{"itemId":"r1","delta":"ing"}`},
		itemNote(t, true, map[string]any{"type": "reasoning", "id": "r1", "summary": []string{"thinking"}}),
	).events()
	var text strings.Builder
	for _, ev := range got {
		if ev.GetThought() == nil || ev.GetId() != "r:r1" {
			t.Fatalf("event = %v", ev)
		}
		text.WriteString(ev.GetThought().GetText())
	}
	if text.String() != "thinking" {
		t.Fatalf("the thought came out as %q", text.String())
	}
}

func TestItemsThatWereNotStreamedAreSentWholeWhenTheyComplete(t *testing.T) {
	t.Parallel()
	got := feed(
		t,
		itemNote(t, false, map[string]any{"type": "agentMessage", "id": "a", "text": "early"}),
		itemNote(t, true, map[string]any{"type": "agentMessage", "id": "a", "text": "whole"}),
		itemNote(t, true, map[string]any{"type": "agentMessage", "id": "b", "text": ""}),
		itemNote(t, false, map[string]any{"type": "reasoning", "id": "r", "summary": []string{"early"}}),
		itemNote(t, true, map[string]any{"type": "reasoning", "id": "r", "summary": []string{"s1", "s2"}, "content": []string{"c1"}}),
		itemNote(t, true, map[string]any{"type": "reasoning", "id": "blank", "summary": []string{" ", ""}}),
	).events()
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	if got[0].GetId() != "m:a" || got[0].GetAgentMessage().GetText() != "whole" || got[0].GetAgentMessage().GetAppend() {
		t.Errorf("message = %v", got[0])
	}
	if got[1].GetId() != "r:r" || got[1].GetThought().GetText() != "s1\ns2\nc1" {
		t.Errorf("thought = %v", got[1])
	}
}

func TestCommandExecutionStartsAndCompletesOneCall(t *testing.T) {
	t.Parallel()
	got := feed(
		t,
		itemNote(t, false, map[string]any{"type": "commandExecution", "id": "c1", "command": "go test ./...", "cwd": "/w", "status": "inProgress"}),
		itemNote(t, true, map[string]any{"type": "commandExecution", "id": "c1", "status": "completed", "aggregatedOutput": "ok\n", "exitCode": 0}),
	).events()
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	st, en := got[0].GetToolCall(), got[1].GetToolCall()
	if got[0].GetId() != "t:c1" || got[1].GetId() != "t:c1" {
		t.Errorf("ids = %q, %q", got[0].GetId(), got[1].GetId())
	}
	if st.GetStatus() != "in_progress" || st.GetTool().GetCategory() != "execute" || st.GetTool().GetNative() != "shell" || st.GetTool().GetTitle() != "go test ./..." {
		t.Errorf("start = %v", st)
	}
	var in map[string]string
	if err := json.Unmarshal([]byte(st.GetTool().GetInputJson()), &in); err != nil || in["command"] != "go test ./..." || in["cwd"] != "/w" {
		t.Errorf("input json = %q (%v)", st.GetTool().GetInputJson(), err)
	}
	if c := st.GetContent(); len(c) != 1 || c[0].GetType() != "terminal" || c[0].GetText() != "$ go test ./..." {
		t.Errorf("start content = %v", c)
	}
	if en.GetStatus() != "completed" || en.GetOutput() != "ok\n" || en.GetExitCode() != 0 || en.GetTool().GetTitle() != "go test ./..." {
		t.Errorf("end = %v", en)
	}
	if c := en.GetContent(); len(c) != 1 || c[0].GetText() != "$ go test ./...\nok\n" {
		t.Errorf("end content = %v (the command comes from the started item)", c)
	}
}

func TestCommandExecutionStatusAndExitCode(t *testing.T) {
	t.Parallel()
	seven := 7
	cases := []struct {
		name   string
		status string
		exit   *int
		want   string
		code   int32
	}{
		{"completed", "completed", nil, "completed", 0},
		{"failed keeps its exit code", "failed", &seven, "failed", 7},
		{"failed without a code is 1", "failed", nil, "failed", 1},
		{"declined is failed", "declined", nil, "failed", 1},
		{"done with an unknown status is completed", "inProgress", nil, "completed", 0},
		{"completed with a non-zero code keeps it", "completed", &seven, "completed", 7},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			it := map[string]any{"type": "commandExecution", "id": "c", "command": "x", "status": c.status}
			if c.exit != nil {
				it["exitCode"] = *c.exit
			}
			got := feed(t, itemNote(t, true, it)).events()
			if len(got) != 1 {
				t.Fatalf("got %v", got)
			}
			if tc := got[0].GetToolCall(); tc.GetStatus() != c.want || tc.GetExitCode() != c.code {
				t.Errorf("status %q exit %d, want %q %d", tc.GetStatus(), tc.GetExitCode(), c.want, c.code)
			}
		})
	}
}

func TestFileChangeShowsItsDiffsAndNamesTheFile(t *testing.T) {
	t.Parallel()
	one := []any{map[string]any{"path": `C:\repo\src\main.go`, "diff": "+x\n", "kind": map[string]any{"type": "update"}}}
	two := append([]any{map[string]any{"path": "/repo/a.go", "diff": "-y\n"}}, one...)
	got := feed(
		t,
		itemNote(t, false, map[string]any{"type": "fileChange", "id": "f1", "changes": one}),
		itemNote(t, true, map[string]any{"type": "fileChange", "id": "f2", "changes": two, "status": "completed"}),
		itemNote(t, true, map[string]any{"type": "fileChange", "id": "f3", "status": "declined"}),
	).events()
	if len(got) != 3 {
		t.Fatalf("got %v", got)
	}
	a, b, c := got[0].GetToolCall(), got[1].GetToolCall(), got[2].GetToolCall()
	if a.GetStatus() != "in_progress" || a.GetTool().GetTitle() != "Edit main.go" || a.GetTool().GetCategory() != "edit" || a.GetTool().GetNative() != "apply_patch" {
		t.Errorf("one file = %v", a)
	}
	if ct := a.GetContent(); len(ct) != 1 || ct[0].GetType() != "diff" || ct[0].GetPath() != `C:\repo\src\main.go` || ct[0].GetDiff() != "+x\n" {
		t.Errorf("one file content = %v", ct)
	}
	if b.GetStatus() != "completed" || b.GetTool().GetTitle() != "Edit 2 files" || len(b.GetContent()) != 2 {
		t.Errorf("two files = %v", b)
	}
	if c.GetStatus() != "failed" || c.GetTool().GetTitle() != "Edit 0 files" {
		t.Errorf("declined = %v", c)
	}
}

func TestMCPToolCallIsTitledByItsServer(t *testing.T) {
	t.Parallel()
	cases := []struct {
		server, tool, title, category, native string
	}{
		{"agent", "post_progress", "Update the checklist", "mcp", "mcp__agent__post_progress"},
		{"agent", "computer_screenshot", "Look at the screen", "computer", "mcp__agent__computer_screenshot"},
		{"coordinator", "list_threads", "Look at the threads", "mcp", "mcp__coordinator__list_threads"},
		{"github", "list_open_issues", "github: list open issues", "mcp", "mcp__github__list_open_issues"},
	}
	for _, c := range cases {
		t.Run(c.server+"/"+c.tool, func(t *testing.T) {
			t.Parallel()
			got := feed(t, itemNote(t, false, map[string]any{"type": "mcpToolCall", "id": "m", "server": c.server, "tool": c.tool, "arguments": map[string]any{"a": 1}})).events()
			if len(got) != 1 {
				t.Fatalf("got %v", got)
			}
			tc := got[0].GetToolCall()
			info := tc.GetTool()
			if info.GetTitle() != c.title || info.GetCategory() != c.category || info.GetNative() != c.native || info.GetInputJson() != `{"a":1}` || tc.GetStatus() != "in_progress" {
				t.Errorf("call = %v", tc)
			}
		})
	}
}

func TestMCPToolCallOutputIsItsTextPartsThenItsError(t *testing.T) {
	t.Parallel()
	got := feed(
		t,
		itemNote(t, true, map[string]any{"type": "mcpToolCall", "id": "ok", "server": "x", "tool": "y", "status": "completed", "result": map[string]any{"content": []any{
			map[string]any{"type": "text", "text": "a"}, map[string]any{"type": "image", "text": "skipped"}, map[string]any{"type": "text", "text": "b"},
		}}}),
		itemNote(t, true, map[string]any{"type": "mcpToolCall", "id": "bad", "server": "x", "tool": "y", "status": "failed", "error": map[string]any{"message": "no such tool"}}),
	).events()
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	if tc := got[0].GetToolCall(); tc.GetOutput() != "ab" || tc.GetStatus() != "completed" || tc.GetTool().GetInputJson() != "" {
		t.Errorf("ok = %v", tc)
	}
	if tc := got[1].GetToolCall(); tc.GetOutput() != "no such tool" || tc.GetStatus() != "failed" {
		t.Errorf("bad = %v", tc)
	}
}

func TestWebSearchIsAFetchCall(t *testing.T) {
	t.Parallel()
	got := feed(t, itemNote(t, true, map[string]any{"type": "webSearch", "id": "w", "query": "go 1.27 release notes"})).events()
	if len(got) != 1 {
		t.Fatalf("got %v", got)
	}
	tc := got[0].GetToolCall()
	if tc.GetTool().GetCategory() != "fetch" || tc.GetTool().GetTitle() != "Search the web for go 1.27 release notes" || tc.GetTool().GetNative() != "web_search" || tc.GetStatus() != "completed" {
		t.Errorf("call = %v", tc)
	}
}

func TestPlanUpdateMapsEachStepState(t *testing.T) {
	t.Parallel()
	got := feed(t, noted{"turn/plan/updated", `{"plan":[{"step":"a","status":"completed"},{"step":"b","status":"inProgress"},{"step":"c","status":"pending"},{"step":"d"}]}`}).events()
	if len(got) != 1 || got[0].GetId() != "plan" {
		t.Fatalf("got %v", got)
	}
	want := [][2]string{{"a", "done"}, {"b", "now"}, {"c", "todo"}, {"d", "todo"}}
	steps := got[0].GetPlan().GetSteps()
	if len(steps) != len(want) {
		t.Fatalf("steps = %v", steps)
	}
	for i, w := range want {
		if steps[i].GetText() != w[0] || steps[i].GetState() != w[1] {
			t.Errorf("step %d = %v, want %v", i, steps[i], w)
		}
	}
}

func TestTurnCompletedEndsTheTurnWithItsReasonAndTokens(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, params, reason string }{
		{"completed", `{"turn":{"status":"completed"}}`, "completed"},
		{"no status", `{}`, "completed"},
		{"interrupted", `{"turn":{"status":"interrupted"}}`, "interrupted"},
		{"failed", `{"turn":{"status":"failed","error":{"message":"boom"}}}`, "error"},
		{"failed without an error", `{"turn":{"status":"failed"}}`, "error"},
		{"usage limit", `{"turn":{"status":"failed","error":{"message":"x","codexErrorInfo":"usageLimitExceeded"}}}`, "limited"},
		{"rate limit", `{"turn":{"status":"failed","error":{"message":"x","codexErrorInfo":{"rateLimitExceeded":{}}}}}`, "limited"},
		{"session budget", `{"turn":{"status":"failed","error":{"codexErrorInfo":"sessionBudgetExceeded"}}}`, "limited"},
		{"limit info on a completed turn is ignored", `{"turn":{"status":"completed","error":{"codexErrorInfo":"usageLimitExceeded"}}}`, "completed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := feed(
				t,
				noted{"turn/started", `{}`},
				noted{"thread/tokenUsage/updated", `{"tokenUsage":{"last":{"inputTokens":10,"cachedInputTokens":4,"outputTokens":3}}}`},
				noted{"thread/tokenUsage/updated", `{"tokenUsage":{"last":{"inputTokens":5,"outputTokens":2}}}`},
				noted{"turn/completed", c.params},
			).events()
			if len(got) != 3 {
				t.Fatalf("got %v", got)
			}
			te := got[1].GetTurnEnd()
			if got[1].GetId() != "turn:1" || te.GetReason() != c.reason || te.GetInputTokens() != 15 || te.GetOutputTokens() != 5 {
				t.Errorf("turn end = %v, want reason %q with 15 in and 5 out", got[1], c.reason)
			}
			if got[2].GetSessionState().GetState() != "idle" {
				t.Errorf("last = %v", got[2])
			}
		})
	}
}

func TestTokensAndTextStartOverWithEachTurn(t *testing.T) {
	t.Parallel()
	got := feed(
		t,
		noted{"turn/started", `{}`},
		noted{"thread/tokenUsage/updated", `{"tokenUsage":{"last":{"inputTokens":10,"outputTokens":3}}}`},
		noted{"item/agentMessage/delta", `{"itemId":"same","delta":"one"}`},
		noted{"turn/completed", `{}`},
		noted{"turn/started", `{}`},
		noted{"item/agentMessage/delta", `{"itemId":"same","delta":"two"}`},
		noted{"turn/completed", `{}`},
	).events()
	var ends, msgs []*pb.StreamEvent
	for _, ev := range got {
		if ev.GetTurnEnd() != nil {
			ends = append(ends, ev)
		}
		if ev.GetAgentMessage() != nil {
			msgs = append(msgs, ev)
		}
	}
	if len(ends) != 2 || ends[1].GetId() != "turn:2" || ends[1].GetTurnEnd().GetInputTokens() != 0 || ends[1].GetTurnEnd().GetOutputTokens() != 0 {
		t.Errorf("turn ends = %v", ends)
	}
	if len(msgs) != 2 || msgs[1].GetAgentMessage().GetText() != "two" || msgs[1].GetAgentMessage().GetAppend() || msgs[1].GetTurn() != "2" {
		t.Errorf("messages = %v", msgs)
	}
}

func TestFailedEndsATurnThatCouldNotStart(t *testing.T) {
	t.Parallel()
	s := &sink{}
	m := newMapper(s.add)
	m.note("turn/started", nil)
	m.failed("turn/start: refused")
	m.end()
	m.end()
	got := s.events()
	if len(got) != 3 || got[1].GetTurnEnd().GetReason() != "error" || got[1].GetId() != "turn:1" || got[2].GetSessionState().GetState() != "idle" {
		t.Fatalf("got %v", got)
	}
}
