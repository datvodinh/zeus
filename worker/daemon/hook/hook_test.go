package hook

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestApprovalNamesTheActionAndItsDetailForEachTool(t *testing.T) {
	t.Parallel()
	cases := []struct {
		tool                string
		in                  map[string]any
		action, detail, why string
	}{
		{"Bash", map[string]any{"command": "ls -la", "description": "list"}, "shell", "ls -la", "list"},
		{"Bash", map[string]any{"command": "cd x && git push origin main"}, "push", "cd x && git push origin main", ""},
		{"Bash", map[string]any{"command": 42}, "shell", "", ""},
		{"Bash", nil, "shell", "", ""},
		{"Write", map[string]any{"file_path": "/w/a.go"}, "file_write", "/w/a.go", ""},
		{"Edit", map[string]any{"file_path": "/w/b.go"}, "file_write", "/w/b.go", ""},
		{"MultiEdit", map[string]any{"file_path": "/w/c.go"}, "file_write", "/w/c.go", ""},
		{"NotebookEdit", map[string]any{"notebook_path": "/w/n.ipynb", "file_path": "ignored"}, "file_write", "/w/n.ipynb", ""},
		{"Read", map[string]any{"file_path": "/w/a.go"}, "file_read", "/w/a.go", ""},
		{"Grep", map[string]any{"pattern": "TODO"}, "file_read", "TODO", ""},
		{"Glob", map[string]any{"path": "/w", "pattern": "*.go"}, "file_read", "/w*.go", ""},
		{"LS", map[string]any{"path": "/w"}, "file_read", "/w", ""},
		{"NotebookRead", map[string]any{}, "file_read", "", ""},
		{"WebFetch", map[string]any{"url": "https://example.com:8443/a?b=c"}, "network", "example.com:8443", ""},
		{"WebFetch", map[string]any{"url": "not a url"}, "network", "", ""},
		{"WebFetch", map[string]any{"url": "http://[::1"}, "network", "", ""},
		{"WebSearch", map[string]any{"query": "go generics"}, "network", "search: go generics", ""},
		{"mcp__agent__computer_click", map[string]any{"x": 1, "why": "open the menu"}, "cu_action", "click", "open the menu"},
		{"mcp__agent__computer_type", map[string]any{"text": "hello"}, "cu_action", "type: hello", ""},
		{"mcp__agent__computer_key", map[string]any{"keys": "ctrl+s"}, "cu_action", "key: ctrl+s", ""},
		{"mcp__github__create_issue", map[string]any{"title": "x"}, "capability", `mcp__github__create_issue {"title":"x"}`, ""},
		{"Unknown", nil, "capability", "Unknown null", ""},
		{"", nil, "capability", " null", ""},
	}
	for _, c := range cases {
		a := Approval("claude-code", Input{Tool: c.tool, ToolInput: c.in, Cwd: "/w"})
		if a.GetAction() != c.action || a.GetDetail() != c.detail || a.GetWhy() != c.why {
			t.Errorf("%s %v: action %q detail %q why %q, want %q %q %q", c.tool, c.in, a.GetAction(), a.GetDetail(), a.GetWhy(), c.action, c.detail, c.why)
		}
		if a.GetHarness() != "claude-code" || a.GetCwd() != "/w" {
			t.Errorf("%s: harness %q cwd %q", c.tool, a.GetHarness(), a.GetCwd())
		}
	}
}

func TestInputRefusesWhatIsNotAHookCall(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{``, `{`, `{"tool_name":"Bash","tool_input":`, `{"tool_input":"ls"}`, `{"tool_name":7}`, `[]`, strings.Repeat("[", 1<<20)} {
		var in Input
		if err := json.Unmarshal([]byte(raw), &in); err == nil {
			t.Errorf("%.40q was read as a hook call: %+v", raw, in)
		}
	}
}
