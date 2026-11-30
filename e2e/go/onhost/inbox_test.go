package onhost

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A step that needs you, in a project whose records are on its coordinator's computer (ADR 0007): the card shows in
// the one Inbox and its list, your answer reaches the computer that asked, and the thread goes on.
func TestAnApprovalOfAProjectOnItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: workerApprovals})
	var host string
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == stack.CoordinatorName {
			host = mc.Id
		}
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Ops", CoordinatorMachine: host}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)

	th := kit.StartThread(t, app, pr.Id, "start: push")
	req := app.Wait("inbox", 30*time.Second, "push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th.Id
	}).GetApprovalRequested().Approval
	if req.Action != "push" || req.ProjectName != "Ops" || req.Machine == "" {
		t.Fatalf("approval card %+v", req)
	}
	var listed bool
	for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
		listed = listed || a.Id == req.Id
	}
	if !listed {
		t.Fatal("the approval is missing from the Inbox list")
	}
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req.Id, Decision: "allow", Scope: "once"}})
	app.Wait("thread:"+th.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if tc := kit.ToolBy(app, th.Id, "Bash"); tc.Status != "completed" || !strings.Contains(tc.Output, "pushed") {
		t.Fatalf("push ran: %+v", tc)
	}
	app.Wait("inbox", 10*time.Second, "the card is settled", func(ev *pb.StreamEvent) bool {
		r := ev.GetApprovalResolved()
		return r != nil && r.GetApproval().GetId() == req.Id
	})
}
