package runner

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/runenv"
)

func TestLeasedValuesGoToTheRunsFileAndOutOfItsEnvironment(t *testing.T) {
	t.Parallel()
	d := newRunner(t, &broker{}, Config{})
	r := newRun(d, assigned("r-file-1", "claude-code"))
	t.Cleanup(r.dropFile)
	env := map[string]string{"DEPLOY_TOKEN": "tok-in-file-1", "REGION": "eu-west-1"}
	brief, err := r.putFile(env, time.Now().Add(time.Hour).UnixMilli())
	if err != nil {
		t.Fatal(err)
	}
	if len(env) != 1 || env["CONNECTORS_FILE"] != r.envPath() {
		t.Fatalf("the environment keeps %v", env)
	}
	if !strings.Contains(brief, r.envPath()) || !strings.Contains(brief, "DEPLOY_TOKEN, REGION") || strings.Contains(brief, "tok-in-file-1") {
		t.Fatalf("brief %q", brief)
	}
	st, err := os.Stat(r.envPath())
	if err != nil || st.Mode().Perm() != 0o400 {
		t.Fatalf("the file: %v %v", st, err)
	}
	if got, _ := runenv.ReadFile(r.envPath()); got["DEPLOY_TOKEN"] != "tok-in-file-1" {
		t.Fatalf("the file holds %v", got)
	}
	ev := &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "the token is tok-in-file-1"}}}
	r.redactEvent(ev)
	if got := ev.GetAgentMessage().GetText(); got != "the token is [redacted DEPLOY_TOKEN]" {
		t.Fatalf("the transcript keeps %q", got)
	}
	r.dropFile()
	if _, err := os.Stat(r.envPath()); !os.IsNotExist(err) {
		t.Fatalf("the file outlived its drop: %v", err)
	}
}

func TestAFileThatRunsOutIsDeleted(t *testing.T) {
	t.Parallel()
	d := newRunner(t, &broker{}, Config{})
	r := newRun(d, assigned("r-file-2", "claude-code"))
	t.Cleanup(r.dropFile)
	if _, err := r.putFile(map[string]string{"A_KEY": "value-a"}, time.Now().Add(50*time.Millisecond).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(r.envPath()); os.IsNotExist(err) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the file outlived its lease")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestACommandOfARunWithAFileIsWrappedToRedactItsOutput(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(*pb.Request) (*pb.Response, error) {
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "allow"}}}, nil
	}}
	d := newRunner(t, b, Config{Self: "/opt/daemon"})
	r := newRun(d, assigned("r-file-3", "claude-code"))
	t.Cleanup(r.dropFile)
	if _, err := r.putFile(map[string]string{"A_KEY": "value-a"}, 0); err != nil {
		t.Fatal(err)
	}
	res := r.handleSock(t.Context(), toolsock.Request{Op: "hook", Hook: json.RawMessage(`{"tool_name":"Bash","tool_input":{"command":"ls","description":"look"}}`)})
	var out struct {
		H struct {
			Decision string         `json:"permissionDecision"`
			Input    map[string]any `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(res.Hook, &out); err != nil {
		t.Fatal(err)
	}
	if out.H.Decision != "allow" || out.H.Input["command"] != runenv.Wrap("ls", "/opt/daemon", r.envPath()) || out.H.Input["description"] != "look" {
		t.Fatalf("hook answered %s", res.Hook)
	}
}
