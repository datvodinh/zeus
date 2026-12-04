package onhost

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// You choose another computer for a project's coordinator: the project's records follow it there (ADR 0007). The
// chat, the thread and the file read as before, the first computer keeps none of it, and the next turn runs from
// the records on the new one.
func TestAProjectFollowsItsCoordinatorToAnotherComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	br, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(coordBasic)
	b.Pair(app, stack.MachineOpts{Name: "second", Role: "coordinator", Scenario: coordBasic})
	b.Pair(app, stack.MachineOpts{Name: "build-box", Role: "code", Scenario: workerBasic})
	machines := map[string]string{}
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		machines[mc.Name] = mc.Id
	}
	pr := onHost(t, app, "Shop")
	chat := "chat:" + pr.Id
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Write hello into a file please"}})
	th := app.Wait(chat, 30*time.Second, "thread started", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil }).GetThreadStarted().Thread
	ts := "thread:" + th.Id
	kit.ChatSays(t, app, pr.Id, "Done: ")
	body, path := upload(t, b, br, pr.Id)
	if got := download(t, b, br, pr.Id, path); !bytes.Equal(got, body) {
		t.Fatalf("the file before the move: %s", differs(got, body))
	}
	// Where the project's row is, among the computers that keep records.
	holders := func() []string {
		var out []string
		for _, schema := range b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_schema LIKE 'records\_%' AND table_name = 'projects' ORDER BY 1`) {
			out = append(out, b.Strings(`SELECT count(*)::text FROM `+schema+`.projects WHERE id = $1`, pr.Id)[0])
		}
		return out
	}
	home := func() string {
		at := b.Strings(`SELECT machine_id FROM project_homes WHERE project_id = $1`, pr.Id)
		if len(at) != 1 {
			return ""
		}
		return at[0]
	}
	if home() != machines[stack.CoordinatorName] {
		t.Fatalf("the project starts on %q", home())
	}
	// The coordinator's last turn (it resolved the thread) is over when the chat stays as it is.
	var chatWas []string
	stack.Eventually(t, 30*time.Second, "the chat settles", func() bool {
		now := read(br.Open(), chat)
		same := slices.Equal(now, chatWas)
		chatWas = now
		time.Sleep(time.Second)
		return same
	})
	threadWas := read(br.Open(), ts)

	upd := &pb.ProjectUpdate{Id: pr.Id, Name: pr.Name, Env: pr.Env, SessionVisibility: pr.SessionVisibility, CoordinatorMachine: machines["second"]}
	if moved := app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: upd}).GetProject().GetProject(); moved.CoordinatorMachine != machines["second"] {
		t.Fatalf("after choosing the other computer: %q", moved.CoordinatorMachine)
	}
	stack.Eventually(t, 90*time.Second, "the records are on the other computer", func() bool { return home() == machines["second"] })
	if at := holders(); len(at) != 2 || !slices.Contains(at, "0") || !slices.Contains(at, "1") {
		t.Fatalf("the project's row on the computers that keep records: %v", at)
	}

	after := br.Open()
	after.Subscribe("fleet", "inbox")
	// The move itself says so in the chat (the coordinator moved), so the chat only has to start as it was.
	if got := read(after, chat); len(got) < len(chatWas) || !slices.Equal(got[:len(chatWas)], chatWas) {
		t.Fatalf("the chat after the move:\n%v\nbefore:\n%v", got, chatWas)
	}
	if got := read(after, ts); !slices.Equal(got, threadWas) {
		t.Fatalf("the thread after the move:\n%v\nbefore:\n%v", got, threadWas)
	}
	if got := download(t, b, br, pr.Id, path); !bytes.Equal(got, body) {
		t.Fatalf("the file after the move: %s", differs(got, body))
	}
	second := kit.StartThread(t, after, pr.Id, "Write hello file")
	if second.Id == th.Id {
		t.Fatal("the second thread is the first")
	}
	after.Wait("thread:"+second.Id, 60*time.Second, "second thread finished", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if list := after.Do(&pb.Request_ThreadList{ThreadList: &pb.ThreadList{Project: pr.Id}}).GetThreads().GetThreads(); len(list) != 2 {
		t.Fatalf("the project's threads: %v", list)
	}
	if home() != machines["second"] {
		t.Fatalf("the project ends on %q", home())
	}
}
