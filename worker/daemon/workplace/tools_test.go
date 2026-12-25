package workplace

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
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

func TestOnlyAnAllowFromTheBrokerIsAYes(t *testing.T) {
	t.Parallel()
	b := &linktest.Broker{Answer: func(req *pb.Request) (*pb.Response, error) {
		d := req.GetApprovalAsk().GetApproval().GetDetail()
		if d == "down" {
			return nil, wire.Errf("unavailable", "the inbox is down")
		}
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: d, Reason: "because"}}}, nil
	}}
	p := newPlaces(t, b, Config{}).Open(assigned("r1", "claude-code"), Stream{})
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
		if ok, why := p.Allow(t.Context(), &pb.Approval{Action: "shell", Detail: c.says}); ok != c.ok || why != c.why {
			t.Errorf("%s: %v %q, want %v %q", c.says, ok, why, c.ok, c.why)
		}
	}
	for _, req := range b.All() {
		if run := req.GetApprovalAsk().GetRun(); run != "r1" {
			t.Errorf("the broker was asked for run %q", run)
		}
	}
}

func TestToolsAndCredentialsAreAskedForUnderTheRun(t *testing.T) {
	t.Parallel()
	b := &linktest.Broker{Answer: func(req *pb.Request) (*pb.Response, error) {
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
	p := newPlaces(t, b, Config{}).Open(assigned("r7", "claude-code"), (&shown{}).stream())
	if res := use(t, p, "post_progress", `{"checklist":[]}`); res.Error != "" || res.Text != `r7 post_progress {"checklist":[]}` {
		t.Errorf("a tool call answered %+v", res)
	}
	if res := use(t, p, "broken", ""); res.Error != "invalid: no such tool" {
		t.Errorf("a refused tool call answered %+v", res)
	}
	if c, err := p.Credential(t.Context(), &pb.GitCredentialGet{Host: "github.com", Run: "someone-else"}); err != nil || c.Password != "tok-r7-github.com" {
		t.Errorf("git credential answered %v, %v: the run is this one, whatever the helper says", c, err)
	}
	if c, err := p.Credential(t.Context(), &pb.GitCredentialGet{Host: "down.example"}); err == nil || c != nil {
		t.Errorf("a refused credential answered %v, %v", c, err)
	}
}

func TestComputerToolsFailWithoutADesktop(t *testing.T) {
	t.Parallel()
	b := &linktest.Broker{}
	thread := &shown{}
	p := newPlaces(t, b, Config{}).Open(assigned("r1", "claude-code"), thread.stream())
	for _, tool := range []string{"computer_screenshot", "computer_click"} {
		if res := use(t, p, tool, `{"x":1,"intent":"look"}`); res.Error != "this computer has no desktops" {
			t.Errorf("%s answered %+v", tool, res)
		}
	}
	if len(b.All()) != 0 || len(thread.take()) != 0 {
		t.Error("a computer tool with no desktop reached the broker or left a step")
	}
}

func TestPullRequestArgsFillTheBranchAndRepositoryFromTheWorkFolder(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t)
	git(t, repo, "checkout", "-q", "-b", "thread/th_1")
	git(t, repo, "remote", "add", "origin", "git@github.com:acme/web.git")
	p := (&Places{}).Open(assigned("r1", "claude-code"), Stream{})
	p.cwd = repo
	args := func(raw string) map[string]any {
		var out map[string]any
		if err := json.Unmarshal(p.pullRequestArgs(json.RawMessage(raw)), &out); err != nil {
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
	p.cwd = t.TempDir()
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
	p := (&Places{}).Open(assigned("r1", "codex"), Stream{})
	p.cwd = clone
	args := json.RawMessage(`{"title":"Survey","base":"main"}`)
	commit := func(name, body string) {
		write(t, filepath.Join(clone, name), body)
		git(t, clone, "add", ".")
		git(t, clone, "commit", "-q", "-m", name)
	}
	commit(".zeus/files/notes/survey.md", "# Survey\nThe key lives in the connection \"aws-prod\".\n")
	if why := p.branchSecret(args); why != "" {
		t.Fatalf("a redacted document was refused: %s", why)
	}
	commit(".zeus/files/notes/keys.md", "aws key AKIAIOSFODNN7EXAMPLE\n")
	if why := p.branchSecret(args); !strings.Contains(why, ".zeus/files/notes/keys.md") {
		t.Fatalf("branchSecret = %q, want it to name the file with the secret", why)
	}
}
