package script

import (
	"context"
	"os/exec"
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
