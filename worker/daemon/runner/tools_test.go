package runner

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestStepLabelWordsAComputerAction(t *testing.T) {
	t.Parallel()
	cases := []struct {
		action, button, text, keys string
		x, y                       int
		dy                         float64
		want                       string
	}{
		{"screenshot", "", "", "", 0, 0, 0, "Look at the screen"},
		{"click", "", "", "", 10, 20, 0, "Click (10, 20)"},
		{"click", "left", "", "", 1, 2, 0, "Click (1, 2)"},
		{"click", "right", "", "", 1, 2, 0, "Right-click (1, 2)"},
		{"click", "double", "", "", 1, 2, 0, "Double-click (1, 2)"},
		{"type", "", "hello", "", 0, 0, 0, "Type “hello”"},
		{"type", "", strings.Repeat("é", 41), "", 0, 0, 0, "Type “" + strings.Repeat("é", 40) + "…”"},
		{"type", "", strings.Repeat("é", 40), "", 0, 0, 0, "Type “" + strings.Repeat("é", 40) + "”"},
		{"key", "", "", "ctrl+s", 0, 0, 0, "Press ctrl+s"},
		{"scroll", "", "", "", 0, 0, -3, "Scroll up"},
		{"scroll", "", "", "", 0, 0, 3, "Scroll down"},
		{"scroll", "", "", "", 0, 0, 0, "Scroll down"},
		{"drag", "", "", "", 0, 0, 0, "drag"},
	}
	for _, c := range cases {
		if got := stepLabel(c.action, c.button, c.text, c.keys, c.x, c.y, c.dy); got != c.want {
			t.Errorf("stepLabel(%s) = %q, want %q", c.action, got, c.want)
		}
	}
}

func TestRepoOfRemoteIsTheOwnerAndNameOfAnOrigin(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{"https://github.com/acme/web.git", "acme/web"},
		{"https://github.com/acme/web", "acme/web"},
		{"https://user:tok@github.com/acme/web/", "acme/web"},
		{"git@github.com:acme/web.git", "acme/web"},
		{"ssh://git@github.com/acme/web.git", "acme/web"},
		{"https://gitlab.com/group/sub/web.git", "sub/web"},
		{" https://github.com/acme/web.git\n", "acme/web"},
		{"https://github.com/web", ""},
		{"https://github.com", ""},
		{"web", ""},
		{"", ""},
		{"/srv/git/acme/web.git", "acme/web"},
	} {
		if got := repoOfRemote(c[0]); got != c[1] {
			t.Errorf("repoOfRemote(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

func steps(r *run) []*pb.Step {
	var out []*pb.Step
	_, evs := r.spool.Pending(1000)
	for _, ev := range evs {
		if s := ev.GetStep(); s != nil {
			out = append(out, s)
		}
	}
	return out
}

func toolEvent(id, status, title, category string) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{
		Status: status, Tool: &pb.ToolInfo{Title: title, Category: category, Native: "Bash"},
	}}}
}

func TestAFinishedToolCallBecomesOneStep(t *testing.T) {
	t.Parallel()
	r := newRun(&Runner{runs: map[string]*run{}}, assigned("r1", "script"))
	r.toolStep(toolEvent("t1", "in_progress", "List files", "execute"))
	r.toolStep(toolEvent("t1", "completed", "List files", "execute"))
	r.toolStep(toolEvent("t1", "completed", "List files", "execute"))
	r.toolStep(toolEvent("t2", "failed", "Run tests", "execute"))
	r.toolStep(toolEvent("t3", "completed", "", "execute"))
	r.toolStep(toolEvent("t4", "completed", "Click", "computer"))
	r.toolStep(&pb.StreamEvent{Id: "m1", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "hi"}}})
	r.toolStep(toolEvent("", "completed", "No id", "read"))
	r.toolStep(toolEvent("", "completed", "No id again", "read"))
	got := steps(r)
	want := []string{"List files:done", "Run tests:failed", "No id:done", "No id again:done"}
	if len(got) != len(want) {
		t.Fatalf("%d steps, want %d: %v", len(got), len(want), got)
	}
	for i, s := range got {
		if s.GetLabel()+":"+s.GetStatus() != want[i] || s.GetKind() != "tool" || s.GetDetail() != "Bash" || s.GetAtMs() == 0 {
			t.Errorf("step %d = %v, want %s", i, s, want[i])
		}
	}
}

func TestOnlyAnAllowFromTheBrokerIsAYes(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(req *pb.Request) (*pb.Response, error) {
		d := req.GetApprovalAsk().GetApproval().GetDetail()
		if d == "down" {
			return nil, wire.Errf("unavailable", "the inbox is down")
		}
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: d, Reason: "because"}}}, nil
	}}
	r := newRun(newRunner(t, b, Config{}), assigned("r1", "claude-code"))
	for _, c := range []struct {
		says string
		ok   bool
		why  string
	}{
		{"allow", true, "because"},
		{"deny", false, "because"},
		{"maybe", false, "because"},
		{"down", false, "Could not reach the approval service: unavailable: the inbox is down"},
	} {
		if ok, why := r.Allow(t.Context(), &pb.Approval{Action: "shell", Detail: c.says}); ok != c.ok || why != c.why {
			t.Errorf("%s: %v %q, want %v %q", c.says, ok, why, c.ok, c.why)
		}
	}
	for _, req := range b.all() {
		if run := req.GetApprovalAsk().GetRun(); run != "r1" {
			t.Errorf("the broker was asked for run %q", run)
		}
	}
}

func TestToolsAndCredentialsAreAskedForUnderTheRun(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(req *pb.Request) (*pb.Response, error) {
		if g := req.GetGitCredentialGet(); g != nil {
			if g.GetHost() == "down.example" {
				return nil, wire.Errf("unavailable", "no token")
			}
			return &pb.Response{Ok: true, Result: &pb.Response_GitCredential{GitCredential: &pb.GitCredential{Username: "x-access-token", Password: "tok-" + g.GetRun() + "-" + g.GetHost()}}}, nil
		}
		at := req.GetAgentTool()
		if at.GetTool() == "broken" {
			return nil, wire.Errf("invalid", "no such tool")
		}
		return &pb.Response{Ok: true, Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: at.GetRun() + " " + at.GetTool() + " " + at.GetArgsJson()}}}, nil
	}}
	r := newRun(newRunner(t, b, Config{}), assigned("r7", "claude-code"))
	if res := r.Tool(t.Context(), "post_progress", json.RawMessage(`{"checklist":[]}`)); res.Error != "" || res.Text != `r7 post_progress {"checklist":[]}` {
		t.Errorf("a tool call answered %+v", res)
	}
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	if res := r.Tool(gone, "post_progress", json.RawMessage(`{}`)); res.Text != `r7 post_progress {}` {
		t.Errorf("a tool call whose program is gone by now is not done: %+v", res)
	}
	if res := r.Tool(t.Context(), "broken", nil); res.Error != "invalid: no such tool" {
		t.Errorf("a refused tool call answered %+v", res)
	}
	if c, err := r.Credential(t.Context(), &pb.GitCredentialGet{Host: "github.com", Run: "someone-else"}); err != nil || c.Password != "tok-r7-github.com" {
		t.Errorf("git credential answered %v, %v: the run is this one, whatever the helper says", c, err)
	}
	if c, err := r.Credential(t.Context(), &pb.GitCredentialGet{Host: "down.example"}); err == nil || c != nil {
		t.Errorf("a refused credential answered %v, %v", c, err)
	}
}

func TestComputerToolsFailWithoutADesktop(t *testing.T) {
	t.Parallel()
	b := &broker{}
	r := newRun(newRunner(t, b, Config{}), assigned("r1", "claude-code"))
	for _, tool := range []string{"computer_screenshot", "computer_click"} {
		if res := r.Tool(t.Context(), tool, json.RawMessage(`{"x":1,"intent":"look"}`)); res.Error != "this computer has no desktops" {
			t.Errorf("%s answered %+v", tool, res)
		}
	}
	if _, err := r.callTool(t.Context(), "computer_screenshot", nil); err == nil || err.Error() != "this computer has no desktops" {
		t.Errorf("callTool = %v", err)
	}
	if len(b.all()) != 0 || len(steps(r)) != 0 {
		t.Error("a computer tool with no desktop reached the broker or left a step")
	}
}

func TestCallToolReturnsAnAgentToolsTextOrItsError(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(req *pb.Request) (*pb.Response, error) {
		if req.GetAgentTool().GetTool() == "bad" {
			return nil, wire.Errf("invalid", "nope")
		}
		return &pb.Response{Ok: true, Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: `{"ok":true}`}}}, nil
	}}
	r := newRun(newRunner(t, b, Config{}), assigned("r1", "computer-use"))
	res, err := r.callTool(t.Context(), "state_get", json.RawMessage(`{}`))
	if err != nil || res.Text != `{"ok":true}` || res.Image != nil {
		t.Errorf("callTool = %+v, %v", res, err)
	}
	if _, err := r.callTool(t.Context(), "bad", nil); err == nil || err.Error() != "invalid: nope" {
		t.Errorf("callTool of a refused tool = %v", err)
	}
}

func TestPullRequestArgsFillTheBranchAndRepositoryFromTheWorkFolder(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t)
	git(t, repo, "checkout", "-q", "-b", "thread/th_1")
	git(t, repo, "remote", "add", "origin", "git@github.com:acme/web.git")
	r := newRun(&Runner{runs: map[string]*run{}}, assigned("r1", "claude-code"))
	r.cwd = repo
	args := func(raw string) map[string]any {
		var out map[string]any
		if err := json.Unmarshal(r.pullRequestArgs(json.RawMessage(raw)), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	got := args(`{"title":"Fix it"}`)
	if got["head"] != "thread/th_1" || got["repo"] != "acme/web" || got["title"] != "Fix it" {
		t.Errorf("filled args = %v", got)
	}
	got = args(`{"title":"Fix it","head":"mine","repo":"other/repo"}`)
	if got["head"] != "mine" || got["repo"] != "other/repo" {
		t.Errorf("given args were replaced: %v", got)
	}
	if got := args(`not json`); got["head"] != "thread/th_1" || got["repo"] != "acme/web" {
		t.Errorf("unreadable args = %v", got)
	}
	r.cwd = t.TempDir()
	got = args(`{"title":"x"}`)
	if _, has := got["repo"]; has || got["head"] != "" {
		t.Errorf("outside a repository the args = %v", got)
	}
}

func TestAPullRequestWithASecretIsNotOpened(t *testing.T) {
	t.Parallel()
	origin := gitRepo(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.Command("git", "clone", "-q", origin, clone).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v %s", err, out)
	}
	git(t, clone, "checkout", "-q", "-b", "thread/th_1")
	r := newRun(&Runner{runs: map[string]*run{}}, assigned("r1", "codex"))
	r.cwd = clone
	args := json.RawMessage(`{"title":"Survey","base":"main"}`)
	commit := func(name, body string) {
		write(t, filepath.Join(clone, name), body)
		git(t, clone, "add", ".")
		git(t, clone, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", name)
	}
	commit(".zeus/files/notes/survey.md", "# Survey\nThe key lives in the connection \"aws-prod\".\n")
	if why := r.branchSecret(args); why != "" {
		t.Fatalf("a redacted document was refused: %s", why)
	}
	commit(".zeus/files/notes/keys.md", "aws key AKIAIOSFODNN7EXAMPLE\n")
	if why := r.branchSecret(args); !strings.Contains(why, ".zeus/files/notes/keys.md") {
		t.Fatalf("branchSecret = %q, want it to name the file with the secret", why)
	}
}

func TestTheBriefPutsDocumentsInTheRepository(t *testing.T) {
	t.Parallel()
	for _, want := range []string{".zeus/files/", "file_propose", "leave .zeus/ out", "open_pull_request", "Redact secrets", "5 MB"} {
		if !strings.Contains(workerBrief, want) {
			t.Errorf("the brief does not say %q", want)
		}
	}
}
