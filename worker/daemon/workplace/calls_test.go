package workplace

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
)

// A call that is in a journal is done once by the project's side, so it is asked for until there is an answer.
func TestACallFromAJournalIsAskedForUntilThereIsAnAnswer(t *testing.T) {
	t.Parallel()
	away := 2
	b := &linktest.Broker{Answer: func(req *pb.Request) (*pb.Response, error) {
		at := req.GetAgentTool()
		switch {
		case at.GetTool() == "later" && away > 0:
			away--
			return nil, wire.Errf("unavailable", "the project's computer is away")
		case at.GetTool() == "moved":
			return nil, wire.Errf("conflict", "another run has the agent now")
		case at.GetTool() == "wrong":
			return nil, wire.Errf("bad_request", "it has no title")
		case at.GetTool() == "refused":
			return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{Refused: "bad_request: no such thread"}}}, nil
		}
		return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: at.GetCall()}}}, nil
	}}
	p := newPlaces(t, b, Config{}).Open(assigned("r1", "claude-code"), Stream{Settle: func() { t.Error("it waits for more than its own line") }})
	call := func(name string) (string, error) {
		res, err := p.Carry(t.Context(), Call{ID: "r1.p1.c1", Line: 7}, name, json.RawMessage(`{}`))
		return res.Text + res.Error, err
	}
	for name, want := range map[string]string{"later": "r1.p1.c1", "wrong": "bad_request: it has no title", "refused": "bad_request: no such thread"} {
		if got, err := call(name); err != nil || got != want {
			t.Errorf("%s came to %q, %v, want %q", name, got, err, want)
		}
	}
	if _, err := call("moved"); !errors.Is(err, ErrNobody) {
		t.Errorf("another run has the agent, and the call came to %v", err)
	}
	for _, req := range b.All() {
		if at := req.GetAgentTool(); at.GetCall() != "r1.p1.c1" || at.GetLine() != 7 || at.GetRun() != "r1" {
			t.Errorf("it was asked for as %v", at)
		}
	}
	over, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := p.Carry(over, Call{ID: "r1.p1.c2", Line: 9}, "later", nil); !errors.Is(err, context.Canceled) {
		t.Errorf("this daemon ends, and the call has the answer %v", err)
	}
}

// What only this computer does, and nobody can tell afterwards, is not done again by the daemon after the one that began it.
func TestAnOldCallThatCouldHaveBeenDoneIsNotDoneAgain(t *testing.T) {
	t.Parallel()
	b := &linktest.Broker{}
	p := newPlaces(t, b, Config{}).Open(assigned("r1", "claude-code"), (&shown{}).stream())
	for name, again := range map[string]bool{
		"computer_click": false, "computer_type": false, "computer_key": false, "computer_scroll": false, "artifact_publish": false, "artifact_reply": false,
		"computer_screenshot": true, "post_progress": true, "artifact_list": true, "file_propose": true,
	} {
		res, err := p.Carry(t.Context(), Call{ID: "c1", Line: 1, Old: true}, name, json.RawMessage(`{}`))
		if told := strings.HasPrefix(res.Error, "Nobody knows whether this was done"); err != nil || told == again {
			t.Errorf("%s came to %+v, %v", name, res, err)
		}
	}
}

// Property of a place: the daemon after this one goes on in it as if it had made it itself.
func TestAPlaceIsTheSameForTheNextDaemon(t *testing.T) {
	keyless(t)
	t.Setenv("GEMINI_API_KEY", "a-key-of-this-computer")
	a := assigned("r1", "gemini-cli")
	a.Thread.Project = "p1"
	d := newPlaces(t, &linktest.Broker{}, Config{})
	p := inFolder(t, d.Open(a, Stream{}))
	if _, err := p.Program(t.Context(), "", "", ""); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(p.Kept())
	if err != nil {
		t.Fatal(err)
	}
	p.Close()

	k := &Kept{}
	if err := json.Unmarshal(b, k); err != nil {
		t.Fatal(err)
	}
	next := newPlaces(t, &linktest.Broker{}, Config{Dir: d.cfg.Dir, WorkDir: d.cfg.WorkDir}).Open(a, Stream{})
	next.Back(k)
	if next.Cwd() != p.Cwd() || next.Login() != "api_key" || next.files == nil || next.files.dir != p.files.dir {
		t.Errorf("it is in %q on %q with the files %+v", next.Cwd(), next.Login(), next.files)
	}
	file := filepath.Join(next.Cwd(), "notes.txt")
	if err := os.WriteFile(file, []byte("the key is a-key-of-this-computer"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !next.scanner().File(file, "notes.txt") {
		t.Error("a checkpoint would take a file with the key that the agent runs on")
	}
	if *next.Kept() != *k {
		t.Errorf("the daemon after that one gets %+v, want %+v", next.Kept(), k)
	}
}

// The question for a connection has an id, so a daemon that asks it again does not have the person asked twice.
func TestAConnectionIsAskedForUnderOneID(t *testing.T) {
	t.Parallel()
	b := &linktest.Broker{Answer: func(*pb.Request) (*pb.Response, error) {
		return &pb.Response{Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "deny"}}}, nil
	}}
	a := assigned("r1", "claude-code")
	a.Thread.Needs = &pb.Needs{Secrets: []string{"stripe"}}
	d := newPlaces(t, b, Config{})
	for range 2 {
		d.Open(a, Stream{}).ask(t.Context(), "stripe", make(chan struct{}), nil, nil)
	}
	var ids []string
	for _, req := range b.All() {
		ids = append(ids, req.GetApprovalAsk().GetCall())
	}
	if !slices.Equal(ids, []string{"keep:r1:stripe", "keep:r1:stripe"}) {
		t.Errorf("it was asked as %q", ids)
	}
}
