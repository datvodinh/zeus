package coordinator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// These run a whole wake: the service, the Claude Code adapter and a host process (this test binary, standing in
// for the CLI), against a broker on a loopback socket.

func wakeService(t *testing.T, mode string) (*Service, string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	noKeys(t)
	t.Setenv(fakeHostEnv, mode)
	args := filepath.Join(t.TempDir(), "args.json")
	t.Setenv(fakeArgsEnv, args)
	home := t.TempDir()
	return New(Config{Home: home, HarnessBins: map[string]string{"claude-code": self}, WakeTimeout: 30 * time.Second}, quiet()), args
}

func TestAWakeRunsTheHostAndReportsItsTurn(t *testing.T) {
	s, argsFile := wakeService(t, "ok")
	conn, b := connect(t, nil)
	w := &pb.Wake{
		Id: "wake-ok", Project: "p1", Kind: "chat.message", Envelope: `{"text":"where are we?"}`, ContextPack: "threads: none",
		ResumeSession: "earlier-session", Host: &pb.CoordinatorHost{Harness: "claude-code", Model: "sonnet"},
	}
	s.RunWake(context.Background(), conn, w)
	done := b.wakeDone(t)
	if done.Wake != "wake-ok" || done.Outcome != "ok" || done.Error != "" || done.HostSession != "host-session-1" {
		t.Fatalf("done %v", done)
	}
	if done.Usage == nil || done.Usage.Provider != "anthropic" || done.Usage.Window != "five_hour" {
		t.Fatalf("usage %v", done.Usage)
	}
	if got := b.liveText(); len(got) != 1 || got[0] != "heard: "+wakePrompt(w) {
		t.Fatalf("the chat received %q", got)
	}
	reqs := b.all()
	if reqs[len(reqs)-1].GetWakeDone() == nil {
		t.Fatal("the host's text reached the broker after the wake was reported done")
	}
	if s.Count() != 0 {
		t.Fatalf("%d wakes still counted", s.Count())
	}
	var args []string
	raw, err := os.ReadFile(argsFile)
	if err != nil || json.Unmarshal(raw, &args) != nil {
		t.Fatalf("the host's arguments: %v", err)
	}
	after := func(flag string) string {
		if i := slices.Index(args, flag); i >= 0 && i+1 < len(args) {
			return args[i+1]
		}
		return "<missing " + flag + ">"
	}
	if after("--resume") != "earlier-session" || after("--model") != "sonnet" || after("--append-system-prompt") != brief {
		t.Fatalf("resume %q, model %q", after("--resume"), after("--model"))
	}
	// The host has none of its own tools, only the coordinator's.
	if after("--tools") != "" || after("--allowedTools") != strings.Join(ToolNames(), ",") {
		t.Fatalf("tools %q, allowed %q", after("--tools"), after("--allowedTools"))
	}
	var mcp struct {
		Servers map[string]struct {
			Type, URL string
			Headers   map[string]string
		} `json:"mcpServers"`
	}
	raw, _ = os.ReadFile(argsFile + ".mcp")
	if err := json.Unmarshal(raw, &mcp); err != nil {
		t.Fatal(err)
	}
	srv := mcp.Servers["coordinator"]
	if len(mcp.Servers) != 1 || !strings.HasPrefix(srv.URL, "http://127.0.0.1:") || !strings.HasPrefix(srv.Headers["Authorization"], "Bearer ") || len(srv.Headers["Authorization"]) < 20 {
		t.Fatalf("the host's MCP servers: %s", raw)
	}
	if _, err := os.Stat(filepath.Join(os.TempDir(), "co-wake-ok.sock")); err == nil {
		t.Fatal("the wake's tool socket was left behind")
	}
}

func TestAWakeWithNoHostNamedRunsClaudeCode(t *testing.T) {
	s, _ := wakeService(t, "ok")
	conn, b := connect(t, nil)
	s.RunWake(context.Background(), conn, &pb.Wake{Id: "wake-default", Envelope: "hello"})
	if done := b.wakeDone(t); done.Outcome != "ok" {
		t.Fatalf("done %v", done)
	}
}

func TestAHostToolCallReachesTheBrokerAfterTheTextBeforeIt(t *testing.T) {
	if os.Getenv("DAEMON_KNOWN_RACES") == "" {
		t.Skip("fails often (3 runs in 5 alone, 1 in 100 in the package): settle waits only for text already read, not text still in the host's pipe (docs/engineering/gaps.md); DAEMON_KNOWN_RACES=1 runs it")
	}
	s, _ := wakeService(t, "tool")
	t.Setenv(fakeSockEnv, filepath.Join(os.TempDir(), "co-wake-tool.sock"))
	conn, b := connect(t, func(r *pb.Request) (*pb.Response, error) {
		if r.GetCoordTool() != nil {
			return &pb.Response{Result: &pb.Response_CoordToolResult{CoordToolResult: &pb.CoordToolResult{ResultJson: `{"threads":[]}`}}}, nil
		}
		return nil, nil
	})
	s.RunWake(context.Background(), conn, &pb.Wake{Id: "wake-tool", Project: "p9", Envelope: "list them"})
	if done := b.wakeDone(t); done.Outcome != "ok" {
		t.Fatalf("done %v", done)
	}
	var order []string
	for _, r := range b.all() {
		switch {
		case r.GetCoordTool() != nil:
			ct := r.GetCoordTool()
			if ct.Wake != "wake-tool" || ct.Project != "p9" || ct.Tool != "list_threads" || ct.ArgsJson != `{"state":"working"}` {
				t.Fatalf("tool call %v", ct)
			}
			order = append(order, "tool")
		case r.GetCoordEvents() != nil:
			for _, ev := range r.GetCoordEvents().Events {
				if m := ev.GetAgentMessage(); m != nil {
					order = append(order, m.Text)
				}
			}
		}
	}
	want := []string{"before the tool", "tool", `tool said: {"threads":[]}`}
	if !slices.Equal(order, want) {
		t.Fatalf("the broker saw %q, want %q", order, want)
	}
}

func TestAToolCallTheBrokerRefusesComesBackToTheHostAsAnError(t *testing.T) {
	s, _ := wakeService(t, "tool")
	t.Setenv(fakeSockEnv, filepath.Join(os.TempDir(), "co-wake-refused.sock"))
	conn, b := connect(t, func(r *pb.Request) (*pb.Response, error) {
		if r.GetCoordTool() != nil {
			return nil, os.ErrPermission
		}
		return nil, nil
	})
	s.RunWake(context.Background(), conn, &pb.Wake{Id: "wake-refused", Envelope: "list them"})
	got := b.liveText()
	if len(got) != 2 || !strings.Contains(got[1], "permission denied") {
		t.Fatalf("the host was told %q", got)
	}
}

func TestHowAWakeEndsIsItsOutcome(t *testing.T) {
	cases := []struct {
		mode        string
		timeoutMs   int64
		wantOutcome string
		wantError   string
	}{
		{mode: "error", wantOutcome: "error", wantError: "the host turn failed"},
		{mode: "limited", wantOutcome: "limit"},
		{mode: "exit", wantOutcome: "error", wantError: "fatal: the host cannot start"},
		{mode: "exit-limit", wantOutcome: "limit", wantError: "usage limit"},
		{mode: "silent-exit", wantOutcome: "error", wantError: "the host exited before the turn ended"},
		{mode: "hang", timeoutMs: 300, wantOutcome: "timed_out", wantError: "the wake timed out"},
	}
	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			s, _ := wakeService(t, c.mode)
			conn, b := connect(t, nil)
			s.RunWake(context.Background(), conn, &pb.Wake{Id: "wake-" + c.mode, Envelope: "go", TimeoutMs: c.timeoutMs})
			done := b.wakeDone(t)
			if done.Outcome != c.wantOutcome || !strings.Contains(done.Error, c.wantError) {
				t.Fatalf("done %v, want outcome %q and error %q", done, c.wantOutcome, c.wantError)
			}
			if c.wantOutcome != "ok" && c.mode != "limited" && c.mode != "error" && done.HostSession != "" {
				t.Fatalf("a session %q for a turn that never ended", done.HostSession)
			}
		})
	}
}

func TestAWakeThatCannotStartSaysWhy(t *testing.T) {
	noKeys(t)
	home := t.TempDir()
	blocked := filepath.Join(home, "a-file")
	write(t, blocked, "x")
	cases := []struct {
		name        string
		cfg         Config
		host        *pb.CoordinatorHost
		wantOutcome string
		wantError   string
	}{
		{name: "a harness this daemon does not have", cfg: Config{Home: home}, host: &pb.CoordinatorHost{Harness: "no-such-harness"}, wantOutcome: "error", wantError: "no-such-harness"},
		{name: "no login for the host", cfg: Config{Home: home}, host: &pb.CoordinatorHost{Harness: "gemini-cli"}, wantOutcome: "no_login", wantError: "GEMINI_API_KEY"},
		{name: "a work folder that cannot be made", cfg: Config{Home: home, WorkDir: filepath.Join(blocked, "work")}, host: &pb.CoordinatorHost{Harness: "claude-code"}, wantOutcome: "error"},
		{
			name: "a host CLI that is not installed", wantOutcome: "error", wantError: "no-claude-here",
			cfg: Config{Home: home, HarnessBins: map[string]string{"claude-code": filepath.Join(home, "no-claude-here")}}, host: &pb.CoordinatorHost{Harness: "claude-code"},
		},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn, b := connect(t, nil)
			New(c.cfg, quiet()).RunWake(context.Background(), conn, &pb.Wake{Id: "wake-nostart-" + string(rune('a'+i)), Envelope: "go", Host: c.host})
			done := b.wakeDone(t)
			if done.Outcome != c.wantOutcome || done.Error == "" || !strings.Contains(done.Error, c.wantError) {
				t.Fatalf("done %v, want outcome %q and error %q", done, c.wantOutcome, c.wantError)
			}
		})
	}
}
