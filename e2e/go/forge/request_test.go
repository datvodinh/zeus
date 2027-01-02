package forge

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The coordinator asks to read two private repositories in one question; one Allow in the Inbox adds both, and a thread
// then adds one as a submodule.
func TestTheCoordinatorAsksToReadRepositoriesAndOneAllowAddsThem(t *testing.T) {
	gh := codehost.Start(t, "acme", "web")
	lib, docs := gh.NewRepo("lib"), gh.NewRepo("docs")
	coord := fmt.Sprintf(`{"rules":[
 {"match":["chat.message","get the code"],"steps":[{"mcp":"request_repository","args":{"repositories":[%q,%q],"why":"They are submodules."}}]},
 {"match":["decision.answered"],"steps":[{"mcp":"post_message","args":{"text":"Noted: {{env.text}}"}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`, lib, docs)
	add := fmt.Sprintf("git submodule add %s/%s.git lib 2>&1; echo exit=$?", gh.Web(), lib)
	worker := fmt.Sprintf(`{"rules":[{"match":["start:"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Add the submodule"}},{"text":"done"}]}]}`, add)

	b := stack.StartBroker(t, stack.Options{Env: gh.Env()})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(coord)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": gh.Checkout("acme/web")}})
	reads := func() []string {
		for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
			if p.Id == pr.Id {
				return p.ReadableRepositories
			}
		}
		return nil
	}

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "get the code"}})
	var q *pb.Question
	stack.Eventually(t, 30*time.Second, "the ask in the Inbox", func() bool {
		q = kit.QuestionIn(app, "inbox", func(q *pb.Question) bool { return q.Action == "repository" && q.State == "open" })
		return q != nil
	})
	if q.Detail != lib+"\n"+docs || len(reads()) != 0 {
		t.Fatalf("asked for %q while the project reads %v", q.Detail, reads())
	}
	if err := kit.Answer(app, q.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{0}}); err != nil {
		t.Fatal(err)
	}
	if got := reads(); !slices.Equal(got, []string{lib, docs}) {
		t.Fatalf("after Allow the project reads %v", got)
	}
	app.Wait("chat:"+pr.Id, 30*time.Second, "the coordinator hears the answer", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Author == "coordinator" && strings.Contains(m.Text, "allowed. Every thread can read them now")
	})
	th := kit.StartThread(t, app, pr.Id, "start: add it")
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := bashBy(app, th.Id); len(tc) != 1 || !strings.Contains(tc[0].Output, "exit=0") {
		t.Fatalf("the submodule was not added: %+v", tc)
	}
}
