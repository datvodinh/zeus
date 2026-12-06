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
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Ops", CoordinatorMachine: host}}).GetProject().GetProject()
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

// The Inbox and the list of projects are one stream each for all your projects, and the broker gives every event
// its place on them. Of a project on its computer it stores none (ADR 0007): it keeps them in memory, and after a
// restart reads them again from that computer, so an app that opens then still has the card, and your answer
// still settles it.
func TestTheInboxOfAProjectOnItsComputerIsNotStoredInTheBroker(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	owner, app := b.Owner()
	app.Subscribe("fleet", "inbox", "projects")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: workerApprovals})
	pr := onHost(t, app, "Ops")
	th := kit.StartThread(t, app, pr.Id, "start: push")
	asked := func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th.Id
	}
	req := app.Wait("inbox", 30*time.Second, "push approval", asked).GetApprovalRequested().Approval
	// A computer that asks to join is the broker's own matter and stays stored; nothing that names the project is.
	stored := func() string {
		return b.Strings(`SELECT count(*)::text FROM public.events WHERE stream IN ('inbox', 'projects') AND position($1 in body::text) > 0`, pr.Id)[0]
	}
	if n := stored(); n != "0" {
		t.Fatalf("events of the project stored in the broker: %s", n)
	}

	b.Restart()
	later := owner.Open()
	later.Subscribe("inbox", "projects")
	card := later.Wait("inbox", 30*time.Second, "the card after a restart", asked)
	stack.Eventually(t, 20*time.Second, "the project's row after a restart", func() bool {
		for _, ev := range later.Events("projects") {
			if p := ev.GetProjectChanged().GetProject(); p != nil && p.Id == pr.Id && p.CoordinatorState == "ready" {
				return true
			}
		}
		return false
	})
	later.Subscribe("thread:" + th.Id)
	later.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req.Id, Decision: "allow", Scope: "once"}})
	later.Wait("thread:"+th.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	settled := later.Wait("inbox", 10*time.Second, "the card is settled", func(ev *pb.StreamEvent) bool {
		r := ev.GetApprovalResolved()
		return r != nil && r.GetApproval().GetId() == req.Id
	})
	if settled.Seq <= card.Seq {
		t.Fatalf("the settled card at seq %d, the card at %d", settled.Seq, card.Seq)
	}

	// An app that opens now reads the card as it is: settled, once.
	last := owner.Open()
	last.Subscribe("inbox")
	var seen []*pb.StreamEvent
	for _, ev := range last.Events("inbox") {
		if ev.Id == "ap:"+req.Id {
			seen = append(seen, ev)
		}
	}
	if len(seen) != 1 || seen[0].GetApprovalResolved() == nil {
		t.Fatalf("the card for an app that opens later: %v", seen)
	}
	if n := stored(); n != "0" {
		t.Fatalf("events of the project stored in the broker at the end: %s", n)
	}
}

// A project the broker held had its Inbox cards stored in the broker. When the project goes to its computer the
// cards go with it: that computer says them again, the broker removes its stored copy, and an app that opens later
// still has each card once, as it was settled.
func TestTheInboxOfACarriedProjectGoesWithIt(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	owner, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: workerApprovals})
	pr := onHost(t, app, "Ops")
	th := kit.StartThread(t, app, pr.Id, "start: push")
	req := app.Wait("inbox", 30*time.Second, "push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th.Id
	}).GetApprovalRequested().Approval
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req.Id, Decision: "allow", Scope: "once"}})
	app.Wait("thread:"+th.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	stored := func() string {
		return b.Strings(`SELECT count(*)::text FROM public.events WHERE stream IN ('inbox', 'projects') AND position($1 in body::text) > 0`, pr.Id)[0]
	}
	if n := stored(); n == "0" {
		t.Fatal("the broker stored nothing of a project it holds")
	}

	b.RestartWith("-records-on-host")
	stack.Eventually(t, 90*time.Second, "the project and its Inbox left the broker's records", func() bool {
		return b.Strings(`SELECT count(*)::text FROM public.projects WHERE id = $1`, pr.Id)[0] == "0" && stored() == "0"
	})
	var seen []*pb.StreamEvent
	stack.Eventually(t, 30*time.Second, "the settled card for an app that opens later", func() bool {
		later := owner.Open()
		defer later.Close()
		later.Subscribe("inbox")
		seen = nil
		for _, ev := range later.Events("inbox") {
			if ev.Id == "ap:"+req.Id {
				seen = append(seen, ev)
			}
		}
		return len(seen) == 1 && seen[0].GetApprovalResolved().GetApproval().GetStatus() == "allowed"
	})
}
