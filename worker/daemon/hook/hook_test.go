package hook

import (
	"encoding/json"
	"strings"
	"testing"
)

// The computer tools are ours too: they ask policy when they act (runner.computerAct), for every harness alike.
func TestOursAreTheAgentTools(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"mcp__agent__post_progress":       true,
		"mcp__agent__ask_user":            true,
		"mcp__agent__":                    true,
		"mcp__agent__computer_click":      true,
		"mcp__agent__computer_screenshot": true,
		"mcp__other__post_progress":       false,
		"TodoWrite":                       true,
		"Task":                            true,
		"Agent":                           true,
		"Bash":                            false,
		"todowrite":                       false,
		"":                                false,
	}
	for tool, want := range cases {
		if got := Ours(tool); got != want {
			t.Errorf("Ours(%q) = %v, want %v", tool, got, want)
		}
	}
}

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

func TestInputReadsWhatClaudeCodeSendsAHook(t *testing.T) {
	t.Parallel()
	var in Input
	raw := `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"npm publish"},"tool_use_id":"tu_1","cwd":"/w","extra":true}`
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		t.Fatal(err)
	}
	if in.Event != "PreToolUse" || in.Tool != "Bash" || in.ToolUseID != "tu_1" || in.Cwd != "/w" {
		t.Fatalf("Input = %+v", in)
	}
	if a := Approval("claude-code", in); a.GetAction() != "push" || a.GetDetail() != "npm publish" {
		t.Fatalf("Approval = %v", a)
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

func TestOutputIsTheDecisionClaudeCodeReads(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		allow  bool
		reason string
		want   string
	}{{true, "", "allow"}, {false, `not "now"`, "deny"}} {
		var out struct {
			H struct {
				Event    string `json:"hookEventName"`
				Decision string `json:"permissionDecision"`
				Reason   string `json:"permissionDecisionReason"`
			} `json:"hookSpecificOutput"`
		}
		if err := json.Unmarshal(Output(c.allow, c.reason), &out); err != nil {
			t.Fatal(err)
		}
		if out.H.Event != "PreToolUse" || out.H.Decision != c.want || out.H.Reason != c.reason {
			t.Errorf("Output(%v, %q) = %+v", c.allow, c.reason, out.H)
		}
	}
}

func TestPushesSpotsCommandsThatPublish(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"git push":                               true,
		"git  push":                              false,
		"cd repo && git push --force":            true,
		"gh pr merge 12 --squash":                true,
		"gh release create v1":                   true,
		"npm publish --access public":            true,
		"cargo publish":                          true,
		"git pull":                               false,
		"gh pr view":                             false,
		"echo 'git push'":                        true,
		"":                                       false,
		"GIT PUSH":                               false,
		strings.Repeat("a", 1<<20) + "x":         false,
		strings.Repeat("a ", 1<<10) + "git push": true,
	}
	for cmd, want := range cases {
		if got := Pushes(cmd); got != want {
			t.Errorf("Pushes(%.40q) = %v, want %v", cmd, got, want)
		}
	}
}
