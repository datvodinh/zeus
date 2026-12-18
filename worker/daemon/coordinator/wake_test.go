package coordinator

import (
	"context"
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

func wakeService(t *testing.T, mode string) *Service {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	noKeys(t)
	t.Setenv(fakeHostEnv, mode)
	t.Setenv(fakeArgsEnv, filepath.Join(t.TempDir(), "args.json"))
	home := t.TempDir()
	return New(Config{Home: home, HarnessBins: map[string]string{"claude-code": self}, WakeTimeout: 30 * time.Second}, quiet())
}

func TestAHostToolCallReachesTheBrokerAfterTheTextBeforeIt(t *testing.T) {
	s := wakeService(t, "tool")
	log, book := recording()
	s.log = log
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
	if out := book.String(); strings.Contains(out, "went on before") || strings.Contains(out, "wake ended without a reply") {
		t.Fatalf("the call waited out the bound, or a wake that replied was logged as failed: %s", out)
	}
}

func TestAToolCallTheBrokerRefusesComesBackToTheHostAsAnError(t *testing.T) {
	s := wakeService(t, "tool")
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
			s := wakeService(t, c.mode)
			log, book := recording()
			s.log = log
			conn, b := connect(t, nil)
			s.RunWake(context.Background(), conn, &pb.Wake{Id: "wake-" + c.mode, Envelope: "go", TimeoutMs: c.timeoutMs})
			done := b.wakeDone(t)
			if done.Outcome != c.wantOutcome || !strings.Contains(done.Error, c.wantError) {
				t.Fatalf("done %v, want outcome %q and error %q", done, c.wantOutcome, c.wantError)
			}
			if out := book.String(); !strings.Contains(out, "wake ended without a reply") || !strings.Contains(out, "outcome="+c.wantOutcome) || !strings.Contains(out, c.wantError) {
				t.Fatalf("the daemon's log does not say how the wake ended: %s", out)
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
