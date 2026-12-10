package acp

import (
	"encoding/json"
	"strings"
	"testing"

	"example.com/app/worker/daemon/harness"
)

func tc(t *testing.T, raw string) toolCall {
	t.Helper()
	var c toolCall
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestApprovalOfNormalizesEachKindOfToolCall(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                string
		call                string
		action, detail, why string
	}{
		{"command", `{"title":"Run","kind":"execute","rawInput":{"command":"rm -rf x","description":"clean"}}`, "shell", "rm -rf x", "clean"},
		{"command under cmd", `{"title":"Run","kind":"execute","rawInput":{"cmd":"make"}}`, "shell", "make", ""},
		{"command with no input", `{"title":"Run the build","kind":"execute"}`, "shell", "Run the build", ""},
		{"edit", `{"title":"Edit","kind":"edit","rawInput":{"filePath":"/w/a.go"}}`, "file_write", "/w/a.go", "Edit"},
		{"edit by file_path", `{"title":"Edit","kind":"edit","rawInput":{"file_path":"/w/b.go"}}`, "file_write", "/w/b.go", "Edit"},
		{"delete by location", `{"title":"Delete","kind":"delete","locations":[{"path":"/w/c.go"},{"path":"/w/d.go"}]}`, "file_write", "/w/c.go", "Delete"},
		{"move with nothing", `{"title":"Move","kind":"move"}`, "file_write", "", "Move"},
		{"read", `{"title":"Read","kind":"read","rawInput":{"path":"/w/e.go"}}`, "file_read", "/w/e.go", "Read"},
		{"search", `{"title":"Search","kind":"search","rawInput":{"pattern":"TODO"}}`, "file_read", "TODO", "Search"},
		{"fetch", `{"title":"Fetch","kind":"fetch","rawInput":{"url":"https://example.com:8443/a/b?q=1"}}`, "network", "example.com:8443", "Fetch"},
		{"fetch a query", `{"title":"Search the web","kind":"fetch","rawInput":{"query":"go 1.27"}}`, "network", "go 1.27", "Search the web"},
		{"fetch a bad url", `{"title":"Fetch","kind":"fetch","rawInput":{"url":"://nope","query":"fallback"}}`, "network", "fallback", "Fetch"},
		{"fetch a path", `{"title":"Fetch","kind":"fetch","rawInput":{"url":"/just/a/path"}}`, "network", "", "Fetch"},
		{"other", `{"title":"Think","kind":"think","rawInput":{"a":1}}`, "capability", `Think {"a":1}`, "Think"},
		{"no kind", `{"title":"Something"}`, "capability", "Something ", "Something"},
		{"input of the wrong type", `{"title":"Run","kind":"execute","rawInput":{"command":["a","b"]}}`, "shell", "Run", ""},
		{"input that is not an object", `{"title":"Read","kind":"read","rawInput":"text"}`, "file_read", "", "Read"},
	}
	for _, c := range cases {
		a := approvalOf(tc(t, c.call))
		if a.GetAction() != c.action || a.GetDetail() != c.detail || a.GetWhy() != c.why {
			t.Errorf("%s: action %q detail %q why %q; want %q %q %q", c.name, a.GetAction(), a.GetDetail(), a.GetWhy(), c.action, c.detail, c.why)
		}
	}
}

func TestHasBuiltinTellsTheHarnesssOwnToolsFromOurs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		tools []string
		want  bool
	}{
		{nil, false},
		{[]string{}, false},
		{[]string{""}, false},
		{[]string{"mcp__agent__post_progress"}, false},
		{[]string{"", "mcp__coordinator__usage"}, false},
		{[]string{"Read"}, true},
		{[]string{"mcp__agent__x", "Bash"}, true},
	}
	for _, c := range cases {
		if got := hasBuiltin(c.tools); got != c.want {
			t.Errorf("hasBuiltin(%q) = %v, want %v", c.tools, got, c.want)
		}
	}
}

func mcpJSON(t *testing.T, m *harness.MCPServer, http bool) string {
	t.Helper()
	b, err := json.Marshal(mcpServers(m, http))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMCPServersGivesOurServerOverHTTPOnlyWhereTheAgentTakesIt(t *testing.T) {
	t.Parallel()
	both := &harness.MCPServer{
		Name: "agent", URL: "http://127.0.0.1:9/mcp", Headers: map[string]string{"X-B": "2", "Authorization": "Bearer t"},
		Command: "/bin/shim", Args: []string{"--stdio"}, Env: map[string]string{"Z": "26", "A": "1"},
	}
	httpForm := `[{"headers":[{"name":"Authorization","value":"Bearer t"},{"name":"X-B","value":"2"}],"name":"agent","type":"http","url":"http://127.0.0.1:9/mcp"}]`
	stdioForm := `[{"args":["--stdio"],"command":"/bin/shim","env":[{"name":"A","value":"1"},{"name":"Z","value":"26"}],"name":"agent"}]`
	cases := []struct {
		name string
		m    *harness.MCPServer
		http bool
		want string
	}{
		{"no server", nil, true, `[]`},
		{"both forms, agent takes http", both, true, httpForm},
		{"both forms, agent does not", both, false, stdioForm},
		{"url only, agent does not take http", &harness.MCPServer{Name: "agent", URL: "http://h/mcp"}, false, `[{"headers":[],"name":"agent","type":"http","url":"http://h/mcp"}]`},
		{"stdio only with nothing set", &harness.MCPServer{Name: "agent", Command: "shim"}, true, `[{"args":[],"command":"shim","env":[],"name":"agent"}]`},
	}
	for _, c := range cases {
		if got := mcpJSON(t, c.m, c.http); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
		if strings.Contains(mcpJSON(t, c.m, c.http), "null") {
			t.Errorf("%s: a null on the wire", c.name)
		}
	}
}

func TestLastLinesKeepsTheTail(t *testing.T) {
	t.Parallel()
	cases := []struct {
		s    string
		n    int
		want string
	}{
		{"", 5, ""}, {"one", 5, "one"}, {"a\nb\nc", 2, "b\nc"}, {"a\nb\nc", 3, "a\nb\nc"}, {"a\nb\n", 1, ""},
	}
	for _, c := range cases {
		if got := lastLines(c.s, c.n); got != c.want {
			t.Errorf("lastLines(%q, %d) = %q, want %q", c.s, c.n, got, c.want)
		}
	}
}

func TestLimitWriterKeepsOnlyItsFirstBytesAndNeverFails(t *testing.T) {
	t.Parallel()
	var sb strings.Builder
	w := &limitWriter{w: &sb, n: 10}
	for _, chunk := range []string{"12345", "6789", "abcdef", "more", ""} {
		n, err := w.Write([]byte(chunk))
		if n != len(chunk) || err != nil {
			t.Errorf("Write(%q) = %d, %v: a full stderr must not stop the agent", chunk, n, err)
		}
	}
	if sb.String() != "123456789a" {
		t.Errorf("kept %q", sb.String())
	}
}

func TestAdapterTakesItsNameAndBinaryFromTheAgent(t *testing.T) {
	t.Parallel()
	a, _, _ := newFake(t, "some-agent")
	if a.Name() != "some-agent" || a.Binary() == "" {
		t.Errorf("name %q, binary %q", a.Name(), a.Binary())
	}
}

func TestATurnThatEndsAfterTheAgentExitedSendsNothingAndDoesNotPanic(t *testing.T) {
	t.Parallel()
	p := &proc{items: make(chan harness.Item, 4)}
	p.m = newMapper(p.emit, "fake")
	p.m.begin()
	p.m.end()
	p.closeItems()
	p.m.finish("completed")
	p.emit(harness.Item{Session: "late"})
	n := 0
	for range p.Items() {
		n++
	}
	if n != 1 {
		t.Errorf("%d items, want only the running state from before the exit", n)
	}
}
