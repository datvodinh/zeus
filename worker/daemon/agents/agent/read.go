package agent

import (
	"slices"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// Program is a harness program as the journal knows it. Its id is unique in all journals.
type Program struct {
	ID, Box, Harness string
	Open, Up         bool
	// Told is the line of the last turn it was given, and Missed that something happened since that it did not hear of.
	Told   uint64
	Missed bool
	// Worked: it said or did something. Reads: it says when it has read a text.
	Worked, Reads bool
	// Session is its own session. One that was Resumed knew the journal up to Upto when the program was opened, and
	// maybe more. Loose is as in Session.
	Session        string
	Resumed, Loose bool
	Upto           uint64
}

// Turn is the last turn that began. One that was cut goes on in the next program and stays the same turn.
type Turn struct {
	Line    uint64
	Program string
	Own     bool
	Read    bool // its program said so
	Worked  bool // its program said or did something in it
	// Steps are those that began and did not end.
	Steps []*pb.StreamEvent
}

// Session is what a harness keeps of the talk itself, on one computer, up to a line of the journal. A Loose one may also
// hold words that are in no line, since its program ended in the middle of something.
type Session struct {
	ID    string
	Upto  uint64
	Loose bool
}

// Mark says that the program knew everything up to a line, and when, by the clock of its box.
type Mark struct {
	Ms int64
	N  uint64
}

// Spot is a line in which a program said or did something, and the computer whose folder has what came of it.
type Spot struct {
	N  uint64
	On string
}

// unsure is how much of a session may be missing at its end, in milliseconds. A harness writes it a little after the
// fact, and a power cut takes from any file what was written less than half a minute before.
const unsure = minute

// State is what a journal says. Only Read changes it.
type State struct {
	N               uint64
	Stay, Computer  string
	Left            Outcome // of the stay, "" while it lasts
	Reason          string  // why it is over
	Harness, Model  string
	Programs        int // opened in this stay
	Waiting         []Item
	Open            []Item // taken by the turn that runs, or by one that did not come to its end
	Known           map[string]bool
	InTurn          bool
	Turn            Turn
	Stop            string   // the item that ends the running turn
	Drops           []string // what else it leaves undone
	Rest            bool     // the last turn failed: what it left open waits until somebody says something
	Limited         bool     // the last turn met a usage limit: what it left open waits for the next stay
	Program         Program
	Marks           []Mark             // of its last minute, the last one of all at the end
	Cuts            int                // programs lost in the running turn
	Blanks, Empties int                // programs, and turns, in a row that came to nothing
	Why             string             // the last program ended, or the last turn failed
	Did, Ended      Spot               // the last one of all, and of the turns that are over
	Sessions        map[string]Session // by computer and harness
	Given           string             // the session that is from before the journal
	Calls           []Call             // of the running turn and those promised, without an answer yet
	Answers         map[string]Answer  // to calls of the running turn, for a program that may not have heard them
	Box             string             // the box whose records led to the last lines, and how far
	Rec             uint64
}

// NewState is the state of an empty journal.
func NewState() *State {
	return &State{Known: map[string]bool{}, Sessions: map[string]Session{}, Answers: map[string]Answer{}}
}

// Read adds the next line.
func (s *State) Read(l *Line) {
	s.N = l.N
	if l.Box != "" {
		if l.Box != s.Box {
			s.Box, s.Rec = l.Box, 0
		}
		s.Rec = max(s.Rec, l.Rec)
	}
	p := &s.Program
	switch l.Kind {
	case KindStay:
		s.arrive(l)
	case KindItem:
		s.item(*l.Item)
	case KindOpen:
		s.Programs, s.Marks = s.Programs+1, nil
		*p = Program{ID: l.Program, Box: l.Box, Harness: l.Harness, Open: true, Session: l.Session, Upto: l.Upto}
		if l.Session != "" {
			p.Resumed, p.Loose = true, s.Sessions[s.at(l.Harness)].Loose
		}
	case KindUp:
		p.Up = true
	case KindSession:
		if p.Session != "" && l.Session != p.Session {
			// It has another one than it was opened with, so nobody can say what that knows.
			p.Resumed, p.Loose, p.Told, p.Upto = false, false, 0, 0
		}
		p.Session = l.Session
	case KindTurn:
		if !s.InTurn {
			s.Turn = Turn{}
		}
		s.Turn.Line, s.Turn.Program, s.Turn.Own, s.Turn.Read, s.Turn.Worked = l.N, l.Program, l.Own, l.Own, false
		s.InTurn, s.Rest = true, false
		if !l.Own {
			p.Told, p.Missed = l.N, false
		}
		s.take(l.Takes)
		for k := range s.Calls {
			s.Calls[k].Promised = s.Calls[k].Promised || s.Calls[k].Program != l.Program
		}
	case KindTook:
		p.Reads, s.Turn.Read = true, true
		s.take(l.Takes)
	case KindEvent:
		if l.Program != "" {
			s.event(l.Event)
		}
	case KindCall:
		s.Calls = append(s.Calls, Call{ID: l.Call, Tool: l.Tool, Args: l.Args, Program: l.Program, Line: l.N})
		s.worked()
	case KindDid:
		s.did(l)
	case KindEnd:
		s.end(l)
	case KindGone:
		if l.Program == p.ID && p.Open {
			s.gone(l)
		}
	case KindLeft:
		s.Reason, s.Left = l.Text, Done
		if l.Failed {
			s.Left = Failed
		}
	}
	if p.Open && l.Program == p.ID && l.Rec > 0 && p.Told > 0 && !p.Missed && (s.Turn.Read || !p.Reads) {
		s.mark(l)
	}
}

// mark keeps the last line and one or two for each second before it, as far back as a session may lack things.
func (s *State) mark(l *Line) {
	if k := len(s.Marks); k > 1 && l.BoxMs < s.Marks[k-2].Ms+1000 {
		s.Marks = s.Marks[:k-1]
	}
	s.Marks = append(s.Marks, Mark{l.BoxMs, l.N})
	for len(s.Marks) > 1 && s.Marks[1].Ms <= l.BoxMs-unsure {
		s.Marks = s.Marks[1:]
	}
}

// settle keeps the session of a program that is over, with what that is sure to have. Unless the program ended because
// we chose so, it is counted from the last that was heard of it.
func (s *State) settle(l *Line) {
	p, at := &s.Program, s.at(s.Program.Harness)
	loose := l.Failed || s.InTurn || len(s.Waiting) > 0
	if !p.Worked || p.Session == "" {
		if was := s.Sessions[at]; p.Told > 0 && was.ID != "" && was.ID == p.Session {
			was.Loose = was.Loose || loose
			s.Sessions[at] = was
		}
		return
	}
	upto, end := p.Upto, l.BoxMs
	if k := len(s.Marks); k > 0 && (l.Failed || l.Rec == 0) {
		end = s.Marks[k-1].Ms
	}
	for _, m := range s.Marks {
		if m.Ms <= end-unsure {
			upto = max(upto, m.N)
		}
	}
	s.Sessions[at] = Session{ID: p.Session, Upto: upto, Loose: loose}
}

func (s *State) at(harness string) string { return s.Computer + "/" + harness }

// wasThere says that the program goes on with a session that knows what was before the journal.
func (s *State) wasThere() bool {
	return s.Program.Resumed && s.Program.Session == s.Given
}

func (s *State) arrive(l *Line) {
	if s.Program.Open {
		s.gone(&Line{Text: "its computer went away", Failed: true})
	}
	if l.Harness != s.Harness {
		s.Cuts = 0
	}
	if l.Stay != s.Stay {
		s.Programs = 0 // one that begins again, on a computer that lost its journal, has none of its programs twice
	}
	s.Stay, s.Computer, s.Harness, s.Model = l.Stay, l.Computer, l.Harness, l.Model
	s.Left, s.Rest, s.Limited = "", false, false
	s.Blanks, s.Program, s.Marks, s.Box, s.Rec = 0, Program{}, nil, "", 0
	if l.Fresh {
		for k := range s.Sessions {
			if strings.HasPrefix(k, s.at("")) {
				delete(s.Sessions, k)
			}
		}
	}
	if l.Session != "" {
		s.Given, s.Sessions[s.at(l.Harness)] = l.Session, Session{ID: l.Session}
	}
}

func (s *State) item(i Item) {
	if s.Known[i.ID] {
		return
	}
	s.Known[i.ID] = true
	if i.From != System {
		s.Cuts, s.Blanks, s.Empties = 0, 0, 0
	}
	switch i.Do {
	case Model:
		s.Model = i.Model
	case Stop, Settle:
		if i.Do == Settle || !s.InTurn {
			s.Drops = ids(s.Waiting)
		}
		if s.busy() || len(s.Calls) > 0 {
			s.Stop = i.ID
		}
	default:
		if i.Now && s.InTurn && s.Stop == "" {
			s.Stop = i.ID
		}
		s.Waiting = append(s.Waiting, i)
	}
}

// busy says that a turn runs, or that something waits for one.
func (s *State) busy() bool { return s.InTurn || len(s.Open)+len(s.Waiting) > 0 }

func (s *State) take(taken []string) {
	for _, id := range taken {
		if k := slices.IndexFunc(s.Waiting, func(i Item) bool { return i.ID == id }); k >= 0 {
			s.Open = append(s.Open, s.Waiting[k])
			s.Waiting = slices.Delete(s.Waiting, k, k+1)
		}
	}
}

// worked: the program has read its turn by now, or it could not have said or done anything.
func (s *State) worked() {
	s.Turn.Worked, s.Program.Worked, s.Blanks = true, true, 0
	s.Did = Spot{s.N, s.Computer}
}

func (s *State) event(ev *pb.StreamEvent) {
	switch {
	case strings.TrimSpace(ev.GetAgentMessage().GetText()+ev.GetThought().GetText()) != "", ev.GetPlan() != nil:
		s.worked()
	case ev.GetToolCall() != nil:
		s.worked()
		t := &s.Turn
		k := slices.IndexFunc(t.Steps, func(o *pb.StreamEvent) bool { return o.Id == ev.Id })
		switch over := finished(ev.GetToolCall()); {
		case k < 0 && !over:
			t.Steps = append(t.Steps, ev)
		case k >= 0 && over:
			t.Steps = slices.Delete(t.Steps, k, k+1)
		case k >= 0:
			t.Steps[k] = ev
		}
	}
}

func finished(t *pb.ToolCall) bool { return t.Status == "completed" || t.Status == "failed" }

// did: a call has its answer. One that was promised comes like anything else that is said to the agent.
func (s *State) did(l *Line) {
	k := slices.IndexFunc(s.Calls, func(c Call) bool { return c.ID == l.Call })
	if k < 0 {
		return
	}
	c := s.Calls[k]
	s.Calls = slices.Delete(s.Calls, k, k+1)
	switch p := s.Program; {
	case c.Promised:
		s.Waiting = append(s.Waiting, Item{ID: lateID(c.ID), From: System, Text: lateAnswer(c, l)})
	case p.ID == c.Program && p.Open:
		s.Answers[c.ID] = answer(l)
	}
}

// answer is what a line says came of a call.
func answer(l *Line) Answer {
	a := Answer{Text: l.Text, Failed: l.Failed}
	if l.Pictured {
		a.Text = strings.TrimSpace(a.Text + "\n(The picture of it is lost. Take another one if you need it.)")
	}
	return a
}

// end: nobody waits any more for the answer to a call of a turn that is over, unless it was promised. A stop drops those
// too, also when the turn came to its own end first, but a message that only wanted to be first does not. The program
// has not heard of what a stop dropped, or of a turn that it did not end itself.
func (s *State) end(l *Line) {
	stopped := s.Stop != "" && !s.overtaken()
	broken := stopped && slices.ContainsFunc(s.Calls, func(c Call) bool { return c.Promised })
	s.Program.Missed = s.Program.Missed || l.Program == "" || len(l.Takes) > 0 || broken
	s.Calls = slices.DeleteFunc(s.Calls, func(c Call) bool { return !c.Promised || stopped })
	s.take(l.Takes)
	s.InTurn, s.Stop, s.Drops, s.Cuts = false, "", nil, 0
	s.Answers, s.Turn.Steps = map[string]Answer{}, nil
	s.Ended = s.Did
	s.Rest, s.Limited = l.Outcome == Failed, l.Outcome == Limited
	switch l.Outcome {
	case Done, Stopped:
		s.Open, s.Empties = nil, 0
	case Empty:
		s.Empties++
	case Failed:
		s.Why, s.Empties = l.Text, 0
	case Limited:
	}
}

// overtaken: what stops the turn is a message that wants to be first.
func (s *State) overtaken() bool { return has(s.Waiting, s.Stop) }

// gone: the program is over. Failed is one that ended by itself or had to be ended, and not because of a choice.
func (s *State) gone(l *Line) {
	s.settle(l)
	p := &s.Program
	p.Open, s.Turn.Steps, s.Answers, s.Why = false, nil, map[string]Answer{}, l.Text
	if !l.Failed {
		return
	}
	if !p.Worked {
		s.Blanks++
	}
	if s.InTurn {
		s.Cuts++
	}
}

func has(items []Item, id string) bool { return slices.Contains(ids(items), id) }

func ids(items []Item) []string {
	out := make([]string, len(items))
	for k, i := range items {
		out[k] = i.ID
	}
	return out
}

// Work is the line that the work folder here is to be saved after: the last one in which something was done, once its
// turn is over or the stay is. It is 0 when that was on another computer.
func (s *State) Work() uint64 {
	last := s.Ended
	if s.Left != "" {
		last = s.Did
	}
	if last.On != s.Computer {
		return 0
	}
	return last.N
}

// Lacks says that a folder which another computer saved after a line lacks something of the turns that are over.
func (s *State) Lacks(line uint64) bool { return s.Ended.On != s.Computer && line < s.Ended.N }
