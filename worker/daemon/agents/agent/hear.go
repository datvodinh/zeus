package agent

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

// After is the last record of a box that the journal has. The keeper is asked for those that follow.
func (a *Agent) After(box string) uint64 {
	if a.s.Box != box {
		return 0
	}
	return a.s.Rec
}

// Heard is what happened in the box, in the order it did.
func (a *Agent) Heard(box string, records ...Record) error {
	for k := range records {
		if r := &records[k]; r.N > a.After(box) && a.s.Program.Open && r.Program == a.s.Program.ID {
			a.hear(&Line{Box: box, Rec: r.N, BoxMs: r.Ms, Program: r.Program}, r)
		}
	}
	return a.settle()
}

// hear writes the line of a record. A record that leads to none is heard again after a restart, and means the same then.
func (a *Agent) hear(l *Line, r *Record) {
	p := &a.s.Program
	a.v.Quiet = 0
	switch {
	case r.Event != nil:
		a.said(l, r.Event)
	case r.Usage != nil:
		a.world.Usage(a.s.N, r.Usage)
	case r.Session != "" && r.Session != p.Session:
		l.Kind, l.Session = KindSession, r.Session
		a.write(l)
	case r.Took != "":
		a.took(l, r.Took)
	case r.Call != nil:
		l.Kind, l.Call, l.Tool, l.Args = KindCall, r.Call.ID, r.Call.Tool, r.Call.Args
		a.write(l)
		a.waits[l.Call], a.heard[l.Call] = true, true
		a.call(a.s.Calls[len(a.s.Calls)-1])
	case r.Ask != "":
		a.waits[r.Ask] = true
	case r.Asked != "":
		delete(a.waits, r.Asked)
	case r.Did != "":
		a.did(l, r)
	case r.Ended:
		a.gone(l, r.Err)
	}
}

// said is an event of the program.
func (a *Agent) said(l *Line, ev *pb.StreamEvent) {
	s := a.s
	if s.Programs > 1 && ev.Id != "" && ev.GetSessionState() == nil {
		// Each program of the stay counts its turns from one.
		ev = proto.CloneOf(ev)
		ev.Id = fmt.Sprintf("p%d-%s", s.Programs, ev.Id)
	}
	l.Kind, l.Event = KindEvent, ev
	switch {
	case ev.GetTurnEnd() != nil && s.running() && (s.Turn.Read || !s.Program.Reads):
		a.end(l, ev)
		return
	case ev.GetSessionState().GetState() == "running" && !s.InTurn:
		l.Kind, l.Own = KindTurn, true
	}
	a.write(l)
}

// end is the end of the turn. One that is over without a word is given once more before that counts as a failure, and
// the apps do not hear of the first. A coordinator may have nothing to say.
func (a *Agent) end(l *Line, ev *pb.StreamEvent) {
	s, e := a.s, ev.GetTurnEnd()
	l.Kind, l.Takes, l.Outcome = KindEnd, s.Drops, Done
	reason := e.Reason
	switch blank := !s.Turn.Worked && e.OutputTokens == 0 && len(s.Open) > 0; {
	case reason == "interrupted", s.Stop != "" && (blank || reason == "error" || reason == "limited"):
		if l.Outcome, reason = Stopped, "interrupted"; s.overtaken() {
			l.Text = "a new message came first"
		}
	case reason == "limited":
		l.Outcome = Limited
	case reason == "error":
		l.Outcome = Failed
	case !blank || a.opt.Coordinates:
	case s.Empties == 0:
		l.Outcome, l.Event = Empty, nil
	default:
		l.Outcome, l.Text, reason = Failed, "it ended without a word", "error"
	}
	if reason != e.Reason {
		l.Event = proto.CloneOf(ev)
		l.Event.GetTurnEnd().Reason = reason
	}
	a.write(l)
	a.v.Cutting = false
	clear(a.waits)
	clear(a.heard)
}

// took: the program has read a text. One that it was handed too late for the turn begins a turn of its own.
func (a *Agent) took(l *Line, order string) {
	s := a.s
	if s.InTurn && order == turnID(s.Turn.Line) {
		l.Kind = KindTook
		a.write(l)
		return
	}
	for _, i := range s.Waiting {
		if order == "item:"+i.ID {
			l.Kind, l.Own, l.Takes = KindTook, !s.InTurn, []string{i.ID}
			if l.Own {
				l.Kind = KindTurn
			}
			delete(a.v.Handed, i.ID)
			a.write(l)
			return
		}
	}
}

// did: an order was carried out, or could not be.
func (a *Agent) did(l *Line, r *Record) {
	s := a.s
	switch {
	case r.Err == "" && r.Did == "start:"+s.Program.ID:
		l.Kind = KindUp
		a.write(l)
	case r.Err == "":
	case r.Did == turnID(s.Turn.Line), r.Did == "cut:"+s.Stop:
		a.v.Broken = r.Err
	case strings.HasPrefix(r.Did, "item:"):
		// It does not read in the middle of a turn after all.
		a.v.Reads = false
		delete(a.v.Handed, strings.TrimPrefix(r.Did, "item:"))
	}
}

// gone: the program is over. A step it was in the middle of does not end any more, so the app is told that it failed.
func (a *Agent) gone(l *Line, why string) {
	s, failed := a.s, true
	if a.v.Closing {
		why, failed = a.closing.Why, a.closing.Failed
	}
	if why == "" {
		why = "it ended"
	}
	if s.running() {
		for _, st := range s.Turn.Steps {
			ev := a.event(st.Id, proto.CloneOf(st))
			ev.GetToolCall().Status = "failed"
			a.write(&Line{Kind: KindEvent, Event: ev})
		}
	}
	l.Kind, l.Text, l.Failed = KindGone, why, failed
	a.write(l)
	a.v.Closing, a.v.Dropped, a.v.Cutting, a.v.Broken, a.v.Handed, a.v.Gone = false, false, false, "", nil, 0
	clear(a.waits)
}
