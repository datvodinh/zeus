package acp

import (
	"encoding/json"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

// toolEvents feeds updates to a fresh mapper and returns the tool calls it put out.
func toolEvents(t *testing.T, updates ...string) []*pb.StreamEvent {
	t.Helper()
	m, s := newTestMapper(t)
	for _, u := range updates {
		m.update(json.RawMessage(u))
	}
	return s.events()
}

func TestAToolCallAndItsUpdateShareOneEventAndMergeTheirFields(t *testing.T) {
	t.Parallel()
	evs := toolEvents(t,
		`{"sessionUpdate":"tool_call","toolCallId":"c1","title":"List files","kind":"execute","status":"pending","rawInput":{"command":"ls -la"}}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"c1","status":"completed","content":[{"type":"content","content":{"type":"text","text":"a.txt\n"}},{"type":"content","content":{"type":"text","text":"b.txt"}}]}`,
	)
	if len(evs) != 2 || evs[0].GetId() != "t:c1" || evs[1].GetId() != "t:c1" {
		t.Fatalf("events = %v", evs)
	}
	first, last := evs[0].GetToolCall(), evs[1].GetToolCall()
	if first.GetStatus() != "in_progress" || first.GetOutput() != "" {
		t.Errorf("first: status %q, output %q", first.GetStatus(), first.GetOutput())
	}
	if c := first.GetContent(); len(c) != 1 || c[0].GetType() != "terminal" || c[0].GetText() != "$ ls -la" {
		t.Errorf("a command with no output yet shows as %v", c)
	}
	if last.GetStatus() != "completed" || last.GetOutput() != "a.txt\nb.txt" || last.GetExitCode() != 0 {
		t.Errorf("last: status %q, output %q, exit %d", last.GetStatus(), last.GetOutput(), last.GetExitCode())
	}
	tool := last.GetTool()
	if tool.GetTitle() != "List files" || tool.GetCategory() != "execute" || tool.GetNative() != "execute" || tool.GetInputJson() != `{"command":"ls -la"}` {
		t.Errorf("the update lost what the call said: %v", tool)
	}
	if c := last.GetContent(); len(c) != 1 || c[0].GetText() != "$ ls -la\na.txt\nb.txt" {
		t.Errorf("terminal content = %v", c)
	}
}

func TestToolStatusAndKindMapToOurOwn(t *testing.T) {
	t.Parallel()
	status := map[string]string{"": "in_progress", "pending": "in_progress", "in_progress": "in_progress", "completed": "completed", "failed": "failed", "weird": "in_progress"}
	for in, want := range status {
		evs := toolEvents(t, `{"sessionUpdate":"tool_call","toolCallId":"c","kind":"read","status":"`+in+`"}`)
		tc := evs[0].GetToolCall()
		if tc.GetStatus() != want {
			t.Errorf("status %q maps to %q, want %q", in, tc.GetStatus(), want)
		}
		wantExit := int32(0)
		if want == "failed" {
			wantExit = 1
		}
		if tc.GetExitCode() != wantExit {
			t.Errorf("status %q has exit code %d, want %d", in, tc.GetExitCode(), wantExit)
		}
	}
	kind := map[string]string{
		"read": "read", "edit": "edit", "delete": "edit", "move": "edit", "search": "search", "execute": "execute", "fetch": "fetch",
		"think": "other", "": "other", "switch_mode": "other",
	}
	for in, want := range kind {
		evs := toolEvents(t, `{"sessionUpdate":"tool_call","toolCallId":"c","kind":"`+in+`"}`)
		if got := evs[0].GetToolCall().GetTool(); got.GetCategory() != want || got.GetNative() != in {
			t.Errorf("kind %q maps to category %q native %q, want %q", in, got.GetCategory(), got.GetNative(), want)
		}
	}
}

func TestCallsToOurAgentToolsShowTheirOwnTitle(t *testing.T) {
	t.Parallel()
	cases := []struct{ title, input, wantTitle, wantNative, wantCategory string }{
		{"mcp__agent__post_progress", `{}`, "Update the checklist", "mcp__agent__post_progress", "mcp"},
		{"agent_report_output", `{"name":"out.csv"}`, "Attach out.csv", "mcp__agent__report_output", "mcp"},
		{"agent.computer_click", `{"x":3,"y":4}`, "Click at 3, 4", "mcp__agent__computer_click", "computer"},
		{"agent_computer_screenshot", ``, "Look at the screen", "mcp__agent__computer_screenshot", "computer"},
		{"github_create_issue", `{}`, "github_create_issue", "other", "other"},
	}
	for _, c := range cases {
		u := map[string]any{"sessionUpdate": "tool_call", "toolCallId": "c", "title": c.title, "kind": "other"}
		if c.input != "" {
			u["rawInput"] = json.RawMessage(c.input)
		}
		b, _ := json.Marshal(u)
		tool := toolEvents(t, string(b))[0].GetToolCall().GetTool()
		if tool.GetTitle() != c.wantTitle || tool.GetNative() != c.wantNative || tool.GetCategory() != c.wantCategory {
			t.Errorf("%s: title %q native %q category %q", c.title, tool.GetTitle(), tool.GetNative(), tool.GetCategory())
		}
	}
}

func TestAnEditShowsItsDiffAndNamesTheFile(t *testing.T) {
	t.Parallel()
	evs := toolEvents(t, `{"sessionUpdate":"tool_call","toolCallId":"e1","title":"Apply patch","kind":"edit","status":"completed","content":[
		{"type":"diff","path":"/w/src/main.go","oldText":"a\n","newText":"b\n"},
		{"type":"diff","path":"/w/src/new.go","oldText":null,"newText":"package x\n"}]}`)
	tc := evs[0].GetToolCall()
	if tc.GetTool().GetTitle() != "Edit main.go" {
		t.Errorf("title = %q, want the first file named", tc.GetTool().GetTitle())
	}
	c := tc.GetContent()
	if len(c) != 2 || c[0].GetType() != "diff" || c[0].GetPath() != "/w/src/main.go" || c[0].GetDiff() != "-a\n+b\n" {
		t.Errorf("first diff = %v", c)
	}
	if c[1].GetPath() != "/w/src/new.go" || c[1].GetDiff() != "+package x\n" {
		t.Errorf("a new file's diff = %v", c[1])
	}
}

func TestAnEditTitleThatNamesTheFileStaysAsItIs(t *testing.T) {
	t.Parallel()
	for _, u := range []string{
		`{"sessionUpdate":"tool_call","toolCallId":"e","title":"Rewrite main.go header","kind":"edit","content":[{"type":"diff","path":"/w/main.go","newText":"x"}]}`,
		`{"sessionUpdate":"tool_call","toolCallId":"e","title":"Rewrite main.go header","kind":"edit","content":[{"type":"diff","path":"","newText":"x"}]}`,
		`{"sessionUpdate":"tool_call","toolCallId":"e","title":"Rewrite main.go header","kind":"delete","content":[{"type":"diff","path":"/w/other.go","newText":"x"}]}`,
	} {
		if got := toolEvents(t, u)[0].GetToolCall().GetTool().GetTitle(); got != "Rewrite main.go header" {
			t.Errorf("title became %q for %s", got, u)
		}
	}
}

func TestOutputFallsBackToTheRawOutputOnlyWithoutContent(t *testing.T) {
	t.Parallel()
	cases := []struct{ update, want string }{
		{`{"sessionUpdate":"tool_call","toolCallId":"c","kind":"read","rawOutput":{"output":"from raw"}}`, "from raw"},
		{`{"sessionUpdate":"tool_call","toolCallId":"c","kind":"read","rawOutput":{"output":"from raw"},"content":[{"type":"content","content":{"type":"text","text":"from content"}}]}`, "from content"},
		{`{"sessionUpdate":"tool_call","toolCallId":"c","kind":"read","rawOutput":null}`, ""},
		{`{"sessionUpdate":"tool_call","toolCallId":"c","kind":"read","rawOutput":"a bare string"}`, ""},
		{`{"sessionUpdate":"tool_call","toolCallId":"c","kind":"read","rawOutput":{"output":17}}`, ""},
		{`{"sessionUpdate":"tool_call","toolCallId":"c","kind":"read","content":[{"type":"content","content":{"type":"image","text":"not text"}}]}`, ""},
	}
	for _, c := range cases {
		if got := toolEvents(t, c.update)[0].GetToolCall().GetOutput(); got != c.want {
			t.Errorf("output = %q, want %q for %s", got, c.want, c.update)
		}
	}
}

func TestOversizedToolTextIsCutToItsLimit(t *testing.T) {
	t.Parallel()
	u, _ := json.Marshal(map[string]any{
		"sessionUpdate": "tool_call", "toolCallId": "big", "kind": "execute", "title": strings.Repeat("t", 500),
		"rawInput": map[string]any{"command": strings.Repeat("c", 20000)},
		"content": []any{
			map[string]any{"type": "content", "content": map[string]any{"type": "text", "text": strings.Repeat("o", 50000)}},
			map[string]any{"type": "diff", "path": "f", "newText": strings.Repeat("line\n", 10000)},
		},
	})
	tc := toolEvents(t, string(u))[0].GetToolCall()
	const mark = len("…")
	if n := len(tc.GetTool().GetTitle()); n != 120+mark {
		t.Errorf("title is %d bytes", n)
	}
	if n := len(tc.GetTool().GetInputJson()); n != 8000+mark {
		t.Errorf("input is %d bytes", n)
	}
	if n := len(tc.GetOutput()); n != 16000+mark {
		t.Errorf("output is %d bytes", n)
	}
	for _, c := range tc.GetContent() {
		if n := len(c.GetDiff()) + len(c.GetText()); n != 16000+mark {
			t.Errorf("%s content is %d bytes", c.GetType(), n)
		}
	}
}

func TestAnExecuteCallWithoutACommandStillShowsATerminal(t *testing.T) {
	t.Parallel()
	for _, in := range []string{`{}`, `{"command":7}`, `[1]`, `"text"`} {
		tc := toolEvents(t, `{"sessionUpdate":"tool_call","toolCallId":"c","kind":"execute","rawInput":`+in+`}`)[0].GetToolCall()
		if c := tc.GetContent(); len(c) != 1 || c[0].GetType() != "terminal" || c[0].GetText() != "$ " {
			t.Errorf("input %s: content = %v", in, c)
		}
	}
}
