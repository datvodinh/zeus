package onhost

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// T8.6: the broker has no flag to keep a project itself, and every request about a project reaches the computer
// that holds it: the broker answers one about a project no computer holds with not found, and keeps no row of any.
func TestEveryProjectIsOnAComputer(t *testing.T) {
	p := stack.Start(t, "broker-old-flag", stack.Bin(t, "broker"), nil, "-records-on-host=false", "-data", t.TempDir(),
		"-db", stack.FreshDB(t), "-http", fmt.Sprintf("127.0.0.1:%d", stack.FreePort(t)), "-daemon", fmt.Sprintf("127.0.0.1:%d", stack.FreePort(t)))
	if err := p.Wait(30 * time.Second); err == nil || !strings.Contains(p.Output(), "flag provided but not defined: -records-on-host") {
		t.Fatalf("the broker took -records-on-host: %v\n%s", err, p.Output())
	}

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(coordBasic)
	b.Pair(app, stack.MachineOpts{Name: "build-box", Role: "code", Scenario: workerBasic})
	pr := kit.NewProject(t, app, "Shop")
	if got := b.Strings(`SELECT machine_id FROM project_homes WHERE project_id = $1`, pr.Id); len(got) != 1 || got[0] != machine(t, app, stack.CoordinatorName).Id {
		t.Fatalf("the project's home is %v, want the coordinator computer", got)
	}
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Write hello into a file please"}})
	th := app.Wait("chat:"+pr.Id, 30*time.Second, "thread started", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil }).GetThreadStarted().Thread
	kit.ChatSays(t, app, pr.Id, "Done: ")

	pinned := true
	for name, req := range map[string]any{
		"the thread":        &pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}},
		"its schedules":     &pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: pr.Id}},
		"every question":    &pb.Request_QuestionList{QuestionList: &pb.QuestionList{}},
		"every approval":    &pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}},
		"every schedule":    &pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{}},
		"its flags":         &pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: pr.Id, Pinned: &pinned}},
		"the projects list": &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}},
	} {
		if _, err := app.Try(req); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	for name, req := range map[string]any{
		"a thread nobody holds":  &pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: "th_none"}},
		"a project nobody holds": &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p_none", Text: "hello?"}},
	} {
		if _, err := app.Try(req); err == nil || !strings.Contains(err.Error(), "not_found") {
			t.Fatalf("%s: %v, want not_found", name, err)
		}
	}
	if n := b.Holds(); n != "0" {
		t.Fatalf("the broker keeps %s rows of a project", n)
	}
	if n := b.Strings(`SELECT count(*)::text FROM public.events WHERE stream LIKE 'chat:%' OR stream LIKE 'thread:%'`)[0]; n != "0" {
		t.Fatalf("the broker keeps %s events of a project's chat or threads", n)
	}
}
