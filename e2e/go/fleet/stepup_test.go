package fleet

import (
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func pairCard(t *testing.T, app *stack.App, name string) *pb.Approval {
	t.Helper()
	var card *pb.Approval
	stack.Eventually(t, 20*time.Second, "pair card for "+name, func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Action == "pair" && a.Status == "pending" && strings.Contains(a.Detail, name) {
				card = a
				return true
			}
		}
		return false
	})
	return card
}

func needsPasskey(t *testing.T, err error, what string) {
	t.Helper()
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != "forbidden" || re.Reason != "passkey" || re.Message != "Confirm with your passkey to approve a new computer" {
		t.Fatalf("%s: %v, want forbidden with reason passkey", what, err)
	}
}

func machineStatus(app *stack.App, name string) string {
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == name {
			return m.Status
		}
	}
	return ""
}

// A stolen session cookie cannot approve its own computer: approving from the pair card or from Machines needs a
// passkey from a moment ago, and a refusal leaves the card and the computer pending. Denying and removing never ask.
func TestApprovingAComputerNeedsStepUp(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	notStepped := func() { b.SQL(`UPDATE web_sessions SET stepup_at = NULL`) }

	card := b.PairPending(stack.MachineOpts{Name: "card-box", Role: "code"}, newCode(app, "card-box").Code)
	ap := pairCard(t, app, "card-box")
	notStepped()
	_, err := app.Try(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: ap.Id, Decision: "allow", Scope: "once"}})
	needsPasskey(t, err, "the pair card without step-up")
	if pairCard(t, app, "card-box").Id != ap.Id || machineStatus(app, "card-box") != "pending" {
		t.Fatalf("after the refusal the computer is %q", machineStatus(app, "card-box"))
	}
	_, err = app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machineID(app, "card-box"), Decision: "approve"}})
	needsPasskey(t, err, "Machines' Approve without step-up")
	if machineStatus(app, "card-box") != "pending" {
		t.Fatalf("a refused approve left the computer %q", machineStatus(app, "card-box"))
	}
	app.StepUp()
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: ap.Id, Decision: "allow", Scope: "once"}})
	if err := card.PairWait(20 * time.Second); err != nil {
		t.Fatalf("pairing after step-up: %v\n%s", err, card.PairOutput())
	}

	list := b.PairPending(stack.MachineOpts{Name: "list-box", Role: "code"}, newCode(app, "list-box").Code)
	pairCard(t, app, "list-box")
	notStepped()
	_, err = app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machineID(app, "list-box"), Decision: "approve"}})
	needsPasskey(t, err, "Machines' Approve without step-up")
	app.StepUp()
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machineID(app, "list-box"), Decision: "approve"}})
	if err := list.PairWait(20 * time.Second); err != nil {
		t.Fatalf("pairing from Machines after step-up: %v\n%s", err, list.PairOutput())
	}

	b.PairPending(stack.MachineOpts{Name: "deny-box", Role: "code"}, newCode(app, "deny-box").Code)
	deny := pairCard(t, app, "deny-box")
	notStepped()
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: deny.Id, Decision: "deny", Scope: "once"}})
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machineID(app, "card-box"), Decision: "revoke"}})
	gone := func(name string) bool { s := machineStatus(app, name); return s == "" || s == "revoked" }
	stack.Eventually(t, 10*time.Second, "denied and removed", func() bool { return gone("deny-box") && gone("card-box") })
}

// What reaches the computer itself needs a fresh passkey to turn on: the editor, scripts outside the sandbox
// and a checkout. Turning one off never asks, and neither does saying again that scripts may run there.
func TestTurningOnWhatReachesTheComputerNeedsStepUp(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.Pair(app, stack.MachineOpts{Name: "box", ExtraEnv: []string{stack.EditorsOnPath(t)}, NoIdleFlag: true})
	id := machineID(app, "box")
	editor := func(name string) error { return set(app, id, &pb.MachineSettings{Editor: &name}) }
	outside := func(on bool) error {
		_, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: id, Decision: "update", HostScripts: &on}})
		return err
	}
	b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)
	if err := editor("code-server"); reason(err) != "passkey" {
		t.Fatalf("the editor without step-up: %v", err)
	}
	if err := outside(true); reason(err) != "passkey" {
		t.Fatalf("scripts outside the sandbox without step-up: %v", err)
	}
	folder := func(paths ...string) error {
		c := &pb.MachineCheckouts{}
		for _, p := range paths {
			c.Checkouts = append(c.Checkouts, &pb.MachineCheckout{Path: p})
		}
		return set(app, id, &pb.MachineSettings{Checkouts: c})
	}
	if err := folder("/srv/web"); reason(err) != "passkey" {
		t.Fatalf("a checkout without step-up: %v", err)
	}
	if m := settingsOf(t, app, "box"); m.HostScripts || len(m.Settings.GetChosen().GetCheckouts().GetCheckouts()) != 0 || m.Settings.GetChosen().GetEditor() != "" {
		t.Fatalf("a refused change was kept: scripts %v, settings %v", m.HostScripts, m.Settings)
	}
	ten := int32(10)
	if err := set(app, id, &pb.MachineSettings{IdleMinutes: &ten}); err != nil {
		t.Fatalf("the idle time asked for a passkey: %v", err)
	}
	app.StepUp()
	for _, err := range []error{editor("code-server"), outside(true), folder("/srv/web")} {
		if err != nil {
			t.Fatalf("after step-up: %v", err)
		}
	}
	b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)
	for _, err := range []error{outside(true), editor("off"), outside(false), folder()} {
		if err != nil {
			t.Fatalf("turning off, or on again what is on: %v", err)
		}
	}
}
