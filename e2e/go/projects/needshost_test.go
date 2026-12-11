package projects

import (
	"errors"
	"testing"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// T8.1: the broker holds no project, so a project needs a computer from its first moment. With none that can run a
// coordinator the broker refuses it (no_host), and also when the computer named does not wake (away); nothing is
// written anywhere. Once the computer is back the same project is made on it.
func TestAProjectNeedsAComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{NoAutoHost: true})
	_, app := b.Owner()
	create := func(machine string) (*pb.Response, error) {
		return app.Try(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{
			Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Launch", CoordinatorMachine: machine,
		}})
	}
	refused := func(err error, reason, message string) {
		t.Helper()
		var re *stack.RPCError
		if !errors.As(err, &re) || re.Code != "unavailable" || re.Reason != reason || re.Message != message {
			t.Fatalf("refused with %v, want unavailable %s %q", err, reason, message)
		}
		if n := b.Strings(`SELECT ((SELECT count(*) FROM public.projects) + (SELECT count(*) FROM project_homes))::text`); n[0] != "0" {
			t.Fatalf("projects and homes written for a refused project: %s", n[0])
		}
	}

	_, err := create("")
	refused(err, "no_host", "Pair a computer that can run a coordinator first")

	host := b.StartCoordinator(`{"rules":[]}`)
	var id string
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == stack.CoordinatorName {
			id = m.Id
		}
	}
	host.Proc.Stop()
	_, err = create(id)
	refused(err, "away", stack.CoordinatorName+" is offline: choose another computer or wait for it")

	host.Run()
	res, err := create(id)
	if err != nil || res.GetProject().GetProject().GetCoordinatorMachine() != id {
		t.Fatalf("with its computer back: %v, %v", res, err)
	}
}
