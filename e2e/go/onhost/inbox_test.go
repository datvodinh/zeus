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

// "Always allow" in a project on its computer: the rule is saved with the workspace's rules, which the broker holds
// and every computer that holds projects mirrors, so the next step runs without asking, the rule is in the list, and
// deleting it asks again.
func TestAnAlwaysAllowRuleOfAProjectOnItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordEnvs)
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Scenario: kit.WorkerEnvs})
	pr := onHost(t, app, "Shop")
	kit.SaveSettings(app, func(s *pb.Settings) { s.EnvDefaults = map[string]string{"dev": "ask_every"} })

	// The setting reaches the computer with the next mirror, so the first step asks.
	var ap *pb.Approval
	stack.Eventually(t, 20*time.Second, "a step that asks", func() bool {
		ap = kit.AskedFor(t, app, kit.StartThread(t, app, pr.Id, "start: build one"))
		return ap != nil
	})
	if err := kit.Resolve(app, ap.Id, "allow", "always", &pb.RuleInfo{Pattern: "echo built*"}); err != nil {
		t.Fatal(err)
	}
	kit.WaitFinished(t, app, ap.Thread, 1)
	rules := app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules()
	if len(rules) != 1 || rules[0].Pattern != "echo built*" || rules[0].Project != pr.Id {
		t.Fatalf("rules %+v", rules)
	}
	th := kit.StartThread(t, app, pr.Id, "start: build two")
	if again := kit.AskedFor(t, app, th); again != nil {
		t.Fatalf("asked with a saved rule: %+v", again)
	}

	app.Do(&pb.Request_RuleDelete{RuleDelete: &pb.RuleDelete{Id: rules[0].Id}})
	stack.Eventually(t, 20*time.Second, "a step that asks again", func() bool {
		return kit.AskedFor(t, app, kit.StartThread(t, app, pr.Id, "start: build three")) != nil
	})
}
