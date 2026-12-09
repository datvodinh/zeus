package claudecode

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCategoryOfEachToolFamily(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"Read": "read", "NotebookRead": "read",
		"Edit": "edit", "Write": "edit", "MultiEdit": "edit", "NotebookEdit": "edit",
		"Bash": "execute", "BashOutput": "execute", "KillShell": "execute",
		"Grep": "search", "Glob": "search", "LS": "search",
		"WebFetch": "fetch", "WebSearch": "fetch",
		"mcp__agent__computer_click": "computer",
		"mcp__agent__post_progress":  "mcp",
		"mcp__github__list_issues":   "mcp",
		"Task":                       "other",
		"":                           "other",
		"bash":                       "other",
	}
	for name, want := range cases {
		if got := category(name); got != want {
			t.Errorf("category(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestTitleSaysWhatTheCallDoes(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("a", 200)
	cases := []struct {
		tool  string
		input map[string]any
		want  string
	}{
		{"Read", map[string]any{"file_path": "/src/app/main.go"}, "Read main.go"},
		{"Read", map[string]any{"file_path": `C:\src\app\main.go`}, "Read main.go"},
		{"Write", map[string]any{"file_path": "/x/y.txt"}, "Write y.txt"},
		{"Edit", map[string]any{"file_path": "/x/y.txt"}, "Edit y.txt"},
		{"MultiEdit", map[string]any{"file_path": "y.txt"}, "Edit y.txt"},
		{"NotebookEdit", map[string]any{"notebook_path": "/n/a.ipynb"}, "Edit a.ipynb"},
		{"Bash", map[string]any{"command": "make", "description": "Build it"}, "Build it"},
		{"Bash", map[string]any{"command": "make test"}, "make test"},
		{"Bash", map[string]any{"command": long}, long[:80] + "…"},
		{"Grep", map[string]any{"pattern": "TODO"}, "Search for TODO"},
		{"Glob", map[string]any{"pattern": "**/*.go"}, "Find **/*.go"},
		{"WebFetch", map[string]any{"url": "https://example.com/a/b?c=d"}, "Fetch example.com"},
		{"WebFetch", map[string]any{"url": "::not a url"}, "Fetch a page"},
		{"WebFetch", map[string]any{}, "Fetch a page"},
		{"WebSearch", map[string]any{"query": "go generics"}, "Search the web for go generics"},
		{"Task", map[string]any{"description": "find the bug"}, "Run a helper: find the bug"},
		{"Agent", map[string]any{"description": long}, "Run a helper: " + long[:60] + "…"},
		{"mcp__agent__post_progress", nil, "Update the checklist"},
		{"mcp__coordinator__list_threads", nil, "Look at the threads"},
		{"mcp__github__list_open_issues", nil, "github: list open issues"},
		{"mcp__odd", nil, "odd: "},
		{"SomethingNew", nil, "SomethingNew"},
		{"Read", map[string]any{"file_path": 42}, "Read ."},
	}
	for _, c := range cases {
		if got := title(c.tool, c.input); got != c.want {
			t.Errorf("title(%q, %v) = %q, want %q", c.tool, c.input, got, c.want)
		}
	}
}

func TestContentShowsTheDiffOrTheCommand(t *testing.T) {
	t.Parallel()
	edit := contentOf("Edit", map[string]any{"file_path": "/a.go", "old_string": "x := 1\ny := 2\n", "new_string": "x := 3"})
	if len(edit) != 1 || edit[0].GetType() != "diff" || edit[0].GetPath() != "/a.go" || edit[0].GetDiff() != "-x := 1\n-y := 2\n+x := 3\n" {
		t.Errorf("edit = %v", edit)
	}
	write := contentOf("Write", map[string]any{"file_path": "/b.go", "content": "one\ntwo\n"})
	if len(write) != 1 || write[0].GetDiff() != "+one\n+two\n" || write[0].GetPath() != "/b.go" {
		t.Errorf("write = %v", write)
	}
	bash := contentOf("Bash", map[string]any{"command": "ls"})
	if len(bash) != 1 || bash[0].GetType() != "terminal" || bash[0].GetText() != "$ ls" {
		t.Errorf("bash = %v", bash)
	}
	if got := contentOf("Read", map[string]any{"file_path": "/a"}); got != nil {
		t.Errorf("read = %v", got)
	}
}

func TestDiffMarksRemovedThenAddedLines(t *testing.T) {
	t.Parallel()
	cases := []struct{ old, nu, want string }{
		{"", "", ""},
		{"a", "", "-a\n"},
		{"", "b", "+b\n"},
		{"a\n", "b\n", "-a\n+b\n"},
		{"a\n\nb", "c", "-a\n-\n-b\n+c\n"},
		{"\n", "x", "+x\n"},
	}
	for _, c := range cases {
		if got := diff(c.old, c.nu); got != c.want {
			t.Errorf("diff(%q, %q) = %q, want %q", c.old, c.nu, got, c.want)
		}
	}
}

func TestResultTextReadsAStringOrItsTextParts(t *testing.T) {
	t.Parallel()
	cases := []struct{ raw, want string }{
		{`"plain"`, "plain"},
		{`[{"type":"text","text":"a"},{"type":"image","source":{}},{"type":"text","text":"b"},{"type":"other"}]`, "a[image]b"},
		{`[]`, ""},
		{`null`, ""},
		{``, ""},
		{`{"type":"text","text":"an object"}`, ""},
		{`[{"type":"text","text":`, ""},
		{`7`, ""},
	}
	for _, c := range cases {
		if got := resultText(json.RawMessage(c.raw)); got != c.want {
			t.Errorf("resultText(%s) = %q, want %q", c.raw, got, c.want)
		}
	}
}

func TestPlanOfToleratesAnInputWithoutTodos(t *testing.T) {
	t.Parallel()
	for _, in := range []map[string]any{nil, {}, {"todos": "none"}, {"todos": []any{}}} {
		if p := planOf(in); p == nil || len(p.GetSteps()) != 0 {
			t.Errorf("planOf(%v) = %v", in, p)
		}
	}
}

func TestTruncateKeepsShortTextAndMarksACut(t *testing.T) {
	t.Parallel()
	if got := truncate("abc", 3); got != "abc" {
		t.Errorf("at the limit: %q", got)
	}
	if got := truncate("abcd", 3); got != "abc…" {
		t.Errorf("over the limit: %q", got)
	}
	if got := truncate("", 0); got != "" {
		t.Errorf("empty: %q", got)
	}
}
