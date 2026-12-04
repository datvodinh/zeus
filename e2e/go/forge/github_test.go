package forge

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A worker pushes a branch and opens a pull request without ever holding a GitHub token: git asks the daemon, the
// daemon asks the broker, and the broker mints an hour-long App token for the task's repository only. Pushing a branch
// and opening the pull request need no card; a repository outside the task gets no credential.
func TestGitHubPushAndPullRequest(t *testing.T) {
	gh := codehost.Start(t, "acme", "web", "billing")
	commit := `git checkout -q -b fix-total && echo fixed > total.txt && git add total.txt && git -c user.name=agent -c user.email=agent@example.com commit -q -m "Fix the total"`
	worker := fmt.Sprintf(`{"rules":[
 {"match":["start: fix"],"steps":[
   {"tool":"Bash","input":{"command":%q,"description":"Commit the fix"}},
   {"tool":"Bash","input":{"command":"env | grep -c -E '^(GH_TOKEN|GITHUB_TOKEN)=' ; git push -q origin fix-total 2>&1 && echo pushed","description":"Push the branch"}},
   {"mcp":"open_pull_request","args":{"title":"Fix the total","body":"Rounds once, at the end."}},
   {"tool":"Bash","input":{"command":"git push -q %s/acme/billing.git fix-total 2>&1; echo exit=$?","description":"Push to another repository"}},
   {"text":"opened"}]}
]}`, commit, gh.Web())

	b := stack.StartBroker(t, stack.Options{Env: gh.Env()})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repos: []string{"acme/web"}}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(kit.CoordRepo)
	checkout := gh.Checkout("acme/web")
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": checkout}})

	th := kit.StartThread(t, app, pr.Id, "start: fix")
	// 1. The branch push, the pull request and a push to a repository outside the task all run without a card.
	kit.WaitFinished(t, app, th.Id, 1)
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == th.Id {
			t.Fatalf("asked: %+v", a.Approval)
		}
	}

	if tc := toolsBy(app, th.Id, "Bash"); len(tc) != 3 || !strings.HasPrefix(tc[1].Output, "0\n") || !strings.Contains(tc[1].Output, "pushed") {
		t.Fatalf("push output %+v", tc)
	} else if !strings.Contains(tc[2].Output, "exit=128") {
		t.Fatalf("push outside the task: %q", tc[2].Output)
	}
	if got := strings.TrimSpace(kit.GitOut(t, filepath.Join(gh.Root, "acme", "web.git"), "log", "-1", "--format=%s", "fix-total")); got != "Fix the total" {
		t.Fatalf("remote branch has %q", got)
	}
	gh.Mu.Lock()
	asks, pulls, pushes, refused := slices.Clone(gh.TokenAsks), slices.Clone(gh.Opened), slices.Clone(gh.Pushes), slices.Clone(gh.Refused)
	gh.Mu.Unlock()
	for _, a := range asks {
		if !slices.Equal(a, []string{"acme/web"}) {
			t.Fatalf("a token reached past the task's repository: %v", asks)
		}
	}
	if len(pushes) != 1 || !strings.HasPrefix(pushes[0], "acme/web ghs_") || !slices.Contains(refused, "acme/billing") {
		t.Fatalf("pushes %v refused %v", pushes, refused)
	}
	if len(pulls) != 1 || pulls[0]["head"] != "fix-total" || pulls[0]["base"] != "main" || pulls[0]["title"] != "Fix the total" || pulls[0]["repo"] != "acme/web" {
		t.Fatalf("pull requests %v", pulls)
	}
	// The agent got the link back, and the thread shows the pull request as an output.
	res := kit.Calls(box.Calls(), "mcp")
	var opened map[string]any
	for _, c := range res {
		if c["tool"] == "open_pull_request" {
			_ = json.Unmarshal([]byte(c["result"].(string)), &opened)
		}
	}
	if opened["ok"] != true || !strings.HasSuffix(fmt.Sprint(opened["url"]), "/acme/web/pull/1") {
		t.Fatalf("tool result %v", opened)
	}
	var out *pb.Output
	for _, ev := range app.Events("thread:" + th.Id) {
		if o := ev.GetOutputAdded(); o != nil && o.Output.Kind == "pr" {
			out = o.Output
		}
	}
	if out == nil || out.Name != "#1 Fix the total" || out.Url != fmt.Sprint(opened["url"]) {
		t.Fatalf("output %+v", out)
	}
}

func toolsBy(app *stack.App, thread, native string) []*pb.ToolCall {
	byID := map[string]*pb.ToolCall{}
	var order []string
	for _, ev := range app.Events("thread:" + thread) {
		if tc := ev.GetToolCall(); tc != nil && tc.Tool.GetNative() == native {
			if _, ok := byID[ev.Id]; !ok {
				order = append(order, ev.Id)
			}
			byID[ev.Id] = tc
		}
	}
	out := make([]*pb.ToolCall, 0, len(order))
	for _, id := range order {
		out = append(out, byID[id])
	}
	return out
}

// Without a GitHub App the broker still opens pull requests with the workspace's own GitHub connection, and that
// token never reaches the computer: git gets no credential at all.
func TestPullRequestWithTheWorkspaceToken(t *testing.T) {
	gh := codehost.Start(t, "acme", "web")
	gh.Tokens["gho_workspace0001"] = []string{"acme/web"}
	worker := `{"rules":[
 {"match":["start: fix"],"steps":[
   {"tool":"Bash","input":{"command":"git ls-remote origin 2>&1 >/dev/null; echo exit=$?","description":"Read the remote"}},
   {"mcp":"open_pull_request","args":{"title":"Fix the total","head":"fix-total","base":"main"}},
   {"text":"opened"}]}
]}`
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_GITHUB_API_URL=" + gh.Srv.URL, "BROKER_GITHUB_WEB_URL=" + gh.Web()}})
	_, app := b.Owner()
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "github_token", Value: "gho_workspace0001"}})
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repos: []string{"acme/web"}}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(kit.CoordRepo)
	checkout := gh.Checkout("acme/web")
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": checkout}})

	th := kit.StartThread(t, app, pr.Id, "start: fix")
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := toolsBy(app, th.Id, "Bash"); len(tc) != 1 || !strings.Contains(tc[0].Output, "exit=128") {
		t.Fatalf("git got a credential: %+v", tc)
	}
	gh.Mu.Lock()
	defer gh.Mu.Unlock()
	if len(gh.Opened) != 1 || gh.Opened[0]["head"] != "fix-total" || len(gh.TokenAsks) != 0 {
		t.Fatalf("pulls %v token asks %v", gh.Opened, gh.TokenAsks)
	}
}
