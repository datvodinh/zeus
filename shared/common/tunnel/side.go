package tunnel

import "example.com/app/shared/db/gen/store"

// KindSideCall is the control side asking the project side on a computer to read or change something of a project
// it holds, when a sign-in, a secret or the list of your computers needs it: body is a SideCall as JSON, the answer
// a SideReply.
const KindSideCall = "side.call"

// What a SideCall asks for.
const (
	// SideThread reads a thread's row.
	SideThread = "thread.get"
	// SideThreadState sets a thread's state, reason and fix, and tells the apps.
	SideThreadState = "thread.state"
	// SideThreadSignIn sets the sign-in a thread waits for, and tells the apps.
	SideThreadSignIn = "thread.sign_in"
	// SideCancelRevoked stops a run whose secret was taken back.
	SideCancelRevoked = "run.cancel_revoked"
	// SideReplacePaused places paused threads again.
	SideReplacePaused = "paused.replace"
	// SideMachineRuns counts the runs going on a computer and says when it last ran one.
	SideMachineRuns = "machine.runs"
	// SideProjectMessage hands the coordinator of Project a message from the coordinator of another of your
	// projects (From, FromName, Text).
	SideProjectMessage = "project.message"
	// SideStandbyStays keeps here each project this computer runs as the standby of Machine, which was removed:
	// such a project stops waiting to go back.
	SideStandbyStays = "standby.stays"
	// SideConnectionDisallow revokes Thread's approval of the connection Text and stops its run (connectors D26).
	SideConnectionDisallow = "connection.disallow"
	// SideScheduleDropConnection removes the connection Text from the schedules of Project (Delete Connection).
	SideScheduleDropConnection = "schedule.drop_connection"
)

// SideCall is one question or change.
type SideCall struct {
	Op      string `json:"op"`
	Thread  string `json:"thread,omitempty"`
	Run     string `json:"run,omitempty"`
	Machine string `json:"machine,omitempty"`
	State   string `json:"state,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Fix     string `json:"fix,omitempty"`
	SignIn  string `json:"sign_in,omitempty"`
	// A message between coordinators (SideProjectMessage).
	Project  string `json:"project,omitempty"`
	From     string `json:"from,omitempty"`
	FromName string `json:"from_name,omitempty"`
	Text     string `json:"text,omitempty"`
}

// SideReply is its answer: the thread as it is now, or the count and time for SideMachineRuns.
type SideReply struct {
	Thread *store.Thread `json:"thread,omitempty"`
	Runs   int           `json:"runs,omitempty"`
	LastMs int64         `json:"last_ms,omitempty"`
}
