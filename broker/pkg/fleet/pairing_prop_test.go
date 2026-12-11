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
	// told: the apps were told the last pairing failed, and the computer has not joined again since.
	told bool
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
		p.over, p.told = false, false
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
			p.fail(t, failSignature)
			p.end()
		}
	case "approve":
		if !approvable(p.machine) {
			return
		}
		if p.machine == machinePending && (p.over || p.told) {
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
		p.fail(t, failure)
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

// fail is a pairing failing while its computer waits, as the broker's fail does it: through ending, or by the
// code alone, with an app that may approve the computer once it is told.
func (p *pairModel) fail(t *rapid.T, failure string) {
	if endsTheComputer(failure) {
		p.ending(t, failure)
		return
	}
	if p.p(t, pairState{State: stateFailed, Failure: failure}) {
		p.told = true
	}
	if rapid.Bool().Draw(t, "an app approves now") {
		p.step(t, "approve")
	}
}

// ending is the socket of a pairing closing, step by step in the broker's order, with an app that may approve the
// computer between any two steps.
func (p *pairModel) ending(t *rapid.T, failure string) {
	for _, s := range endingOrder {
		switch s {
		case endComputer:
			p.end()
		case failCode:
			if p.p(t, pairState{State: stateFailed, Failure: failure}) {
				p.told = true
			}
		}
		if rapid.Bool().Draw(t, "an app approves now") {
			p.step(t, "approve")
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

// p moves the code, checks that it moved only the ways a pairing can, and says whether it moved.
func (p *pairModel) p(t *rapid.T, to pairState) bool {
	was := p.code
	next, ok := advance(was, to)
	if !ok {
		if next != was {
			t.Fatalf("a refused step changed %+v to %+v", was, next)
		}
		return false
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
	return true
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

// Bug: a pairing that stopped, or whose key proof failed, told the apps its code failed while its computer was still
// pending, so an app that saw it end could approve the computer (`TestEndedPairingIsNeverApprovedUntilItJoinsAgain`
// failed on CI). Fix: the broker ends the computer's pairing before it fails the code (endingOrder, endsTheComputer).
func TestAnAppToldAPairingEndedCannotApproveIt(t *testing.T) {
	// Property: whenever an app approves while a pairing ends, a computer whose code it was told failed is refused.
	rapid.Check(t, func(t *rapid.T) {
		p := &pairModel{code: pairState{State: stateWaiting}}
		p.step(t, "join")
		p.step(t, rapid.SampledFrom([]string{"join", "prove"}).Draw(t, "first"))
		p.step(t, rapid.SampledFrom([]string{"stop", "time out", "bad signature"}).Draw(t, "why"))
		p.step(t, "approve")
	})
}
