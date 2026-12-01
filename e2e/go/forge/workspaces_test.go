package forge

import (
	"strings"
	"testing"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// The GitHub App is the broker's, and may be installed on anyone's repositories. A workspace beside the first gets
// its tokens only for a repository its own GitHub connection can push to: with nothing connected, or with a
// connection that only reads, the App is not even asked; once the owner connects an account that can push, git on
// their computer gets a token as in the first workspace.
func TestTheGitHubAppAcrossWorkspaces(t *testing.T) {
	gh := codehost.Start(t, "acme", "web")
	gh.Tokens["gho_reads"], gh.ReadOnly["gho_reads"] = []string{"acme/web"}, true
	gh.Tokens["gho_pushes"] = []string{"acme/web"}
	worker := `{"rules":[
 {"match":["start:"],"steps":[
   {"tool":"Bash","input":{"command":"git ls-remote origin 2>&1 >/dev/null; echo exit=$?","description":"Read the remote"}},
   {"text":"read"}]}
]}`
	b := stack.StartBroker(t, stack.Options{Env: gh.Env()})
	b.Owner()
	riley := b.NewBrowser()
	if st, _ := riley.Register("Riley", b.AddWorkspace("Riley's")); st != 200 {
		t.Fatalf("claim the second workspace: %d", st)
	}
	app := riley.Open()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repos: []string{"acme/web"}}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.Pair(app, stack.MachineOpts{Name: stack.CoordinatorName, Role: "coordinator", Scenario: kit.CoordRepo})
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": gh.Checkout("acme/web")}})

	reads := func(goal string) (exit string, asks int) {
		t.Helper()
		th := kit.StartThread(t, app, pr.Id, goal)
		kit.WaitFinished(t, app, th.Id, 1)
		tc := toolsBy(app, th.Id, "Bash")
		if len(tc) != 1 {
			t.Fatalf("%s: tool calls %+v", goal, tc)
		}
		gh.Mu.Lock()
		defer gh.Mu.Unlock()
		lines := strings.Split(strings.TrimSpace(tc[0].Output), "\n")
		return lines[len(lines)-1], len(gh.TokenAsks)
	}
	if exit, asks := reads("start: with nothing connected"); exit != "exit=128" || asks != 0 {
		t.Fatalf("with no GitHub connection: %s, the App was asked %d times", exit, asks)
	}
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "github_token", Value: "gho_reads"}})
	if exit, asks := reads("start: with a connection that reads"); exit != "exit=128" || asks != 0 {
		t.Fatalf("with a connection that only reads: %s, the App was asked %d times", exit, asks)
	}
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "github_token", Value: "gho_pushes"}})
	if exit, asks := reads("start: with a connection that pushes"); exit != "exit=0" || asks != 1 {
		t.Fatalf("with a connection that pushes: %s, the App was asked %d times", exit, asks)
	}
}
