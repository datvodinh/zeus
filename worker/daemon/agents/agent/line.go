package agent

import (
	"encoding/json"

	pb "example.com/app/shared/gen/protocolv1"
)

// Item is one thing said to an agent. Whoever says it makes the id, so saying it twice is saying it once.
type Item struct {
	ID string `json:"id"`
	Do Do     `json:"do,omitempty"`
	// From is who the project side knows the sender to be, never what a text says of itself.
	From From   `json:"from,omitempty"`
	Text string `json:"text,omitempty"`
	// Now stops the turn that runs when the item comes.
	Now   bool   `json:"now,omitempty"`
	Model string `json:"model,omitempty"`
	// Context is how things stand, as the app says it with the item. It is told once and is no part of the talk.
	Context string `json:"context,omitempty"`
}

// Do is what an item asks for. An item without one is there to be read and acted on.
type Do string

const (
	// Stop ends the turn that runs, or else drops what the next one was about to do.
	Stop Do = "stop"
	// Model picks another model of the same harness, from the next turn on.
	Model Do = "model"
	// GoOn takes up again what a failed or a cut turn left open.
	GoOn Do = "go on"
	// Settle says that the work is over: the turn ends and nothing that was said before goes on.
	Settle Do = "settle"
	// Talk is what was said and done before the agent had a journal. There is nothing to do about it.
	Talk Do = "talk"
)

// From is a sender.
type From string

const (
	Human       From = "human"
	Coordinator From = "coordinator"
	Peer        From = "peer"
	System      From = "system"
)

// Outcome is how a turn ended. There is no other way for one to end.
type Outcome string

const (
	Done    Outcome = "done"
	Stopped Outcome = "stopped"
	Failed  Outcome = "failed"
	Limited Outcome = "limited"
	// Empty is a turn without a word or a step: it is given once more before that counts as a failure.
	Empty Outcome = "empty"
)

// Kind is what a line says.
type Kind string

const (
	KindStay    Kind = "stay"    // from here on the agent is on this computer, with this harness and model
	KindItem    Kind = "item"    // somebody said something to it
	KindOpen    Kind = "open"    // a program was started
	KindUp      Kind = "up"      // it runs
	KindSession Kind = "session" // it said what its own session is
	KindTurn    Kind = "turn"    // a turn began and took items
	KindTook    Kind = "took"    // the running turn was read, or took more items
	KindEvent   Kind = "event"   // the agent said or did something
	KindCall    Kind = "call"    // it called one of our tools
	KindDid     Kind = "did"     // and this came of it
	KindEnd     Kind = "end"     // the turn ended
	KindGone    Kind = "gone"    // the program is over
	KindLeft    Kind = "left"    // the stay is over
)

// Line is one line of an agent's journal. The project side sees its number, its stay, its event, More, Waits and what it
// shows as received; the rest is for the computer that has the agent.
type Line struct {
	N     uint64          `json:"-"`
	Stay  string          `json:"-"`
	Event *pb.StreamEvent `json:"-"`
	// More: the agent has something to do now.
	More bool `json:"-"`
	// Waits are the calls whose results the agent still wants when a turn ends: it goes on when one comes, and no one
	// waits for those of any other call that was made before.
	Waits []string `json:"-"`

	Kind Kind `json:"kind"`
	// AtMs is the time of day, for people who read a journal.
	AtMs int64 `json:"at,omitempty"`
	// Box and Rec name the keeper's record that led here, so a new daemon reads on after the last one. BoxMs is when
	// that was, by a clock of the box that nobody sets.
	Box   string `json:"box,omitempty"`
	Rec   uint64 `json:"rec,omitempty"`
	BoxMs int64  `json:"box_ms,omitempty"`

	Program  string `json:"program,omitempty"`
	Computer string `json:"computer,omitempty"`
	Harness  string `json:"harness,omitempty"`
	Model    string `json:"model,omitempty"`
	// Boot is another one after its computer was started again.
	Boot string `json:"boot,omitempty"`
	// Session is the program's own session; in a KindOpen line the one it goes on with, and Upto how far that knows. In a
	// KindStay line it is one from before the journal.
	Session string `json:"session,omitempty"`
	Upto    uint64 `json:"upto,omitempty"`

	Item  *Item    `json:"item,omitempty"`
	Takes []string `json:"takes,omitempty"`
	// Own is a turn the program began by itself.
	Own     bool    `json:"own,omitempty"`
	Outcome Outcome `json:"outcome,omitempty"`

	Call   string `json:"call,omitempty"`
	Tool   string `json:"tool,omitempty"`
	Args   string `json:"args,omitempty"`
	Text   string `json:"text,omitempty"`
	Failed bool   `json:"failed,omitempty"`
	// Pictured is an answer that had a picture. The picture is in no line.
	Pictured bool `json:"pictured,omitempty"`
	// Fresh is a stay whose computer has a session that knows more than the journal: it is not opened again.
	Fresh bool `json:"fresh,omitempty"`
}

// Wire is a line as the project side gets it: what that reads of it, and in the body the rest.
func (l *Line) Wire() (*pb.AgentLine, error) {
	body, err := json.Marshal(l)
	w := &pb.AgentLine{N: l.N, Run: l.Stay, Event: l.Event, Got: l.Got(), Body: body, More: l.More}
	if l.Kind == KindEnd {
		w.Over = &pb.AgentTurnOver{Waits: l.Waits}
	}
	return w, err
}

// Unwire puts a line together again.
func Unwire(w *pb.AgentLine) (Line, error) {
	l := Line{}
	err := json.Unmarshal(w.Body, &l)
	l.N, l.Stay, l.Event, l.More, l.Waits = w.N, w.Run, w.Event, w.More, w.GetOver().GetWaits()
	return l, err
}

// Got is the item that a line shows as received, or the call whose answer it does. Whoever said it is done with it then.
func (l *Line) Got() string {
	if l.Kind == KindItem {
		return l.Item.ID
	}
	if l.Kind == KindDid {
		return l.Call
	}
	return ""
}
