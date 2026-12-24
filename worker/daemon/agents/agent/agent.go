package agent

import (
	"errors"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// Disk holds an agent's journal on the computer it is on.
type Disk interface {
	// Lines are those after one, in order, and at most that many of them unless most is 0.
	Lines(after uint64, most int) ([]Line, error)
	// Append returns once a power cut would not take the lines away: all of them or none.
	Append(lines []Line) error
	// Replace is an Append that puts the lines in the place of everything after one.
	Replace(after uint64, lines []Line) error
	// Stored is how far the project side has the journal, as far as this computer knows. It may have more.
	Stored() (uint64, error)
	SetStored(n uint64) error
}

// World is what an agent can have done. None of it waits or fails here: what comes of it is told to the agent once it is
// known, and after a restart it is asked for again, with the same id.
type World interface {
	Prepare(s *State)                // a box for the stay, then Ready
	Order(o Order)                   // to the keeper of the box; after a Shut comes Lost, whatever the keeper does
	Call(c Call)                     // of one of our tools, then Answered
	Ship(after uint64, lines []Line) // to the project side, then Stored
	Usage(after uint64, u *pb.Usage) // to the project side, between the lines up to one and those that follow
	Left(s *State)                   // the stay is over, and the project side has every line of it
}

// Options are what an agent is run with.
type Options struct {
	Limits Limits
	Boot   string                    // another one after this computer was started again
	Now    func() int64              // the time of day in milliseconds, for the lines
	Reads  func(harness string) bool // whether a harness reads in the middle of a turn
	Room   int                       // how much of a talk a program is told, in characters
	File   func(talk string) string  // keeps a talk that is longer in a file, and names it
	Idle   func() int64              // is asked for Limits.Idle whenever an agent may have nothing to do from then on, if set

	// Context is what a program with no session to go on with is told before anything else.
	Context string
	// Coordinates: the agent is a project's coordinator. It has no files and no goal, and need not answer what it hears.
	Coordinates bool
	// Script: the agent is a command. Each of its programs is given that as it is, and nothing else.
	Script bool
}

// ErrBehind: the project side has lines of this stay that this computer does not, as when its disk is an old copy. Only
// a new stay helps.
var ErrBehind = errors.New("the project has more of this agent's journal than its computer")

const (
	// window is how many lines are on their way to the project side at most.
	window = 512
	// nap is the most that a Tick counts for: what is more, the computer slept.
	nap = 10_000
)

// Agent is one agent on the computer it is on. It writes down what happens, does what Next says, and is called by one
// goroutine at a time. One that returned an error is of no use any more: Load reads the journal again.
type Agent struct {
	disk  Disk
	world World
	opt   Options

	s *State
	v Env
	// box is the one it has, looking that nobody said yet whether the last one is still there, asked that one is made.
	box            string
	looking, asked bool
	closing        Action
	waits          map[string]bool // calls and questions of the program without an answer
	heard          map[string]bool // calls that this Agent heard itself
	online         bool
	sent, stored   uint64

	lines []Line // read into the state and not on the disk yet
	after []func()
	err   error
}

func open(d Disk, w World, o *Options) *Agent {
	a := &Agent{disk: d, world: w, opt: *o, s: NewState(), waits: map[string]bool{}, heard: map[string]bool{}}
	a.v.Limits = o.Limits
	a.idle()
	return a
}

// idle has the time begin again that the agent has had nothing to do.
func (a *Agent) idle() {
	if a.v.Idle = 0; a.opt.Idle != nil {
		a.v.Limits.Idle = a.opt.Idle()
	}
}

// Load goes on with the stay that the journal is in. Nothing is done before Found or Lost says what is left of its box.
func Load(d Disk, w World, o *Options) (*Agent, error) {
	a := open(d, w, o)
	log, err := d.Lines(0, 0)
	if err != nil {
		return nil, err
	}
	a.read(log)
	a.looking = true
	a.stored, err = d.Stored()
	return a, err
}

func (a *Agent) read(log []Line) {
	for k := range log {
		a.s.Read(&log[k])
	}
}

// State is what the journal says now. It is only to be read.
func (a *Agent) State() *State { return a.s }

// Take is what was said to the agent. One that is over takes nothing: it stays with whoever says it, for the next stay.
func (a *Agent) Take(items ...Item) error {
	a.items(items)
	return a.settle()
}

func (a *Agent) items(items []Item) {
	for _, i := range items {
		if a.s.Left == "" && !a.s.Known[i.ID] {
			a.write(&Line{Kind: KindItem, Item: &i})
		}
	}
}

// Over says that the project side ended the stay, and why.
func (a *Agent) Over(why string) error {
	a.v.Over = why
	return a.settle()
}

// Ready is the answer to Prepare: a box, or why there cannot be one.
func (a *Agent) Ready(box, refused string) error {
	a.box, a.asked, a.v.Box, a.v.Refused = box, false, box != "", refused
	if a.s.Left != "" {
		a.shut()
	}
	return a.settle()
}

// Found says that the last box is still there, which calls and questions wait for an answer in it, and which orders its
// program has not read yet. What it wrote down until now has to be heard before. Orders that it may not have heard are
// given again: it does each of them once.
func (a *Agent) Found(box string, waits, unread []string) error {
	s := a.s
	a.box, a.looking, a.v.Box, a.v.Reads = box, false, true, a.opt.Reads(s.Harness)
	a.v.Handed = map[string]bool{}
	for _, order := range unread {
		if id, is := strings.CutPrefix(order, "item:"); is {
			a.v.Handed[id] = true
		}
	}
	clear(a.waits)
	for _, id := range waits {
		a.waits[id] = true
		if was, ok := s.Answers[id]; ok {
			a.reply(id, was)
		}
	}
	switch {
	case s.Program.Open && !s.Program.Up:
		a.start()
	case s.running() && !s.Turn.Read:
		a.send(a.told())
	case s.Left != "":
		a.shut()
	}
	return a.settle()
}

// Lost says that a box is gone, or that there never was one, and why. What it still wrote down has to be heard before.
func (a *Agent) Lost(box, why string) error {
	if !a.looking && box != a.box {
		return nil
	}
	a.box, a.looking, a.asked, a.v.Box = "", false, false, false
	if a.s.Program.Open {
		a.gone(&Line{Program: a.s.Program.ID}, why)
	}
	return a.settle()
}

// Answered says what came of a call. The turn may be over by then. A stay that is over takes no answer: the next one asks
// for it again.
func (a *Agent) Answered(id string, was Answer) error {
	for _, c := range a.s.Calls {
		if c.ID != id || a.s.Left != "" {
			continue
		}
		a.write(&Line{Kind: KindDid, Program: c.Program, Call: id, Text: was.Text, Failed: was.Failed, Pictured: len(was.Image) > 0})
		if p := a.s.Program; p.Open && p.ID == c.Program {
			a.reply(id, was)
		}
		break
	}
	return a.settle()
}

// Say is something the daemon has to say in the agent's stream. It is not the agent's own.
func (a *Agent) Say(ev *pb.StreamEvent) error {
	a.write(&Line{Kind: KindEvent, Event: ev})
	return a.settle()
}

// Tick says that so many milliseconds went by.
func (a *Agent) Tick(ms int64) error {
	ms = min(ms, nap)
	a.v.Quiet += ms
	a.v.Cut += ms
	a.v.Gone += ms
	a.v.Idle += ms
	a.v.Here += ms
	return a.settle()
}

// Online says that there is a new connection. What had no answer over the last one is sent again.
func (a *Agent) Online() error {
	a.online, a.sent = true, a.stored
	for k := 0; k < len(a.s.Calls) && a.s.Left == ""; k++ {
		a.call(a.s.Calls[k])
	}
	a.leave()
	return a.settle()
}

// Offline says that the connection is gone.
func (a *Agent) Offline() { a.online = false }

// Stored says that the project side has the journal up to a line, and that what waited there was taken. It can have less
// than before: what holds its records now may be a copy that is behind.
func (a *Agent) Stored(n uint64) error {
	a.v.Word = true
	switch {
	case a.err != nil || n == a.stored:
		return a.settle()
	case n > a.s.N:
		a.err = ErrBehind
		return a.err
	case n < a.stored:
		a.sent = n
	}
	a.stored, a.sent = n, max(n, a.sent)
	if a.err = a.disk.SetStored(n); a.err != nil {
		return a.err
	}
	a.leave()
	return a.settle()
}
