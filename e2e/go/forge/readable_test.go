package forge

import (
	"fmt"
	"strings"
	"testing"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A private repository the person lets a project read can be a submodule of the project's own: git reads it with the
// run's own sign-in once it is added and not before, and a push to it is refused all the same.
func TestAPrivateSubmoduleIsReadOnceTheProjectMayReadIt(t *testing.T) {
	gh := codehost.Start(t, "acme", "web")
	lib := gh.NewRepo("lib")
	url := gh.Web() + "/" + lib + ".git"
	add := fmt.Sprintf("git submodule add %s lib 2>&1; echo exit=$?", url)
	push := "cd lib && git push origin HEAD:refs/heads/mine 2>&1; echo exit=$?"
	worker := fmt.Sprintf(`{"rules":[
 {"match":["start: before"],"steps":[{"tool":"Bash","input":{"command":%[1]q,"description":"Add the submodule"}},{"text":"done"}]},
 {"match":["start: after"],"steps":[{"tool":"Bash","input":{"command":%[1]q,"description":"Add the submodule"}},
   {"tool":"Bash","input":{"command":%[2]q,"description":"Push to the submodule"}},{"text":"done"}]}
]}`, add, push)

	b := stack.StartBroker(t, stack.Options{Env: gh.Env()})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(kit.CoordRepo)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": gh.Checkout("acme/web")}})

	th := kit.StartThread(t, app, pr.Id, "start: before")
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := bashBy(app, th.Id); len(tc) != 1 || strings.Contains(tc[0].Output, "exit=0") {
		t.Fatalf("a repository the project may not read was read: %+v", tc)
	}

	up := app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: pr.Name, AddReadable: []string{lib}}}).GetProject().GetProject()
	if strings.Join(up.ReadableRepositories, ",") != lib || strings.Join(up.Repos, ",") != "acme/web" {
		t.Fatalf("after adding it: reads %v, works in %v", up.ReadableRepositories, up.Repos)
	}
	th = kit.StartThread(t, app, pr.Id, "start: after")
	kit.WaitFinished(t, app, th.Id, 1)
	tc := bashBy(app, th.Id)
	if len(tc) != 2 || !strings.Contains(tc[0].Output, "exit=0") {
		t.Fatalf("the submodule was not added: %+v", tc)
	}
	if strings.Contains(tc[1].Output, "exit=0") || gh.HasBranch(lib, "mine") {
		t.Fatalf("a push to a repository the project only reads: %q", tc[1].Output)
	}
}
