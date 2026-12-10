package fleet

import (
	"testing"

	"pgregory.net/rapid"
)

// pairModel is one computer pairing through the codes you make for it, with every step written by the rules the
// broker uses: advance for the code, and the machine statuses.
type pairModel struct {
	code    pairState
	machine string // "" until the computer first joins
	// over: the last pairing ended without your answer and the computer has not joined again since.
	over bool
}

func (p *pairModel) step(t *rapid.T, s string) {
	switch s {
	case "new code":
		p.code = pairState{State: stateWaiting}
	case "join":
		if p.code.State != stateWaiting {
			p.p(t, pairState{State: stateFailed, Failure: failCodeUsed})
			return
		}
		if p.machine == "" {
			p.machine = machinePending
		}
		p.machine = onRejoin(p.machine)
		p.over = false
		p.p(t, pairState{State: stateJoining})
	case "prove":
		if p.code.State != stateJoining {
			return
		}
		if p.machine == machineApproved {
			p.p(t, pairState{State: stateApproved})
			return
		}
		p.p(t, pairState{State: stateAwaiting})
	case "bad signature":
		if p.code.State == stateJoining {
			p.p(t, pairState{State: stateFailed, Failure: failSignature})
			p.end()
		}
	case "approve":
		if !approvable(p.machine) {
			return
		}
		if p.over {
			t.Fatalf("approved a computer whose pairing ended: %+v", p)
		}
		p.machine = machineApproved
		if p.code.State == stateAwaiting {
			p.p(t, pairState{State: stateApproved})
		}
	case "deny":
		if p.machine == "" {
			return
		}
		p.machine = "revoked"
		p.p(t, pairState{State: stateFailed, Failure: failDenied})
	case "stop", "time out":
		if p.code.State != stateJoining && p.code.State != stateAwaiting {
			return
		}
		failure := failStopped
		if s == "time out" {
			failure = failTimeout
		}
		p.p(t, pairState{State: stateFailed, Failure: failure})
		p.end()
	case "online":
		if p.machine == machineApproved {
			p.p(t, pairState{State: stateOnline})
		}
	case "code runs out":
		if p.code.State == stateWaiting {
			p.p(t, pairState{State: stateFailed, Failure: failCodeExpired})
		}
	}
}

// end is what the broker does to the computer when the socket of a pairing closes.
func (p *pairModel) end() {
	if p.machine == "" {
		return
	}
	p.over = p.over || p.machine == machinePending
	p.machine = afterPairingEnded(p.machine)
}

// p moves the code and checks that it moved only the ways a pairing can.
func (p *pairModel) p(t *rapid.T, to pairState) {
	was := p.code
	next, ok := advance(was, to)
	if !ok {
		if next != was {
			t.Fatalf("a refused step changed %+v to %+v", was, next)
		}
		return
	}
	switch {
	case was.State == stateFailed && (next.State != stateFailed || next.Failure != failCodeUsed):
		t.Fatalf("an ended pairing moved on: %+v to %+v", was, next)
	case next.State == stateFailed && stageOrder[was.State] >= stageOrder[stateApproved] && was.State != stateFailed:
		t.Fatalf("an approved pairing failed: %+v to %+v", was, next)
	case next.State != stateFailed && stageOrder[next.State] <= stageOrder[was.State]:
		t.Fatalf("a pairing went back: %+v to %+v", was, next)
	}
	p.code = next
}

// Bug: a pairing that timed out or stopped left its computer pending, and approving it let it in (W3). Fix: the
// computer's pairing ends (`expired`) and approving it is refused until it joins again with a new code.
func TestAnEndedPairingIsNeverApproved(t *testing.T) {
	// Property: a computer whose pairing ended is never approved before it joins again; a code's pairing only moves
	// forward, an approved one never fails, and an ended one stays ended.
	steps := []string{"new code", "join", "prove", "bad signature", "approve", "deny", "stop", "time out", "online", "code runs out"}
	rapid.Check(t, func(t *rapid.T) {
		p := &pairModel{code: pairState{State: stateWaiting}}
		for _, s := range rapid.SliceOfN(rapid.SampledFrom(steps), 1, 40).Draw(t, "steps") {
			p.step(t, s)
		}
	})
}
