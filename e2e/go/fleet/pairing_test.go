package fleet

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func waitPairCard(t *testing.T, app *stack.App) {
	t.Helper()
	stack.Eventually(t, 20*time.Second, "pairing card", func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Action == "pair" {
				return true
			}
		}
		return false
	})
}

// A pairing cut off before its certificate can always be finished: your approval landed as the pair command stopped,
// so the computer is approved and holds no certificate. Pairing it again with a new code proves the same key and
// hands the certificate over, instead of "this machine is already paired" for good.
func TestPairingCutOffAfterJoiningCanBeFinished(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	code := func() string {
		return app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "late-box", Role: "code"}}).GetSetupCode().Code
	}
	m := b.PairPending(stack.MachineOpts{Name: "late-box", Role: "code"}, code())
	waitPairCard(t, app)
	b.SQL(`UPDATE machines SET status = 'approved' WHERE name = 'late-box'`)
	m.StopPair()

	m.PairAgain(b, code())
	if err := m.PairWait(20 * time.Second); err != nil {
		t.Fatalf("pairing again after a late approval: %v\n%s", err, m.PairOutput())
	}
	m.Run()
	app.Wait("fleet", 20*time.Second, "late-box online", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.GetName() == "late-box" && c.Machine.Online
	})
	// Still one computer, not two.
	n := 0
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "late-box" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d computers named late-box", n)
	}
}

// The same cut, but you had not approved yet: pairing again picks the waiting computer up, and one approval finishes it.
func TestPairingCutOffBeforeApprovalCanBeFinished(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	code := func() string {
		return app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "retry-box", Role: "code"}}).GetSetupCode().Code
	}
	m := b.PairPending(stack.MachineOpts{Name: "retry-box", Role: "code"}, code())
	waitPairCard(t, app)
	m.StopPair()
	m.PairAgain(b, code())
	time.Sleep(time.Second)
	b.ApprovePairing(app, "retry-box")
	if err := m.PairWait(20 * time.Second); err != nil {
		t.Fatalf("pairing again before approval: %v\n%s", err, m.PairOutput())
	}
}

// A computer you removed is paired no more and ends. A new setup code lets it in as a new computer, once you approve it.
func TestRemovedComputerUnpairsAndPairsAsANewOne(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	m := b.Pair(app, stack.MachineOpts{Name: "gone-box", Role: "code"})
	id := func() string {
		for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if mc.Name == "gone-box" {
				return mc.Id
			}
		}
		return ""
	}
	old := id()
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: old, Decision: "revoke"}})
	if err := m.Proc.Wait(30 * time.Second); err == nil || !strings.Contains(m.Proc.Output(), "was removed from the broker") {
		t.Fatalf("the daemon of a removed computer: %v\n%s", err, m.Proc.Output())
	}
	m.PairAgain(b, app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "gone-box", Role: "code"}}).GetSetupCode().Code)
	waitPairCard(t, app)
	b.ApprovePairing(app, "gone-box")
	if err := m.PairWait(20 * time.Second); err != nil {
		t.Fatalf("a removed computer pairs again: %v\n%s", err, m.PairOutput())
	}
	if now := id(); now == "" || now == old {
		t.Fatalf("it is computer %q, and was %q", now, old)
	}
}

// The fingerprint `daemon pair` prints while it waits is the one on the pair card and on the computer in Machines.
func TestPairingCardShowsTheFingerprint(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	code := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "print-box", Role: "code"}}).GetSetupCode().Code
	m := b.PairPending(stack.MachineOpts{Name: "print-box", Role: "code"}, code)
	var card *pb.Approval
	stack.Eventually(t, 20*time.Second, "pairing card", func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Action == "pair" {
				card = a
				return true
			}
		}
		return false
	})
	if !regexp.MustCompile(`^[0-9A-Z]{4} [0-9A-Z]{4} [0-9A-Z]{4}$`).MatchString(card.Fingerprint) {
		t.Fatalf("the pair card's fingerprint is %q", card.Fingerprint)
	}
	stack.Eventually(t, 10*time.Second, "the fingerprint printed", func() bool {
		return strings.Contains(m.PairOutput(), "Fingerprint "+card.Fingerprint+": check the card shows the same.")
	})
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "print-box" && mc.Fingerprint != card.Fingerprint {
			t.Fatalf("Machines shows %q, the card %q", mc.Fingerprint, card.Fingerprint)
		}
	}
}
