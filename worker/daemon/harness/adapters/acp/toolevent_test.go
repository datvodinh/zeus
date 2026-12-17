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
