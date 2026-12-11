package fleet

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// newCode makes a setup code the way Add a Machine does.
func newCode(app *stack.App, name string) *pb.SetupCode {
	return app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: name, Role: "code"}}).GetSetupCode()
}

// states are the states the app heard for a setup code, in order, each once.
func states(app *stack.App, id string) []string {
	var out []string
	for _, ev := range app.Events("fleet") {
		c := ev.GetSetupCode().GetCode()
		if c == nil || c.Id != id {
			continue
		}
		s := c.State
		if c.Failure != "" {
			s += "/" + c.Failure
		}
		if len(out) == 0 || out[len(out)-1] != s {
			out = append(out, s)
		}
	}
	return out
}

// heard waits for the app to hear a setup code reach a state ("failed/denied" names the failure too).
func heard(t *testing.T, app *stack.App, id, state string) *pb.SetupCode {
	t.Helper()
	ev := app.Wait("fleet", 30*time.Second, "setup code "+state, func(ev *pb.StreamEvent) bool {
		c := ev.GetSetupCode().GetCode()
		if c == nil || c.Id != id {
			return false
		}
		s := c.State
		if c.Failure != "" {
			s += "/" + c.Failure
		}
		return s == state
	})
	c := ev.GetSetupCode().GetCode()
	if c.Code != "" || c.Command != "" || c.WindowsCommand != "" {
		t.Fatalf("the fleet stream carried the code: %+v", c)
	}
	if ev.Kind != "setup_code.updated" {
		t.Fatalf("kind %q", ev.Kind)
	}
	return c
}

func machineID(app *stack.App, name string) string {
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == name {
			return m.Id
		}
	}
	return ""
}

// The app hears every stage of a pairing on the setup code it made: waiting, the computer joining with its name,
// waiting for your approval, approved, and online once its daemon connects.
func TestPairingStatesReachTheApp(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	sc := newCode(app, "stage-box")
	if sc.Id == "" || sc.State != "waiting" {
		t.Fatalf("a new code: %+v", sc)
	}
	heard(t, app, sc.Id, "waiting")
	m := b.PairPending(stack.MachineOpts{Name: "stage-box", Role: "code"}, sc.Code)
	j := heard(t, app, sc.Id, "joining")
	if j.MachineName != "stage-box" || j.Os == "" || j.Arch == "" || j.Machine == "" {
		t.Fatalf("joining shows %+v", j)
	}
	heard(t, app, sc.Id, "awaiting_approval")
	b.ApprovePairing(app, "stage-box")
	heard(t, app, sc.Id, "approved")
	if err := m.PairWait(30 * time.Second); err != nil {
		t.Fatalf("pair: %v\n%s", err, m.PairOutput())
	}
	m.Run()
	heard(t, app, sc.Id, "online")
	want := []string{"waiting", "joining", "awaiting_approval", "approved", "online"}
	if got := states(app, sc.Id); !slices.Equal(got, want) {
		t.Fatalf("the app heard %v, want %v", got, want)
	}
}

// Each way a pairing is refused ends it on the setup code with its failure, and the computer still gets the error it
// got before.
func TestPairingFailuresReachTheApp(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{ApprovalTTL: 6 * time.Second})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	refusedWith := func(t *testing.T, err error, msg string) {
		t.Helper()
		var rpc *stack.RPCError
		if !errors.As(err, &rpc) || !strings.Contains(rpc.Message, msg) {
			t.Fatalf("got %v, want %q", err, msg)
		}
	}

	t.Run("a bad signature", func(t *testing.T) {
		sc := newCode(app, "")
		p := b.RawPair(sc.Code)
		if err := p.Join("forger"); err != nil {
			t.Fatal(err)
		}
		refusedWith(t, p.ProveWrong(), "the signature does not match the key")
		heard(t, app, sc.Id, "failed/signature")
	})
	t.Run("a used code", func(t *testing.T) {
		sc := newCode(app, "")
		first := b.RawPair(sc.Code)
		if err := first.Join("first"); err != nil {
			t.Fatal(err)
		}
		first.Close()
		heard(t, app, sc.Id, "failed/stopped")
		refusedWith(t, b.RawPair(sc.Code).Join("second"), "that setup code is wrong, used or expired")
		heard(t, app, sc.Id, "failed/code_used")
	})
	t.Run("an expired code", func(t *testing.T) {
		sc := newCode(app, "")
		b.SQL(`UPDATE setup_codes SET expires_at = now() - interval '1 second' WHERE id = $1`, sc.Id)
		heard(t, app, sc.Id, "failed/code_expired")
		refusedWith(t, b.RawPair(sc.Code).Join("late"), "that setup code is wrong, used or expired")
	})
	t.Run("a denial", func(t *testing.T) {
		sc := newCode(app, "denied-box")
		m := b.PairPending(stack.MachineOpts{Name: "denied-box", Role: "code"}, sc.Code)
		heard(t, app, sc.Id, "awaiting_approval")
		app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machineID(app, "denied-box"), Decision: "revoke"}})
		heard(t, app, sc.Id, "failed/denied")
		if err := m.PairWait(20 * time.Second); err == nil || !strings.Contains(m.PairOutput(), "pairing was denied") {
			t.Fatalf("the daemon after a denial: %v\n%s", err, m.PairOutput())
		}
	})
	t.Run("no approval in time", func(t *testing.T) {
		sc := newCode(app, "slow-box")
		m := b.PairPending(stack.MachineOpts{Name: "slow-box", Role: "code"}, sc.Code)
		heard(t, app, sc.Id, "awaiting_approval")
		heard(t, app, sc.Id, "failed/approval_timeout")
		if err := m.PairWait(20 * time.Second); err == nil {
			t.Fatalf("the daemon paired without an approval:\n%s", m.PairOutput())
		}
	})
}

// A computer whose pairing ended is never offered for approval: it is marked expired, its Inbox card is resolved,
// and approving it is refused. Pairing it again with a new code brings it back as the same computer.
func TestEndedPairingIsNeverApprovable(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	sc := newCode(app, "gone-quiet")
	m := b.PairPending(stack.MachineOpts{Name: "gone-quiet", Role: "code"}, sc.Code)
	waitPairCard(t, app)
	heard(t, app, sc.Id, "awaiting_approval")
	m.StopPair()
	heard(t, app, sc.Id, "failed/stopped")
	app.Wait("fleet", 20*time.Second, "the computer marked expired", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.GetName() == "gone-quiet" && c.Machine.Status == "expired"
	})
	stack.Eventually(t, 20*time.Second, "the pairing card resolved", func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Action == "pair" && a.Status == "pending" {
				return false
			}
		}
		return true
	})
	id := machineID(app, "gone-quiet")
	app.StepUp()
	if _, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: id, Decision: "approve"}}); err == nil {
		t.Fatal("approved a computer that stopped waiting")
	}

	again := newCode(app, "gone-quiet")
	m.PairAgain(b, again.Code)
	if j := heard(t, app, again.Id, "awaiting_approval"); j.Machine != id {
		t.Fatalf("paired again as %q, want %q", j.Machine, id)
	}
	b.ApprovePairing(app, "gone-quiet")
	if err := m.PairWait(20 * time.Second); err != nil {
		t.Fatalf("pairing again: %v\n%s", err, m.PairOutput())
	}
}

// What onboarding sits next to stays as it was: every pairing waits for your approval, an "always" answer is never
// kept for the next computer, and a code is one use and lives ten minutes.
func TestPairingStillNeedsApproval(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	sc := newCode(app, "first-box")
	if left := time.Until(time.UnixMilli(sc.ExpiresMs)); left < 9*time.Minute || left > 10*time.Minute+5*time.Second {
		t.Fatalf("the code lives %v", left)
	}
	m := b.PairPending(stack.MachineOpts{Name: "first-box", Role: "code"}, sc.Code)
	heard(t, app, sc.Id, "awaiting_approval")
	if err := m.PairWait(2 * time.Second); err == nil || !strings.Contains(err.Error(), "still running") {
		t.Fatalf("pair ended without an approval: %v\n%s", err, m.PairOutput())
	}
	if err := b.RawPair(sc.Code).Join("second-box"); err == nil {
		t.Fatal("a code was used twice")
	}
	var card string
	stack.Eventually(t, 20*time.Second, "the pairing card", func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Action == "pair" && a.Status == "pending" {
				card = a.Id
			}
		}
		return card != ""
	})
	app.StepUp()
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: card, Decision: "allow", Scope: "always"}})
	if err := m.PairWait(30 * time.Second); err != nil {
		t.Fatalf("pair: %v\n%s", err, m.PairOutput())
	}

	next := newCode(app, "next-box")
	n := b.PairPending(stack.MachineOpts{Name: "next-box", Role: "code"}, next.Code)
	heard(t, app, next.Id, "awaiting_approval")
	if err := n.PairWait(3 * time.Second); err == nil || !strings.Contains(err.Error(), "still running") {
		t.Fatalf("an always answer let the next computer in:\n%s", n.PairOutput())
	}
}
