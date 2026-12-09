package script

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// needSh skips where there is no POSIX shell to run a script with (Windows without one installed).
func needSh(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh on this machine: the script harness has nothing to run")
	}
}

type result struct {
	session string
	tools   []*pb.ToolCall
	summary string
	reason  string
	order   []string
}

func (r result) last() *pb.ToolCall { return r.tools[len(r.tools)-1] }

// collect reads a run to its end, failing the test when it does not end.
func collect(t *testing.T, p harness.Process) result {
	t.Helper()
	var r result
	deadline := time.After(60 * time.Second)
	for {
		select {
		case it, open := <-p.Items():
			if !open {
				if err := p.Wait(); err != nil {
					t.Errorf("Wait: %v", err)
				}
				return r
			}
			switch {
			case it.Session != "":
				r.session = it.Session
				r.order = append(r.order, "session")
			case it.Event.GetToolCall() != nil:
				r.tools = append(r.tools, it.Event.GetToolCall())
				r.order = append(r.order, "tool:"+it.Event.GetToolCall().GetStatus())
			case it.Event.GetAgentMessage() != nil:
				r.summary = it.Event.GetAgentMessage().GetText()
				r.order = append(r.order, "message")
			case it.Event.GetTurnEnd() != nil:
				r.reason = it.Event.GetTurnEnd().GetReason()
				r.order = append(r.order, "end")
			}
		case <-deadline:
			p.Kill()
			t.Fatal("the script run did not end")
		}
	}
}

func run(t *testing.T, s harness.Spec) result {
	t.Helper()
	needSh(t)
	p, err := Adapter{}.Start(context.Background(), s)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	return collect(t, p)
}

func TestAdapterNamesTheScriptHarness(t *testing.T) {
	t.Parallel()
	if (Adapter{}).Name() != "script" || (Adapter{}).Binary() != "sh" {
		t.Errorf("name %q, binary %q", Adapter{}.Name(), Adapter{}.Binary())
	}
}

func TestAScriptThatSucceedsEndsCompletedWithItsOutput(t *testing.T) {
	t.Parallel()
	r := run(t, harness.Spec{Prompt: "echo one; echo two 1>&2"})
	if !strings.HasPrefix(r.session, "script-") {
		t.Errorf("session = %q", r.session)
	}
	if _, err := strconv.Atoi(strings.TrimPrefix(r.session, "script-")); err != nil {
		t.Errorf("session %q does not end in a process id", r.session)
	}
	if r.order[0] != "session" || r.order[1] != "tool:in_progress" {
		t.Errorf("a run opens with its session and a running tool call: %v", r.order)
	}
	if got := strings.Join(r.order[len(r.order)-3:], ","); got != "tool:completed,message,end" {
		t.Errorf("a run closes with %s", got)
	}
	last := r.last()
	if last.GetExitCode() != 0 || !strings.Contains(last.GetOutput(), "one\n") || !strings.Contains(last.GetOutput(), "two\n") {
		t.Errorf("final tool call: exit %d, output %q", last.GetExitCode(), last.GetOutput())
	}
	if last.GetTool().GetCategory() != "execute" || last.GetTool().GetTitle() != "echo one; echo two 1>&2" || last.GetTool().GetNative() != "script" {
		t.Errorf("tool = %v", last.GetTool())
	}
	if len(last.GetContent()) != 1 || last.GetContent()[0].GetType() != "terminal" || last.GetContent()[0].GetText() != last.GetOutput() {
		t.Errorf("content = %v", last.GetContent())
	}
	if r.summary != "Succeeded" || r.reason != "completed" {
		t.Errorf("summary %q, reason %q", r.summary, r.reason)
	}
}

func TestAScriptThatFailsEndsWithItsExitCodeAndLastLine(t *testing.T) {
	t.Parallel()
	r := run(t, harness.Spec{Prompt: "echo start; echo 'no such table' >&2; exit 3"})
	last := r.last()
	if last.GetStatus() != "failed" || last.GetExitCode() != 3 {
		t.Errorf("status %q, exit %d", last.GetStatus(), last.GetExitCode())
	}
	if r.summary != "Failed · exit 3 · no such table" || r.reason != "error" {
		t.Errorf("summary %q, reason %q", r.summary, r.reason)
	}
}

func TestAScriptPastItsTimeoutIsKilledAndSaysSo(t *testing.T) {
	t.Parallel()
	start := time.Now()
	r := run(t, harness.Spec{Prompt: "echo before; sleep 300", Timeout: 300 * time.Millisecond})
	if time.Since(start) > 30*time.Second {
		t.Errorf("the run took %v", time.Since(start))
	}
	last := r.last()
	if last.GetStatus() != "failed" || last.GetExitCode() != 124 {
		t.Errorf("status %q, exit %d, want failed 124", last.GetStatus(), last.GetExitCode())
	}
	if !strings.HasSuffix(last.GetOutput(), "timed out\n") || !strings.Contains(last.GetOutput(), "before\n") {
		t.Errorf("output = %q", last.GetOutput())
	}
	if r.summary != "Failed · exit 124 · timed out" || r.reason != "error" {
		t.Errorf("summary %q, reason %q", r.summary, r.reason)
	}
}

func TestKillAndInterruptEndARunningScript(t *testing.T) {
	t.Parallel()
	needSh(t)
	for name, stop := range map[string]func(harness.Process){
		"kill":      func(p harness.Process) { p.Kill() },
		"interrupt": func(p harness.Process) { _ = p.Interrupt(context.Background()) },
		"twice":     func(p harness.Process) { p.Kill(); p.Kill() },
	} {
		p, err := Adapter{}.Start(context.Background(), harness.Spec{Prompt: "sleep 300"})
		if err != nil {
			t.Fatal(err)
		}
		stop(p)
		r := collect(t, p)
		if r.last().GetStatus() != "failed" || r.reason != "error" {
			t.Errorf("%s: status %q, reason %q", name, r.last().GetStatus(), r.reason)
		}
	}
}

func TestEndingTheStartContextEndsTheScript(t *testing.T) {
	t.Parallel()
	needSh(t)
	ctx, cancel := context.WithCancel(context.Background())
	p, err := Adapter{}.Start(ctx, harness.Spec{Prompt: "sleep 300"})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if r := collect(t, p); r.reason != "error" {
		t.Errorf("reason = %q", r.reason)
	}
}

func TestAScriptTakesNoMessagesAndIgnoresAModel(t *testing.T) {
	t.Parallel()
	needSh(t)
	p, err := Adapter{}.Start(context.Background(), harness.Spec{Prompt: "true"})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Send(context.Background(), "hello"); err == nil {
		t.Error("Send to a script returned no error")
	}
	if err := p.SetModel(context.Background(), "any"); err != nil {
		t.Errorf("SetModel: %v", err)
	}
	collect(t, p)
}

func TestStartFailsWhenTheShellIsMissing(t *testing.T) {
	t.Parallel()
	p, err := Adapter{}.Start(context.Background(), harness.Spec{Binary: filepath.Join(t.TempDir(), "no-such-shell"), Prompt: "true"})
	if err == nil {
		p.Kill()
		t.Fatal("Start with a missing shell returned no error")
	}
}

func TestAScriptRunsInItsWorkFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "marker.txt"), []byte("here"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := run(t, harness.Spec{Cwd: dir, Prompt: "cat marker.txt"})
	if !strings.Contains(r.last().GetOutput(), "here") {
		t.Errorf("output = %q", r.last().GetOutput())
	}
}

func TestAScriptRunsUnderItsSandboxPrefix(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("env"); err != nil {
		t.Skip("no env command to stand in for the sandbox")
	}
	r := run(t, harness.Spec{Sandbox: []string{"env", "FROM_SANDBOX=yes"}, Prompt: `echo "sandbox=$FROM_SANDBOX"`})
	if !strings.Contains(r.last().GetOutput(), "sandbox=yes") {
		t.Errorf("output = %q", r.last().GetOutput())
	}
}

func TestAScriptGetsItsSecretsButNotTheDaemonsModelKeys(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "daemon-anthropic")
	t.Setenv("OPENAI_API_KEY", "daemon-openai")
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "daemon-token")
	t.Setenv("SCRIPT_TEST_PLAIN", "plain")
	r := run(t, harness.Spec{
		Env:    map[string]string{"DEPLOY_TOKEN": "leased"},
		Prompt: `echo "a=[$ANTHROPIC_API_KEY] o=[$OPENAI_API_KEY] c=[$CLAUDE_CODE_OAUTH_TOKEN] p=[$SCRIPT_TEST_PLAIN] d=[$DEPLOY_TOKEN]"`,
	})
	if got, want := strings.TrimSpace(r.last().GetOutput()), "a=[] o=[] c=[] p=[plain] d=[leased]"; got != want {
		t.Errorf("the script saw %q, want %q", got, want)
	}
}

func TestLongOutputKeepsItsTail(t *testing.T) {
	t.Parallel()
	r := run(t, harness.Spec{Prompt: `i=0; while [ $i -lt 3000 ]; do echo "line $i padding padding padding padding padding"; i=$((i+1)); done; echo THE-END`})
	out := r.last().GetOutput()
	if len(out) > maxOutput+1024 {
		t.Errorf("output is %d bytes, over the %d limit", len(out), maxOutput)
	}
	if !strings.HasSuffix(out, "THE-END\n") {
		t.Errorf("the tail is gone: %q", out[max(0, len(out)-80):])
	}
	if strings.Contains(out, "line 0 ") {
		t.Error("the head was kept over the limit")
	}
	if r.reason != "completed" {
		t.Errorf("reason = %q", r.reason)
	}
}

func TestSummaryNamesTheExitCodeAndTheLastLine(t *testing.T) {
	t.Parallel()
	cases := []struct {
		exit int32
		out  string
		want string
	}{
		{0, "", "Succeeded"},
		{0, "anything\n", "Succeeded"},
		{1, "", "Failed · exit 1 · "},
		{2, "first\nsecond\n", "Failed · exit 2 · second"},
		{2, "first\nsecond\n\n\n", "Failed · exit 2 · second"},
		{127, "sh: nope: not found", "Failed · exit 127 · sh: nope: not found"},
		{-1, "killed\n", "Failed · exit -1 · killed"},
	}
	for _, c := range cases {
		if got := summary(c.exit, c.out); got != c.want {
			t.Errorf("summary(%d, %q) = %q, want %q", c.exit, c.out, got, c.want)
		}
	}
}
