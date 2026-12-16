package claudecode

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"example.com/app/worker/daemon/harness"
)

func TestAdapterNamesTheHarnessAndItsBinary(t *testing.T) {
	t.Parallel()
	if (Adapter{}).Name() != "claude-code" || (Adapter{}).Binary() != "claude" {
		t.Fatalf("got %q, %q", Adapter{}.Name(), Adapter{}.Binary())
	}
}

func TestSplitToolsSeparatesBuiltinFromMCPAndDropsTheEmptyEntry(t *testing.T) {
	t.Parallel()
	builtin, mcp := splitTools([]string{"Read", "", "mcp__agent__react", "Bash", "mcp__x__y"})
	if !slices.Equal(builtin, []string{"Read", "Bash"}) || !slices.Equal(mcp, []string{"mcp__agent__react", "mcp__x__y"}) {
		t.Fatalf("builtin %v, mcp %v", builtin, mcp)
	}
	builtin, mcp = splitTools([]string{""})
	if len(builtin) != 0 || len(mcp) != 0 {
		t.Fatalf("builtin %v, mcp %v", builtin, mcp)
	}
}

func TestShellJoinQuotesEveryArgumentForASingleShellWord(t *testing.T) {
	t.Parallel()
	cases := []struct {
		args []string
		want string
	}{
		{nil, ""},
		{[]string{"/bin/hook"}, `'/bin/hook'`},
		{[]string{"/bin/my hook", "--token", "a$b"}, `'/bin/my hook' '--token' 'a$b'`},
		{[]string{"it's"}, `'it'\''s'`},
		{[]string{""}, `''`},
	}
	for _, c := range cases {
		if got := shellJoin(c.args); got != c.want {
			t.Errorf("shellJoin(%q) = %s, want %s", c.args, got, c.want)
		}
	}
}

func TestLastLinesKeepsTheTail(t *testing.T) {
	t.Parallel()
	if got := lastLines("a\nb\nc", 2); got != "b\nc" {
		t.Errorf("got %q", got)
	}
	if got := lastLines("a\nb", 5); got != "a\nb" {
		t.Errorf("got %q", got)
	}
	if got := lastLines("", 5); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestLimitWriterKeepsTheFirstBytesAndAcceptsTheRest(t *testing.T) {
	t.Parallel()
	var sb strings.Builder
	w := &limitWriter{w: &sb, n: 5}
	for _, s := range []string{"abc", "defg", "hij"} {
		n, err := w.Write([]byte(s))
		if n != len(s) || err != nil {
			t.Fatalf("Write(%q) = %d, %v", s, n, err)
		}
	}
	if sb.String() != "abcde" {
		t.Fatalf("kept %q", sb.String())
	}
}

func TestWriteJSONWritesAPrivateFileAndRefusesWhatCannotBeEncoded(t *testing.T) {
	t.Parallel()
	f := filepath.Join(t.TempDir(), "a.json")
	if err := writeJSON(f, map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(f)
	if err != nil || string(b) != `{"a":1}` {
		t.Fatalf("file = %q, %v", b, err)
	}
	if err := writeJSON(f, make(chan int)); err == nil {
		t.Error("a channel was encoded")
	}
	if err := writeJSON(filepath.Join(t.TempDir(), "missing", "a.json"), 1); err == nil {
		t.Error("a file in a missing folder was written")
	}
}

func TestStartRunsTurnsAgainstTheCLIAndEndsWhenItExits(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "turns")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	if it := next(t, p); it.Session != "fake-session" {
		t.Fatalf("first item = %v, want the session", it)
	}
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "running" || ev.GetTurn() != "1" {
		t.Fatalf("want running, got %v", ev)
	}
	if ev := next(t, p).Event; ev.GetAgentMessage().GetText() != "echo: hello" {
		t.Fatalf("want the echo of the first prompt, got %v", ev)
	}
	if ev := next(t, p).Event; ev.GetTurnEnd().GetReason() != "completed" || ev.GetTurnEnd().GetInputTokens() != 3 || ev.GetTurnEnd().GetOutputTokens() != 4 {
		t.Fatalf("want the turn end, got %v", ev)
	}
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "idle" {
		t.Fatalf("want idle, got %v", ev)
	}
	if err := p.Send(context.Background(), "again"); err != nil {
		t.Fatal(err)
	}
	next(t, p)
	next(t, p)
	if ev := next(t, p).Event; ev.GetAgentMessage().GetText() != "echo: again" || ev.GetTurn() != "2" {
		t.Fatalf("want the echo of the second message in turn 2, got %v", ev)
	}
	if err := p.Send(context.Background(), "quit"); err != nil {
		t.Fatal(err)
	}
	if err := waitExit(t, p); err != nil {
		t.Fatalf("Wait after a clean exit = %v", err)
	}
}

func TestSetModelAndInterruptReachTheCLIAsControlRequests(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "turns")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	for range 5 {
		next(t, p)
	}
	if err := p.SetModel(context.Background(), "opus"); err != nil {
		t.Fatal(err)
	}
	if raw := next(t, p).Event.GetOther().GetRawJson(); raw != `{"model":"opus","subtype":"set_model","type":"fake_saw"}` {
		t.Fatalf("the CLI saw %s", raw)
	}
	if err := p.Interrupt(context.Background()); err != nil {
		t.Fatal(err)
	}
	if raw := next(t, p).Event.GetOther().GetRawJson(); raw != `{"model":"","subtype":"interrupt","type":"fake_saw"}` {
		t.Fatalf("the CLI saw %s", raw)
	}
}

func TestStartPassesTheSpecToTheCLI(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "turns")
	home := t.TempDir()
	spec.Model, spec.Resume, spec.SystemPrompt, spec.HomeDir = "sonnet", "sess-9", "Be brief.", home
	spec.Env["FAKE_EXTRA"] = "leased"
	spec.MCP = &harness.MCPServer{Name: "agent", Command: "/bin/agent", Args: []string{"serve"}}
	spec.HookCommand = []string{"/bin/the hook", "ask"}
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	next(t, p)
	st := readStarted(t, dir)
	for flag, want := range map[string]string{
		"--model": "sonnet", "--resume": "sess-9", "--append-system-prompt": "Be brief.", "--disallowedTools": "AskUserQuestion,Artifact,ArtifactComments,ArtifactData,ArtifactCheck",
		"--input-format": "stream-json", "--output-format": "stream-json", "--permission-mode": "bypassPermissions",
		"--setting-sources": "project,local",
	} {
		if got := argAfter(st.Args, flag); got != want {
			t.Errorf("%s = %q, want %q (args %q)", flag, got, want, st.Args)
		}
	}
	for _, flag := range []string{"-p", "--verbose", "--include-partial-messages", "--strict-mcp-config"} {
		if !slices.Contains(st.Args, flag) {
			t.Errorf("%s is missing from %q", flag, st.Args)
		}
	}
	if slices.Contains(st.Args, "--tools") || slices.Contains(st.Args, "--allowedTools") {
		t.Errorf("tools were limited without AllowedTools: %q", st.Args)
	}
	if st.Home != home || st.Extra != "leased" {
		t.Errorf("home %q, extra %q", st.Home, st.Extra)
	}
	wantCwd, _ := filepath.EvalSymlinks(spec.Cwd)
	if gotCwd, _ := filepath.EvalSymlinks(st.Cwd); gotCwd != wantCwd {
		t.Errorf("cwd = %q, want %q", gotCwd, wantCwd)
	}
	if st.MCP != `{"mcpServers":{"agent":{"args":["serve"],"command":"/bin/agent","type":"stdio"}}}` {
		t.Errorf("mcp config = %s", st.MCP)
	}
	var settings struct {
		Hooks struct {
			PreToolUse []struct {
				Matcher string `json:"matcher"`
				Hooks   []struct {
					Type    string `json:"type"`
					Command string `json:"command"`
				} `json:"hooks"`
			}
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(st.Settings), &settings); err != nil {
		t.Fatalf("settings %q: %v", st.Settings, err)
	}
	pre := settings.Hooks.PreToolUse
	if len(pre) != 1 || pre[0].Matcher != "*" || len(pre[0].Hooks) != 1 || pre[0].Hooks[0].Type != "command" || pre[0].Hooks[0].Command != `'/bin/the hook' 'ask'` {
		t.Errorf("settings = %s", st.Settings)
	}
}

func TestStartLimitsToolsOnlyWhenTheSpecListsThem(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		allowed     []string
		tools       string
		allowedFlag string
	}{
		{"builtin and mcp", []string{"Read", "Grep", "mcp__agent__react"}, "Read,Grep", "mcp__agent__react"},
		{"none", []string{""}, "", ""},
		{"empty list", []string{}, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			spec, dir := fakeSpec(t, "turns")
			spec.AllowedTools = c.allowed
			p, err := Adapter{}.Start(context.Background(), spec)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Kill()
			next(t, p)
			st := readStarted(t, dir)
			if !slices.Contains(st.Args, "--tools") || argAfter(st.Args, "--tools") != c.tools {
				t.Errorf("--tools = %q, want %q (args %q)", argAfter(st.Args, "--tools"), c.tools, st.Args)
			}
			if got := argAfter(st.Args, "--allowedTools"); got != c.allowedFlag {
				t.Errorf("--allowedTools = %q, want %q", got, c.allowedFlag)
			}
			if slices.Contains(st.Args, "--disallowedTools") {
				t.Errorf("AskUserQuestion was disallowed on top of a tool list: %q", st.Args)
			}
			if slices.Contains(st.Args, "--settings") {
				t.Errorf("a settings file was passed without a hook: %q", st.Args)
			}
			if st.MCP != `{"mcpServers":{}}` {
				t.Errorf("mcp config = %s", st.MCP)
			}
		})
	}
}

func TestStartRunsTheCLIUnderTheSandboxPrefix(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "turns")
	spec.Sandbox, spec.Binary = []string{spec.Binary, "--wrap"}, "claude-inside"
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	next(t, p)
	if st := readStarted(t, dir); len(st.Args) < 3 || st.Args[0] != "--wrap" || st.Args[1] != "claude-inside" || st.Args[2] != "-p" {
		t.Fatalf("args = %q", st.Args)
	}
}

func TestTheSessionFilesAreRemovedWhenTheCLIExits(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "turns")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	next(t, p)
	mcpFile := argAfter(readStarted(t, dir).Args, "--mcp-config")
	if _, err := os.Stat(mcpFile); err != nil {
		t.Fatalf("the mcp config is not there while the CLI runs: %v", err)
	}
	p.Kill()
	if err := waitExit(t, p); err == nil {
		t.Error("Wait after a kill = nil")
	}
	if _, err := os.Stat(filepath.Dir(mcpFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the session folder is still there: %v", err)
	}
}

func TestWaitReportsTheLastLinesTheCLIPrintedWhenItFails(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "crash")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	err = waitExit(t, p)
	if err == nil || err.Error() != "line 4\nline 5\nline 6\nline 7\nline 8" {
		t.Fatalf("Wait = %v", err)
	}
}

func TestWaitReportsTheExitStatusWhenTheCLIPrintedNothing(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "silent-crash")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	var exit interface{ ExitCode() int }
	if err := waitExit(t, p); !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Fatalf("Wait = %v", err)
	}
}

func TestStartRefusesABinaryThatIsNotThere(t *testing.T) {
	t.Parallel()
	_, err := Adapter{}.Start(context.Background(), harness.Spec{Binary: filepath.Join(t.TempDir(), "no-such-claude"), Prompt: "x"})
	if err == nil || !strings.Contains(err.Error(), "start ") || !strings.Contains(err.Error(), "no-such-claude") {
		t.Fatalf("err = %v", err)
	}
}

func TestALineOfSeveralMegabytesArrivesWhole(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "big")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	next(t, p)
	next(t, p)
	if n := len(next(t, p).Event.GetAgentMessage().GetText()); n != len("echo: ")+2<<20 {
		t.Fatalf("the message is %d bytes", n)
	}
}

func TestArtifactToolsAreOff(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "turns")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	next(t, p)
	off := strings.Split(argAfter(readStarted(t, dir).Args, "--disallowedTools"), ",")
	for _, tool := range []string{"Artifact", "ArtifactComments", "ArtifactData", "ArtifactCheck"} {
		if !slices.Contains(off, tool) {
			t.Errorf("%s is not disallowed: %q", tool, off)
		}
	}
	if b, _ := splitTools([]string{"Bash", "Artifact", "ArtifactData", "mcp__agent__artifact_publish"}); slices.Contains(b, "Artifact") || slices.Contains(b, "ArtifactData") {
		t.Errorf("a tool list turned Claude Code's own artifact tools on: %q", b)
	}
}
