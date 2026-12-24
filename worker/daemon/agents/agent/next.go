package agent

import (
	"fmt"
	"slices"
)

// Limits are how long an agent waits for what may never come, in milliseconds. Save is for whoever keeps its folder.
type Limits struct {
	Start int64 // for a program to say that it runs
	Quiet int64 // for a word in the middle of a turn: a model can think for many minutes and say nothing
	Step  int64 // the same while a step of its runs
	Cut   int64 // for a turn to end once it was interrupted
	End   int64 // for a program to be over once it was told to end
	Hand  int64 // for a program to go on by itself with what it was handed
	Idle  int64 // for something to do, before the stay ends
	Word  int64 // for the project side to say what was said meanwhile, before the next daemon starts a program
	Save  int64 // for the end of a turn, before the folder is saved in the middle of it
}

const minute = 60_000

// Usual are the limits outside of tests.
var Usual = Limits{Start: 5 * minute, Quiet: 30 * minute, Step: 180 * minute, Cut: minute / 4, End: minute, Hand: minute / 6, Idle: 10 * minute, Word: minute / 6, Save: 5 * minute}

// MaxBlanks is how many programs in a row may end before a word until the agent fails; MaxCuts how many may be lost in
// one turn, so that a program that dies of its work does not do so forever.
const (
	MaxBlanks = 3
	MaxCuts   = 6
)

// pause is how long to wait after so many programs in a row were lost. The first is replaced at once.
func pause(lost int) int64 {
	if lost < 2 {
		return 0
	}
	return min(minute/2, int64(500)<<min(2*(lost-2), 6))
}

// Env is what a decision may know beside the journal. Its times count while the computer is awake.
type Env struct {
	Limits  Limits
	Over    string          // the project side ended the stay, and why
	Refused string          // no box can be made here, and why
	Box     bool            // there is one
	Closing bool            // the program was told to end
	Dropped bool            // and did not, so its box was told to
	Broken  string          // it did not take an order, and why
	Reads   bool            // it reads in the middle of a turn
	Handed  map[string]bool // and what it got then and has not read yet
	Asks    int             // how many of its questions and calls wait for us
	Cutting bool
	Quiet   int64 // since its last word
	Cut     int64 // since its turn was interrupted, or it was told to end
	Gone    int64 // since the last one was over
	Idle    int64 // since the last turn
	Word    bool  // the project side has said what waits there
	Here    int64 // since the journal was read
}

// Deed is what Next can name.
type Deed string

const (
	Nothing Deed = "nothing"
	Wait    Deed = "wait"    // and ask again after In
	Prepare Deed = "prepare" // a box
	Open    Deed = "open"    // a program
	Give    Deed = "give"    // it a turn
	Hand    Deed = "hand"    // it something in the middle of one
	Cut     Deed = "cut"     // its turn
	Halt    Deed = "halt"    // a turn that no program has in hands
	Close   Deed = "close"   // the program
	Drop    Deed = "drop"    // the box, since the program in it does not end
	Leave   Deed = "leave"   // this computer
)

// Action is the one thing to do now. Once it is done the journal or the Env is another, and Next is asked again.
type Action struct {
	Do     Deed
	Why    string
	Items  []Item
	In     int64
	Failed bool
}

// Next names it. Nothing else decides.
func Next(s *State, v *Env) Action {
	p := &s.Program
	running := s.running()
	switch {
	case s.Stay == "" || s.Left != "":
		return Action{Do: Nothing, Why: "the agent is not on this computer"}
	case p.Open && v.Dropped:
		return Action{Do: Nothing, Why: "the last box ends"}
	case p.Open && v.Closing && v.Cut >= v.Limits.End:
		return Action{Do: Drop}
	case p.Open && v.Closing:
		return Action{Do: Wait, Why: "the last program ends", In: v.Limits.End - v.Cut}
	case s.Stop != "" && !running:
		return Action{Do: Halt, Why: "it was stopped"}
	case v.Over != "" && p.Open:
		return Action{Do: Close, Why: v.Over}
	case v.Over != "":
		return Action{Do: Leave, Why: v.Over}
	case p.Open && v.Broken != "":
		return Action{Do: Close, Why: v.Broken, Failed: true}
	case p.Open && v.dropped(s):
		return Action{Do: Close, Why: "what it was handed is not wanted any more"}
	case p.Open && !p.Up && v.Quiet >= v.Limits.Start:
		return Action{Do: Close, Why: "it did not start", Failed: true}
	case p.Open && !p.Up:
		return Action{Do: Nothing, Why: "the program starts"}
	case running:
		return during(s, v)
	case p.Open && len(v.Handed) > 0 && v.Quiet < v.Limits.Hand:
		return Action{Do: Wait, Why: "it goes on by itself with what it was handed", In: v.Limits.Hand - v.Quiet}
	case p.Open && len(v.Handed) > 0:
		// Given once more, it could be done twice: a program that is slow may still go on with it.
		return Action{Do: Close, Why: "it did not go on with what it was handed", Failed: true}
	}
	more := s.More()
	switch {
	case !more && p.Open && v.Idle >= v.Limits.Idle:
		return Action{Do: Close, Why: "idle"}
	case !more && !p.Open && (len(s.Calls) == 0 || v.Idle >= v.Limits.Idle):
		// Without a program there is nothing to come back to, unless a result is still to come.
		return Action{Do: Leave, Why: "idle"}
	case !more:
		return Action{Do: Wait, Why: "nothing to do", In: v.Limits.Idle - v.Idle}
	case p.Open:
		return Action{Do: Give, Items: s.work()}
	case v.Refused != "":
		return Action{Do: Leave, Failed: true, Why: "could not start " + s.Harness + ": " + v.Refused}
	case s.Blanks >= MaxBlanks:
		return Action{Do: Leave, Failed: true, Why: "could not start " + s.Harness + ": " + s.Why}
	case s.Cuts >= MaxCuts:
		return Action{Do: Leave, Failed: true, Why: fmt.Sprintf("%s ended %d times in one turn: %s", s.Harness, s.Cuts, s.Why)}
	case v.Gone < pause(max(s.Blanks, s.Cuts)):
		return Action{Do: Wait, Why: s.Harness + " is tried again: " + s.Why, In: pause(max(s.Blanks, s.Cuts)) - v.Gone}
	case !v.Box:
		return Action{Do: Prepare, Why: "there is work"}
	case !v.Word && v.Here < v.Limits.Word:
		// Later it would come in the middle of a turn, and not every harness reads it there.
		return Action{Do: Wait, Why: "what was said meanwhile comes first", In: v.Limits.Word - v.Here}
	}
	return Action{Do: Open, Why: "there is work"}
}

// during is Next while a program has the turn in hands.
func during(s *State, v *Env) Action {
	limit := v.Limits.Quiet
	if len(s.Turn.Steps) > 0 {
		limit = v.Limits.Step
	}
	switch {
	case s.Stop != "" && !v.Cutting:
		return Action{Do: Cut, Why: "it was stopped"}
	case s.Stop != "" && v.Cut >= v.Limits.Cut:
		return Action{Do: Close, Why: "it did not stop", Failed: true}
	case s.Stop != "":
		return Action{Do: Wait, Why: "the turn is being stopped", In: v.Limits.Cut - v.Cut}
	case v.Asks == 0 && v.Quiet >= limit:
		return Action{Do: Close, Why: fmt.Sprintf("it said nothing for %d minutes", v.Quiet/minute), Failed: true}
	}
	if v.Reads && s.Program.Reads {
		if fresh := slices.DeleteFunc(slices.Clone(s.Waiting), func(i Item) bool { return v.Handed[i.ID] }); len(fresh) > 0 {
			return Action{Do: Hand, Items: fresh}
		}
	}
	return Action{Do: Nothing, Why: "working"}
}

// dropped: a stop dropped a text that the program has in hands. It would go on with that by itself.
func (v *Env) dropped(s *State) bool {
	for id := range v.Handed {
		if !has(s.Waiting, id) {
			return true
		}
	}
	return false
}

// running says that the open program has the turn in hands.
func (s *State) running() bool {
	return s.InTurn && s.Program.Open && s.Turn.Program == s.Program.ID
}

// More says that there is something to do.
func (s *State) More() bool {
	return !s.Limited && (s.InTurn || len(s.Waiting) > 0 || len(s.Open) > 0 && !s.Rest)
}

// work is what the next turn takes: what one that did not come to its end had taken, then what waits.
func (s *State) work() []Item { return append(slices.Clone(s.Open), s.Waiting...) }

// resume is the session the next program goes on with. After a program that came to nothing it does without, in case
// that was what was wrong.
func (s *State) resume() Session {
	if s.Blanks > 0 {
		return Session{}
	}
	return s.Sessions[s.at(s.Harness)]
}
