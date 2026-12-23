package agent

import (
	"fmt"
	"slices"

	pb "example.com/app/shared/gen/protocolv1"
)

// write adds a line. It is on the disk before anything that follows from it is done.
func (a *Agent) write(l *Line) {
	l.N, l.AtMs = a.s.N+1, a.opt.Now()
	if l.Stay == "" {
		l.Stay = a.s.Stay
	}
	a.s.Read(l)
	if l.Kind == KindEnd {
		_, l.More = a.s.work()
		for _, c := range a.s.Calls {
			l.Waits = append(l.Waits, c.ID)
		}
	}
	a.lines = append(a.lines, *l)
}

func (a *Agent) then(do func()) { a.after = append(a.after, do) }

// settle does what there is to do, until there is nothing to do but wait.
func (a *Agent) settle() error {
	for a.err == nil && a.step() {
	}
	lines, after := a.lines, a.after
	a.lines, a.after = nil, nil
	if a.err == nil && len(lines) > 0 {
		a.err = a.disk.Append(lines)
	}
	if a.err == nil {
		a.err = a.ship()
	}
	for k := 0; k < len(after) && a.err == nil; k++ {
		after[k]()
	}
	return a.err
}

// ship sends the next lines that the project side does not have.
func (a *Agent) ship() error {
	if !a.online || a.sent == a.s.N || a.sent-a.stored >= window {
		return nil
	}
	lines, err := a.disk.Lines(a.sent, window)
	if err == nil {
		a.world.Ship(a.sent, lines)
		a.sent += uint64(len(lines))
	}
	return err
}

// step does the one thing that Next names, and says whether there may be more to do.
func (a *Agent) step() bool {
	if a.looking {
		return false
	}
	s, v, p := a.s, &a.v, &a.s.Program
	if s.InTurn {
		v.Idle = 0
	}
	v.Asks = len(a.waits)
	act := Next(s, v)
	switch act.Do {
	case Prepare:
		if a.asked {
			return false
		}
		a.asked = true
		a.then(func() { a.world.Prepare(s) })
	case Open:
		from := s.resume()
		v.Quiet, v.Reads = 0, a.opt.Reads(s.Harness)
		a.write(&Line{
			Kind: KindOpen, Box: a.box, Program: fmt.Sprintf("%s.p%d", s.Stay, s.Programs+1),
			Harness: s.Harness, Model: s.Model, Boot: a.opt.Boot, Session: from.ID, Upto: from.Upto,
		})
		a.start()
	case Give:
		v.Quiet, v.Handed = 0, nil
		text, known := "", p.Told > 0 && !p.Missed && !s.InTurn && len(s.Open) == 0
		if known {
			text = words(act.Items)
		}
		a.write(&Line{Kind: KindTurn, Program: p.ID, Takes: ids(act.Items)})
		if !known {
			text = a.told()
		}
		a.send(text)
	case Hand:
		if v.Handed == nil {
			v.Handed = map[string]bool{}
		}
		for _, i := range act.Items {
			v.Handed[i.ID] = true
			a.order(&Order{ID: "item:" + i.ID, Do: Send, Program: p.ID, Model: s.Model, Text: words([]Item{i})})
		}
	case Cut:
		v.Cutting, v.Cut = true, 0
		a.order(&Order{ID: "cut:" + s.Stop, Do: Interrupt, Program: p.ID, Heard: s.Rec})
	case Halt:
		a.halt()
	case Close:
		v.Closing, v.Cut, a.closing = true, 0, act
		a.order(&Order{ID: "kill:" + p.ID, Do: Kill, Program: p.ID})
	case Drop:
		v.Dropped = true
		a.shut()
	case Leave:
		a.write(&Line{Kind: KindLeft, Text: act.Why, Failed: act.Failed})
		a.shut()
	case Nothing, Wait:
		return false
	}
	return true
}

// halt ends a turn that no program has in hands, or that did not begin yet. The apps hear of it if there was something
// to see.
func (a *Agent) halt() {
	l := &Line{Kind: KindEnd, Outcome: Stopped, Takes: a.s.Drops}
	if a.s.overtaken() {
		l.Text = "a new message came first"
	}
	if !a.s.busy() {
		a.write(l)
		return
	}
	l.Event = a.event(fmt.Sprintf("halt:%d", a.s.N+1), &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: "interrupted"}}})
	a.write(l)
	a.write(&Line{Kind: KindEvent, Event: a.event("state", &pb.StreamEvent{Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: "idle"}}})})
}

func (a *Agent) event(id string, ev *pb.StreamEvent) *pb.StreamEvent {
	ev.Id, ev.TsMs = id, a.opt.Now()
	return ev
}

func (a *Agent) order(o *Order) { a.then(func() { a.world.Order(*o) }) }

func (a *Agent) start() {
	p := a.s.Program
	a.order(&Order{ID: "start:" + p.ID, Do: Start, Program: p.ID, Harness: p.Harness, Model: a.s.Model, Session: p.Session})
}

// turnID is the order that gives a turn.
func turnID(line uint64) string { return fmt.Sprintf("turn:%d", line) }

func (a *Agent) send(text string) {
	a.order(&Order{ID: turnID(a.s.Turn.Line), Do: Send, Program: a.s.Program.ID, Model: a.s.Model, Text: text})
}

// told is what the program is told at the start of the turn that runs, read from the whole journal.
func (a *Agent) told() string {
	log, err := a.disk.Lines(0, 0)
	if err != nil {
		a.err = err
		return ""
	}
	log = append(log, a.lines...)
	return Tell(log[:a.s.Turn.Line], a.opt.Room, a.opt.File)
}

func (a *Agent) reply(id string, was Answer) {
	delete(a.waits, id)
	a.order(&Order{ID: "reply:" + id, Do: Reply, Program: a.s.Program.ID, Call: id, Answer: was})
}

// call has one of our tools carried out, unless a stop dropped it in the meantime.
func (a *Agent) call(c Call) {
	c.Old = !a.heard[c.ID]
	a.then(func() {
		if slices.ContainsFunc(a.s.Calls, func(o Call) bool { return o.ID == c.ID }) {
			a.world.Call(c)
		}
	})
}

// shut ends the box, if there is one.
func (a *Agent) shut() {
	if a.box != "" {
		a.order(&Order{ID: "shut:" + a.box, Do: Shut})
	}
}

// leave tells that the stay is over, once the project side knows all of it.
func (a *Agent) leave() {
	if a.s.Left != "" && a.online && a.stored == a.s.N {
		a.then(func() { a.world.Left(a.s) })
	}
}
