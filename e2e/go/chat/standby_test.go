package chat

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// You choose a standby computer for a project (ADR 0007, contract 20): another of your computers that can run a
// coordinator. The project's row says which one it is, a change that names none keeps it, "none" turns it off, and
// moving the coordinator onto its standby leaves the project with no standby.
func TestChooseTheStandbyComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("projects", "fleet")
	b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	b.Pair(app, stack.MachineOpts{Name: "db-node", Role: "capability", Commands: nodeCommands})
	lm, cm, node := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName), machineNamed(t, app, "db-node")

	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	if pr.CoordinatorStandby != "" || pr.StandbyFor != "" {
		t.Fatalf("a new project has no standby: %q %q", pr.CoordinatorStandby, pr.StandbyFor)
	}
	update := func(name, machine, standby string) (*pb.Project, error) {
		res, err := app.Try(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: name, CoordinatorMachine: machine, CoordinatorStandby: standby}})
		return res.GetProject().GetProject(), err
	}

	got, err := update("Kept", "", lm.Id)
	if err != nil || got.CoordinatorStandby != lm.Id || got.CoordinatorMachine != cm.Id {
		t.Fatalf("choosing linux-1 as the standby: %v, %v", got, err)
	}
	waitRow(t, app, pr.Id, "the row names the standby", func(p *pb.Project) bool { return p.CoordinatorStandby == lm.Id })
	if row := projectRow(t, app, pr.Id); row.CoordinatorStandby != lm.Id {
		t.Fatalf("the list names the standby: %q", row.CoordinatorStandby)
	}

	for what, id := range map[string]string{"the coordinator's own computer": cm.Id, "a capability node": node.Id, "a computer that does not exist": "m_nope"} {
		if _, err := update("Kept", "", id); err == nil || !strings.Contains(err.Error(), "bad_request") {
			t.Fatalf("a standby on %s: %v", what, err)
		}
	}
	// A refused choice changed nothing, and a change that names no standby keeps the one there is.
	if got, err = update("Renamed", "", ""); err != nil || got.Name != "Renamed" || got.CoordinatorStandby != lm.Id {
		t.Fatalf("a rename keeps the standby: %v, %v", got, err)
	}

	if got, err = update("Renamed", "", "none"); err != nil || got.CoordinatorStandby != "" {
		t.Fatalf("turning the standby off: %v, %v", got, err)
	}
	waitRow(t, app, pr.Id, "the row has no standby", func(p *pb.Project) bool { return p.CoordinatorStandby == "" })

	// The coordinator moves onto its standby: that computer is no standby of the project any more.
	if got, err = update("Renamed", "", lm.Id); err != nil || got.CoordinatorStandby != lm.Id {
		t.Fatalf("the standby again: %v, %v", got, err)
	}
	if got, err = update("Renamed", lm.Id, ""); err != nil || got.CoordinatorMachine != lm.Id || got.CoordinatorStandby != "" {
		t.Fatalf("moving onto the standby: %v, %v", got, err)
	}
	// Moving and naming the old computer as the standby in one change swaps the two.
	waitRow(t, app, pr.Id, "the project is on linux-1", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.CoordinatorState == "ready"
	})
	stack.Eventually(t, 60*time.Second, "the swap", func() bool {
		got, err = update("Renamed", cm.Id, lm.Id)
		return err == nil
	})
	if got.CoordinatorMachine != cm.Id || got.CoordinatorStandby != lm.Id {
		t.Fatalf("swapping the coordinator and its standby: %v", got)
	}
}
