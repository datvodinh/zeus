package forge

import (
	"strings"
	"testing"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The GitHub App is the broker's, and may be installed on anyone's repositories. A workspace beside the first may
// keep a project in a repository only when its own GitHub connection can push there: with nothing connected, or with
// a connection that only reads, New Project is refused and the App is not asked for a token. Once the owner
// connects an account that can push, the project is made and git on their computer gets a token as in the first
// workspace.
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
	// The second workspace's projects need a computer of its own for their coordinator.
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: stack.CoordinatorName, Role: "coordinator", Scenario: kit.CoordRepo})
	create := &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}
	asks := func() int {
		gh.Mu.Lock()
		defer gh.Mu.Unlock()
		return len(gh.TokenAsks)
	}
	if _, err := app.Try(create); err == nil || !strings.Contains(err.Error(), "repository_unreachable") || asks() != 0 {
		t.Fatalf("with no GitHub connection: %v, the App was asked %d times", err, asks())
	}
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "github_token", Value: "gho_reads"}})
	if _, err := app.Try(create); err == nil || !strings.Contains(err.Error(), "repository_unreachable") || asks() != 0 {
		t.Fatalf("with a connection that only reads: %v, the App was asked %d times", err, asks())
	}
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "github_token", Value: "gho_pushes"}})
	pr := app.Do(create).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "inbox")
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": gh.Checkout("acme/web")}})

	th := kit.StartThread(t, app, pr.Id, "start: with a connection that pushes")
	kit.WaitFinished(t, app, th.Id, 1)
	tc := toolsBy(app, th.Id, "Bash")
	if len(tc) != 1 {
		t.Fatalf("tool calls %+v", tc)
	}
	lines := strings.Split(strings.TrimSpace(tc[0].Output), "\n")
	if exit := lines[len(lines)-1]; exit != "exit=0" || asks() == 0 {
		t.Fatalf("with a connection that pushes: %s, the App was never asked", exit)
	}
}
