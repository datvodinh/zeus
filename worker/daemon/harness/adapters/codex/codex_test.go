package codex

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/worker/daemon/harness"
)

func TestAdapterNamesTheHarnessAndItsBinary(t *testing.T) {
	t.Parallel()
	if (Adapter{}).Name() != "codex" || (Adapter{}).Binary() != "codex" {
		t.Fatalf("got %q, %q", Adapter{}.Name(), Adapter{}.Binary())
	}
}

func TestHasBuiltinIgnoresMCPToolsAndTheEmptyEntry(t *testing.T) {
	t.Parallel()
	cases := []struct {
		tools []string
		want  bool
	}{
		{nil, false},
		{[]string{}, false},
		{[]string{""}, false},
		{[]string{"mcp__agent__react", ""}, false},
		{[]string{"mcp__agent__react", "Read"}, true},
		{[]string{"shell"}, true},
	}
	for _, c := range cases {
		if got := hasBuiltin(c.tools); got != c.want {
			t.Errorf("hasBuiltin(%q) = %v, want %v", c.tools, got, c.want)
		}
	}
}

func TestConfigNamesOnlyOurMCPServer(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		spec harness.Spec
		want string
	}{
		{"no server", harness.Spec{}, `{"mcp_servers":{}}`},
		{
			"http with headers",
			harness.Spec{MCP: &harness.MCPServer{Name: "agent", URL: "http://127.0.0.1:1/mcp", Headers: map[string]string{"Authorization": "Bearer t"}, Command: "/shim"}},
			`{"mcp_servers":{"agent":{"http_headers":{"Authorization":"Bearer t"},"url":"http://127.0.0.1:1/mcp"}}}`,
		},
		{"http without headers", harness.Spec{MCP: &harness.MCPServer{Name: "agent", URL: "http://h/"}}, `{"mcp_servers":{"agent":{"url":"http://h/"}}}`},
		{
			"stdio",
			harness.Spec{MCP: &harness.MCPServer{Name: "coordinator", Command: "/bin/shim", Args: []string{"a", "b"}, Env: map[string]string{"K": "v"}}},
			`{"mcp_servers":{"coordinator":{"args":["a","b"],"command":"/bin/shim","env":{"K":"v"}}}}`,
		},
		{"stdio without args or env", harness.Spec{MCP: &harness.MCPServer{Name: "agent", Command: "/bin/shim"}}, `{"mcp_servers":{"agent":{"args":[],"command":"/bin/shim"}}}`},
		{"only mcp tools turns web search off", harness.Spec{AllowedTools: []string{"mcp__agent__react"}}, `{"mcp_servers":{},"tools":{"web_search":false}}`},
		{"no tools turns web search off", harness.Spec{AllowedTools: []string{""}}, `{"mcp_servers":{},"tools":{"web_search":false}}`},
		{"a builtin tool keeps web search", harness.Spec{AllowedTools: []string{"shell"}}, `{"mcp_servers":{}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			b, err := json.Marshal(config(c.spec))
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != c.want {
				t.Errorf("config = %s\nwant     %s", b, c.want)
			}
		})
	}
}

func TestAccountIsSignedInWithAnAccountOrWhenNoneIsNeeded(t *testing.T) {
	t.Parallel()
	cases := []struct {
		raw  string
		want bool
	}{
		{`{"account":{"type":"chatgpt"},"requiresOpenaiAuth":true}`, true},
		{`{"account":{"type":"apiKey"},"requiresOpenaiAuth":false}`, true},
		{`{"account":null,"requiresOpenaiAuth":true}`, false},
		{`{"account":null,"requiresOpenaiAuth":false}`, true},
		{`{"requiresOpenaiAuth":true}`, false},
	}
	for _, c := range cases {
		var a account
		if err := json.Unmarshal([]byte(c.raw), &a); err != nil {
			t.Fatal(err)
		}
		if a.signedIn() != c.want {
			t.Errorf("%s: signedIn = %v, want %v", c.raw, a.signedIn(), c.want)
		}
	}
}

func TestLastLinesAndLimitWriterKeepOnlyWhatFits(t *testing.T) {
	t.Parallel()
	if got := lastLines("a\nb\nc", 2); got != "b\nc" {
		t.Errorf("lastLines = %q", got)
	}
	if got := lastLines("a", 5); got != "a" {
		t.Errorf("lastLines = %q", got)
	}
	var sb strings.Builder
	w := &limitWriter{w: &sb, n: 4}
	for _, s := range []string{"abc", "def", "ghi"} {
		if n, err := w.Write([]byte(s)); n != len(s) || err != nil {
			t.Fatalf("Write(%q) = %d, %v", s, n, err)
		}
	}
	if sb.String() != "abcd" {
		t.Errorf("kept %q", sb.String())
	}
}

func TestStartRunsTurnsAgainstTheAppServerAndEndsWhenItExits(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "signed-in")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	if it := next(t, p); it.Session != "thread-new" {
		t.Fatalf("first item = %v, want the thread id", it)
	}
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "running" || ev.GetTurn() != "1" {
		t.Fatalf("want running, got %v", ev)
	}
	if text, reason := turnText(t, p); text != "echo: hello" || reason != "completed" {
		t.Fatalf("turn 1 = %q, %q", text, reason)
	}
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "idle" {
		t.Fatalf("want idle, got %v", ev)
	}
	if err := p.Send(context.Background(), "again"); err != nil {
		t.Fatal(err)
	}
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "running" || ev.GetTurn() != "2" {
		t.Fatalf("want running in turn 2, got %v", ev)
	}
	if text, _ := turnText(t, p); text != "echo: again" {
		t.Fatalf("turn 2 = %q", text)
	}
	if err := p.Send(context.Background(), "quit"); err == nil {
		t.Error("a turn the server exited on was reported as started")
	}
	if err := waitExit(t, p); err != nil {
		t.Fatalf("Wait after a clean exit = %v", err)
	}
}

func TestStartPassesTheSpecToTheAppServer(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "signed-in")
	home := filepath.Join(t.TempDir(), "made", "on", "demand")
	spec.Model, spec.SystemPrompt, spec.HomeDir = "gpt-main", "Be brief.", home
	spec.Env["FAKE_EXTRA"] = "leased"
	spec.MCP = &harness.MCPServer{Name: "agent", URL: "http://127.0.0.1:9/mcp"}
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	turnText(t, p)
	b, err := os.ReadFile(filepath.Join(dir, "started.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"args":["app-server"],"extra":"leased","has_key":false,"home":`+string(mustJSON(t, home))+`}` {
		t.Errorf("the server started with %s", b)
	}
	all := calls(t, dir)
	if len(all) < 2 || all[0].Method != "initialize" || all[1].Method != "initialized" {
		t.Fatalf("the handshake was %v", all)
	}
	start, ok := call(t, dir, "thread/start")
	if !ok {
		t.Fatal("no thread/start")
	}
	var tp struct {
		Cwd      string `json:"cwd"`
		Approval string `json:"approvalPolicy"`
		Sandbox  string `json:"sandbox"`
		Dev      string `json:"developerInstructions"`
		Model    string `json:"model"`
		ThreadID string `json:"threadId"`
		Config   struct {
			Servers map[string]struct {
				URL string `json:"url"`
			} `json:"mcp_servers"`
		} `json:"config"`
	}
	if err := json.Unmarshal(start.Params, &tp); err != nil {
		t.Fatal(err)
	}
	if tp.Cwd != spec.Cwd || tp.Approval != "untrusted" || tp.Sandbox != "danger-full-access" || tp.Dev != "Be brief." || tp.Model != "gpt-main" ||
		tp.ThreadID != "" || tp.Config.Servers["agent"].URL != "http://127.0.0.1:9/mcp" {
		t.Errorf("thread/start params = %s", start.Params)
	}
	turn, _ := call(t, dir, "turn/start")
	var up struct {
		ThreadID string `json:"threadId"`
		Model    string `json:"model"`
		Input    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"input"`
	}
	if err := json.Unmarshal(turn.Params, &up); err != nil {
		t.Fatal(err)
	}
	if up.ThreadID != "thread-new" || up.Model != "gpt-main" || len(up.Input) != 1 || up.Input[0].Type != "text" || up.Input[0].Text != "hello" {
		t.Errorf("turn/start params = %s", turn.Params)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestStartResumesAKnownThreadAndStartsANewOneOtherwise(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, resume, session string
		started               bool
	}{
		{"known", "known", "known", false},
		{"unknown falls back to a new thread", "gone", "thread-new", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			spec, dir := fakeSpec(t, "signed-in")
			spec.Resume = c.resume
			p, err := Adapter{}.Start(context.Background(), spec)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Kill()
			if it := next(t, p); it.Session != c.session {
				t.Fatalf("session = %q, want %q", it.Session, c.session)
			}
			start, ok := call(t, dir, "thread/start")
			if ok != c.started {
				t.Fatalf("thread/start sent = %v, want %v", ok, c.started)
			}
			if ok && strings.Contains(string(start.Params), "threadId") {
				t.Errorf("the new thread still names the old one: %s", start.Params)
			}
		})
	}
}

func TestStartRefusesWhenCodexIsSignedOutOrCannotSay(t *testing.T) {
	t.Parallel()
	t.Run("signed out", func(t *testing.T) {
		t.Parallel()
		spec, dir := fakeSpec(t, "signed-out")
		if _, err := (Adapter{}).Start(context.Background(), spec); !errors.Is(err, ErrSignedOut) {
			t.Fatalf("err = %v", err)
		}
		if _, ok := call(t, dir, "thread/start"); ok {
			t.Error("a thread was started without a sign-in")
		}
	})
	t.Run("account cannot be read", func(t *testing.T) {
		t.Parallel()
		spec, _ := fakeSpec(t, "account-error")
		if _, err := (Adapter{}).Start(context.Background(), spec); err == nil || err.Error() != "account/read: the account could not be read" {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("no thread", func(t *testing.T) {
		t.Parallel()
		spec, _ := fakeSpec(t, "no-thread")
		if _, err := (Adapter{}).Start(context.Background(), spec); err == nil || err.Error() != "thread/start: threads are off" {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("no sign-in needed", func(t *testing.T) {
		t.Parallel()
		spec, _ := fakeSpec(t, "no-auth-needed")
		p, err := Adapter{}.Start(context.Background(), spec)
		if err != nil {
			t.Fatal(err)
		}
		p.Kill()
	})
}

func TestStartReportsWhatTheServerPrintedWhenItExitsDuringTheHandshake(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "no-init")
	if _, err := (Adapter{}).Start(context.Background(), spec); err == nil || err.Error() != "codex: the config is broken" {
		t.Fatalf("err = %v", err)
	}
}

func TestStartRefusesABinaryThatIsNotThere(t *testing.T) {
	t.Parallel()
	_, err := Adapter{}.Start(context.Background(), harness.Spec{Binary: filepath.Join(t.TempDir(), "no-such-codex"), Prompt: "x"})
	if err == nil || !strings.Contains(err.Error(), "start ") || !strings.Contains(err.Error(), "no-such-codex") {
		t.Fatalf("err = %v", err)
	}
}

// Not parallel: it sets the key in this process's environment to show the server does not inherit it.
func TestAnAPIKeySignsInOverTheProtocolAndNeverReachesTheServersEnvironment(t *testing.T) {
	t.Setenv(KeyEnv, "sk-from-the-daemon")
	spec, dir := fakeSpec(t, "signed-out")
	home := t.TempDir()
	spec.HomeDir = home
	spec.Env[KeyEnv] = "sk-leased"
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	turnText(t, p)
	b, err := os.ReadFile(filepath.Join(dir, "started.json"))
	if err != nil || !strings.Contains(string(b), `"has_key":false`) {
		t.Fatalf("the server's environment: %s (%v)", b, err)
	}
	login, ok := call(t, dir, "account/login/start")
	if !ok || string(login.Params) != `{"apiKey":"sk-leased","type":"apiKey"}` {
		t.Fatalf("login = %s", login.Params)
	}
	if _, ok := call(t, dir, "account/read"); ok {
		t.Error("the ChatGPT sign-in was checked although a key was given")
	}
	auth := filepath.Join(home, "auth.json")
	if _, err := os.Stat(auth); err != nil {
		t.Fatalf("the fake did not store its key: %v", err)
	}
	p.Kill()
	_ = waitExit(t, p)
	if _, err := os.Stat(auth); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the stored key outlived the session: %v", err)
	}
}

func TestStartRefusesAKeyTheServerRejects(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "bad-key")
	spec.HomeDir = t.TempDir()
	spec.Env[KeyEnv] = "sk-wrong"
	if _, err := (Adapter{}).Start(context.Background(), spec); err == nil || err.Error() != "account/login/start: that key is not valid" {
		t.Fatalf("err = %v", err)
	}
	if _, ok := call(t, dir, "thread/start"); ok {
		t.Error("a thread was started with a rejected key")
	}
}

func TestWaitReportsAnErrorAfterAKill(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "signed-in")
	spec.Prompt = "hold"
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	p.Kill()
	if err := waitExit(t, p); err == nil {
		t.Fatal("Wait after a kill = nil")
	}
}

func TestAMessageOfSeveralMegabytesArrivesWhole(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "signed-in")
	spec.Prompt = "big"
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	if text, reason := turnText(t, p); len(text) != len("echo: ")+2<<20 || reason != "completed" {
		t.Fatalf("the message is %d bytes, reason %q", len(text), reason)
	}
}
