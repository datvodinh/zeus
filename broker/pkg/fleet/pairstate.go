package fleet

// The stages of a pairing and its failures, as its setup code carries them (contract, Machines; v1.62).
const (
	stateWaiting  = "waiting"
	stateJoining  = "joining"
	stateAwaiting = "awaiting_approval"
	stateApproved = "approved"
	stateOnline   = "online"
	stateFailed   = "failed"

	failCodeUsed    = "code_used"
	failCodeExpired = "code_expired"
	failSignature   = "signature"
	failDenied      = "denied"
	failTimeout     = "approval_timeout"
	failStopped     = "stopped"
)

var stageOrder = map[string]int{stateWaiting: 0, stateJoining: 1, stateAwaiting: 2, stateApproved: 3, stateOnline: 4}

// pairState is where a setup code's pairing is.
type pairState struct{ State, Failure string }

// advance is the pairing's state after a step, and whether the step applies. A stage only moves forward. A failure
// ends a pairing that has not been approved; an approved one never fails. A pairing that failed stays failed, except
// that a code tried again after it says so (code_used), which is what the person running it needs to read.
func advance(cur, to pairState) (pairState, bool) {
	if cur.State == stateFailed {
		if to.State == stateFailed && to.Failure == failCodeUsed && cur.Failure != failCodeUsed {
			return to, true
		}
		return cur, false
	}
	at, known := stageOrder[cur.State]
	if !known {
		return cur, false
	}
	if to.State == stateFailed {
		if at >= stageOrder[stateApproved] || to.Failure == failCodeUsed {
			return cur, false
		}
		return to, true
	}
	next, known := stageOrder[to.State]
	if !known || next <= at {
		return cur, false
	}
	return pairState{State: to.State}, true
}

// Machine statuses: a computer waits for you (pending), is approved, was removed (revoked), or stopped waiting
// before you answered (expired).
const (
	machinePending  = "pending"
	machineApproved = "approved"
	machineExpired  = "expired"
	machineRemoved  = "revoked"
)

// removedWhy is what a computer you removed is told.
const removedWhy = "this computer was removed from the broker"

// approvable says whether approving a computer with this status lets it in: only one that is waiting for you, or
// already in. A computer whose pairing ended is never approved; it pairs again with a new code.
func approvable(status string) bool {
	return status == machinePending || status == machineApproved
}

// endsTheComputer says whether a failure ends the computer's pairing with its code: a time-out, a stopped command
// or a key it could not prove leave nothing to approve. A denial already removed the computer.
func endsTheComputer(failure string) bool {
	return failure == failStopped || failure == failTimeout || failure == failSignature
}

// afterPairingEnded is the computer's status once its pairing ends without your approval.
func afterPairingEnded(status string) string {
	if status == machinePending {
		return machineExpired
	}
	return status
}

// onRejoin is the computer's status when it joins again with a new code.
func onRejoin(status string) string {
	if status == machineExpired {
		return machinePending
	}
	return status
}
