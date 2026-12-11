package onhost

import (
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// After a broker restart, while the computer that holds a project is off, an app that opens still has the project's
// Inbox card and its row, which says away; once the computer is back the row says ready and the card is there once.
func TestTheInboxOfAnAwayProjectSurvivesARestart(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	owner, app := b.Owner()
	app.Subscribe("fleet", "inbox", "projects")
	co := b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: workerApprovals})
	pr := onHost(t, app, "Ops")
	th := kit.StartThread(t, app, pr.Id, "start: push")
	asked := func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th.Id
	}
	req := app.Wait("inbox", 30*time.Second, "push approval", asked).GetApprovalRequested().Approval

	co.Proc.Stop()
	b.Restart()
	later := owner.Open()
	later.Subscribe("inbox", "projects")
	card := later.Wait("inbox", 30*time.Second, "the card of a project whose computer is off", asked)
	if card.GetApprovalRequested().GetApproval().GetId() != req.Id {
		t.Fatalf("the card after a restart: %v", card)
	}
	row := func(state string) func() bool {
		return func() bool {
			for _, ev := range slices.Backward(later.Events("projects")) {
				if p := ev.GetProjectChanged().GetProject(); p != nil && p.Id == pr.Id {
					return p.CoordinatorState == state
				}
			}
			return false
		}
	}
	stack.Eventually(t, 20*time.Second, "the project's row says away", row("away"))
	listed := false
	for _, p := range later.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		listed = listed || (p.Id == pr.Id && p.CoordinatorState == "away")
	}
	if !listed {
		t.Fatal("the project is not listed away")
	}

	co.Run()
	stack.Eventually(t, 60*time.Second, "the project's row says ready once its computer is back", row("ready"))
	last := owner.Open()
	last.Subscribe("inbox")
	var seen int
	for _, ev := range last.Events("inbox") {
		if ev.Id == "ap:"+req.Id {
			seen++
		}
	}
	if seen != 1 {
		t.Fatalf("the card is in the Inbox %d times for an app that opens later", seen)
	}
}
