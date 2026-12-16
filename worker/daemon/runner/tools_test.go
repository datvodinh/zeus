package runner

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/shared/common/toolsock"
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

func TestShellQuoteKeepsAPathOneWordForTheShell(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"/opt/daemon":     `'/opt/daemon'`,
		"/my apps/daemon": `'/my apps/daemon'`,
		"it's":            `'it'\''s'`,
		"":                `''`,
		"$(rm -rf /);`x`": "'$(rm -rf /);`x`'",
	} {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %s, want %s", in, got, want)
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

func hookDecision(t *testing.T, res toolsock.Response) (decision, reason string) {
	t.Helper()
	var out struct {
		H struct {
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(res.Hook, &out); err != nil {
		t.Fatalf("hook answer %q: %v", res.Hook, err)
	}
	return out.H.Decision, out.H.Reason
}

func TestAHookCallIsDecidedByTheBrokerExceptForTheAgentsOwnTools(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(req *pb.Request) (*pb.Response, error) {
		ap := req.GetApprovalAsk().GetApproval()
		switch {
		case ap.GetDetail() == "ls":
			return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "allow"}}}, nil
		case ap.GetAction() == "push":
			return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "deny", Reason: "not on Fridays"}}}, nil
		case ap.GetDetail() == "odd":
			return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "maybe"}}}, nil
		}
		return nil, wire.Errf("unavailable", "the inbox is down")
	}}
	d := newRunner(t, b, Config{})
	r := newRun(d, assigned("r1", "claude-code"))
	hook := func(body string) (string, string) {
		return hookDecision(t, r.handleSock(t.Context(), toolsock.Request{Op: "hook", Hook: json.RawMessage(body)}))
	}
	cases := []struct {
		name, body, decision, reason string
	}{
		{"the agent's own tool", `{"tool_name":"mcp__agent__post_progress"}`, "allow", ""},
		{"a command the broker allows", `{"tool_name":"Bash","tool_input":{"command":"ls"}}`, "allow", ""},
		{"a push the broker denies", `{"tool_name":"Bash","tool_input":{"command":"git push"}}`, "deny", "not on Fridays"},
		{"a decision that is not allow", `{"tool_name":"Bash","tool_input":{"command":"odd"}}`, "deny", ""},
		{"the broker fails", `{"tool_name":"Bash","tool_input":{"command":"rm"}}`, "deny", "Could not reach the approval service: unavailable: the inbox is down"},
		{"input that is not JSON", `{"tool_name":`, "deny", "unreadable hook input"},
		{"no input", ``, "deny", "unreadable hook input"},
	}
	for _, c := range cases {
		if dec, why := hook(c.body); dec != c.decision || why != c.reason {
			t.Errorf("%s: %s %q, want %s %q", c.name, dec, why, c.decision, c.reason)
		}
	}
	asked := 0
	for _, req := range b.all() {
		if a := req.GetApprovalAsk(); a != nil {
			asked++
			if a.GetRun() != "r1" || a.GetApproval().GetHarness() != "claude-code" {
				t.Errorf("the broker was asked %v", a)
			}
		}
	}
	if asked != 4 {
		t.Errorf("the broker was asked %d times, want 4: its own tools and unreadable input never reach it", asked)
	}
}

func TestToolCallsOnTheSocketGoToTheBrokerUnderTheRun(t *testing.T) {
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
	res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: "post_progress", Args: json.RawMessage(`{"checklist":[]}`)})
	if res.Error != "" || res.Text != `r7 post_progress {"checklist":[]}` {
		t.Errorf("a tool call answered %+v", res)
	}
	if res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: "broken"}); res.Error != "invalid: no such tool" {
		t.Errorf("a refused tool call answered %+v", res)
	}
	res = r.handleSock(t.Context(), toolsock.Request{Op: "git_credential", Args: json.RawMessage(`{"host":"github.com","run":"someone-else"}`)})
	var cred pb.GitCredential
	if err := json.Unmarshal([]byte(res.Text), &cred); err != nil || cred.Password != "tok-r7-github.com" {
		t.Errorf("git credential answered %+v: the run is this one, whatever the helper says", res)
	}
	if res := r.handleSock(t.Context(), toolsock.Request{Op: "git_credential", Args: json.RawMessage(`{"host":"down.example"}`)}); res.Error == "" || res.Text != "" {
		t.Errorf("a refused credential answered %+v", res)
	}
	if res := r.handleSock(t.Context(), toolsock.Request{Op: "git_credential", Args: json.RawMessage(`not json`)}); res.Error != "" || !strings.Contains(res.Text, "tok-r7-") {
		t.Errorf("an unreadable credential request answered %+v", res)
	}
	for _, op := range []string{"", "exec", "HOOK"} {
		if res := r.handleSock(t.Context(), toolsock.Request{Op: op}); res.Error != "unknown op" {
			t.Errorf("op %q answered %+v", op, res)
		}
	}
}

func TestComputerToolsFailWithoutADesktop(t *testing.T) {
	t.Parallel()
	b := &broker{}
	r := newRun(newRunner(t, b, Config{}), assigned("r1", "claude-code"))
	for _, tool := range []string{"computer_screenshot", "computer_click"} {
		if res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: tool, Args: json.RawMessage(`{"x":1,"intent":"look"}`)}); res.Error != "this computer has no desktops" {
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

func TestTheBuiltInAgentsComputerActionsAskFirst(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(req *pb.Request) (*pb.Response, error) {
		reason := ""
		if req.GetApprovalAsk().GetApproval().GetDetail() == "type: secret" {
			reason = "never type that"
		}
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "deny", Reason: reason}}}, nil
	}}
	r, acted := deskRun(t, b, "computer-use", "")
	if _, err := r.callTool(t.Context(), "computer_type", json.RawMessage(`{"text":"secret"}`)); err == nil || err.Error() != "Denied: never type that" {
		t.Errorf("a denied action = %v", err)
	}
	if _, err := r.callTool(t.Context(), "computer_click", json.RawMessage(`{"x":1,"y":2}`)); err == nil || err.Error() != "Denied: not allowed" {
		t.Errorf("an action denied without a reason = %v", err)
	}
	ap := asked(b)[0]
	if ap.GetAction() != "cu_action" || ap.GetHarness() != "computer-use" {
		t.Errorf("the broker was asked %v", ap)
	}
	if len(acted()) != 0 {
		t.Errorf("denied actions reached the screen: %v", acted())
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

func TestAnApprovalRaisedInAHarnessProtocolIsNamedForTheRun(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(*pb.Request) (*pb.Response, error) {
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "allow", Reason: "fine"}}}, nil
	}}
	r := newRun(newRunner(t, b, Config{}), assigned("r1", "codex"))
	r.cwd = "/work/th_r1"
	cases := []struct {
		in                  *pb.Approval
		action, cwd, detail string
	}{
		{&pb.Approval{Action: "shell", Detail: "ls"}, "shell", "/work/th_r1", "ls"},
		{&pb.Approval{Action: "shell", Detail: "git push origin x", Cwd: "/elsewhere"}, "push", "/elsewhere", "git push origin x"},
		{&pb.Approval{Action: "file_write", Detail: "notes on git push"}, "file_write", "/work/th_r1", "notes on git push"},
	}
	for i, c := range cases {
		ok, why := r.askInProtocol(context.Background(), c.in)
		if !ok || why != "fine" {
			t.Errorf("case %d: %v %q", i, ok, why)
		}
		got := b.all()[i].GetApprovalAsk().GetApproval()
		if got.GetAction() != c.action || got.GetCwd() != c.cwd || got.GetDetail() != c.detail || got.GetHarness() != "codex" {
			t.Errorf("case %d: the broker was asked %v", i, got)
		}
	}
}

func TestDecideHostAsksTheBrokerAboutTheHost(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(req *pb.Request) (*pb.Response, error) {
		d := &pb.ApprovalDecision{Decision: "deny", Reason: "blocked in Settings"}
		if req.GetApprovalAsk().GetApproval().GetDetail() == "api.example.com" {
			d = &pb.ApprovalDecision{Decision: "allow"}
		}
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: d}}, nil
	}}
	r := newRun(newRunner(t, b, Config{}), assigned("r1", "codex"))
	if ok, _ := r.decideHost(t.Context(), "api.example.com"); !ok {
		t.Error("an allowed host was refused")
	}
	if ok, why := r.decideHost(t.Context(), "evil.example"); ok || why != "blocked in Settings" {
		t.Errorf("a blocked host: %v %q", ok, why)
	}
	ap := b.all()[0].GetApprovalAsk().GetApproval()
	if ap.GetAction() != "network" || ap.GetWhy() != "Connect to api.example.com" {
		t.Errorf("the broker was asked %v", ap)
	}
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	if ok, why := r.decideHost(gone, "slow.example"); ok || why != "no answer in the Inbox yet; allow slow.example there and try again" {
		t.Errorf("a host with no answer: %v %q", ok, why)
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
