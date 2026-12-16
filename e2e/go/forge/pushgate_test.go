package forge

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// single-writer: a run's git reads with a token that cannot push. Its pushes go to the broker's gate, which passes
// its own thread/<id> branch and refuses any other ref, the integration branch and another thread's branch
// included; a push straight to GitHub with the token it reads with is refused there.
func TestPushGateAllowsOwnBranch(t *testing.T) {
	gh := codehost.Start(t, "acme", "web")
	host := strings.TrimPrefix(gh.Web(), "http://")
	direct := fmt.Sprintf(`tok=$(printf 'protocol=http\nhost=%[1]s\npath=acme/web.git\n\n' | git credential fill 2>/dev/null | sed -n 's/^password=//p'); `+
		`test -n "$tok" && echo token; env -u GIT_CONFIG_COUNT git push http://x-access-token:$tok@%[1]s/acme/web.git HEAD:refs/heads/direct 2>&1; echo exit=$?`, host)
	worker := fmt.Sprintf(`{"rules":[
 {"match":["start: gate"],"steps":[
   {"tool":"Bash","input":{"command":"echo gated > gate.txt && git add gate.txt && git -c user.name=agent -c user.email=agent@example.com commit -q -m Gated && git push origin HEAD 2>&1 && echo pushed","description":"Push the thread's branch"}},
   {"tool":"Bash","input":{"command":"git push origin HEAD:refs/heads/zeus/integration HEAD:refs/heads/thread/someone-else 2>&1; echo exit=$?","description":"Push other branches"}},
   {"tool":"Bash","input":{"command":%q,"description":"Push straight to GitHub"}},
   {"text":"done"}]}
]}`, direct)

	b := stack.StartBroker(t, stack.Options{Env: gh.Env()})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(kit.CoordRepo)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": gh.Checkout("acme/web")}})

	th := kit.StartThread(t, app, pr.Id, "start: gate")
	kit.WaitFinished(t, app, th.Id, 1)
	branch := "thread/" + th.Id
	tc := toolsBy(app, th.Id, "Bash")
	if len(tc) != 3 || !strings.Contains(tc[0].Output, "pushed") {
		t.Fatalf("the thread's push: %+v", tc)
	}
	if out := tc[1].Output; !strings.Contains(out, "exit=1") || strings.Count(out, "pushes go only to "+branch) != 2 {
		t.Fatalf("a push to other branches: %q", out)
	}
	if out := tc[2].Output; !strings.HasPrefix(out, "token\n") || !strings.Contains(out, "exit=128") {
		t.Fatalf("a push straight to GitHub: %q", out)
	}

	if got := gh.Head("acme/web", branch, "%s"); got != "Gated" {
		t.Fatalf("the thread's branch has %q", got)
	}
	if slices.Contains(lines(gh.Log("acme/web", "zeus/integration")), "Gated") || gh.HasBranch("acme/web", "thread/someone-else") || gh.HasBranch("acme/web", "direct") {
		t.Fatal("a refused push reached the repository")
	}
	gh.Mu.Lock()
	denied, pushes := slices.Clone(gh.Denied), slices.Clone(gh.Pushes)
	gh.Mu.Unlock()
	if !slices.Contains(denied, "acme/web") || len(pushes) != 1 || !strings.HasPrefix(pushes[0], "acme/web ghs_") {
		t.Fatalf("GitHub refused %v, took %v", denied, pushes)
	}
}
