package agent

import pb "example.com/app/shared/gen/protocolv1"

// Verb is what a keeper is told to do.
type Verb string

const (
	Start     Verb = "start"     // a program
	Send      Verb = "send"      // a text to it: a turn, or something to read in the middle of one
	Interrupt Verb = "interrupt" // its running turn, which then ends with "interrupted"
	Reply     Verb = "reply"     // to a call of its
	Kill      Verb = "kill"      // the program
	Shut      Verb = "shut"      // the box, with everything in it
)

// Order is one thing a keeper is told to do. It does each id once.
type Order struct {
	ID      string `json:"id"`
	Do      Verb   `json:"do"`
	Program string `json:"program,omitempty"`
	Harness string `json:"harness,omitempty"`
	// Model is the one a program starts with, or has to change to before a text.
	Model   string `json:"model,omitempty"`
	Session string `json:"session,omitempty"`
	Text    string `json:"text,omitempty"`
	Call    string `json:"call,omitempty"`
	Answer  Answer `json:"answer,omitzero"`
	// Heard is the last record that the daemon knew: an Interrupt is for the turn that ran then, and not for one that
	// began since.
	Heard uint64 `json:"heard,omitempty"`
}

// Answer is what came of a call.
type Answer struct {
	Text   string `json:"text,omitempty"`
	Failed bool   `json:"failed,omitempty"`
	Image  []byte `json:"image,omitempty"`
}

// Record is one thing that happened in a box, by its number there and the milliseconds since the box was made. One field
// beside those and Program is set.
type Record struct {
	N       uint64
	Ms      int64
	Program string

	Event   *pb.StreamEvent
	Usage   *pb.Usage
	Session string
	// Took is an order whose text the program has read now.
	Took string
	// Call is a call of one of our tools that waits for a Reply.
	Call *Call
	// Ask is any other question that waits for one (may this step happen, may this host be reached), Asked its end.
	Ask, Asked string
	// Did is an order that was carried out, or was not (Err).
	Did string
	// Ended says that the program is over.
	Ended bool
	Err   string
}

// Call is a call of one of our tools. Its id is this program's own.
type Call struct {
	ID   string `json:"id"`
	Tool string `json:"tool"`
	Args string `json:"args,omitempty"`
	// Program made it, Line shows it, and Old says that this daemon did not hear it itself: whether it was carried out
	// is for the project side to say. Promised is one whose program is gone: the next was told that its result comes as
	// a message.
	Program  string `json:"-"`
	Line     uint64 `json:"-"`
	Old      bool   `json:"-"`
	Promised bool   `json:"-"`
}
