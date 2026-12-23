package agent

import (
	"fmt"
	"slices"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// box is a keeper with the program it has. Its records are in a file and outlive it.
type box struct {
	c        *pc
	id, stay string
	live     bool
	hung     bool // it does nothing any more
	born     int64
	did      map[string]bool
	recs     []Record
	ended    uint64 // the last turn
	ear      int    // the daemon that hears it
	sent     int    // what that one has heard
	kicked   bool
	p        *program
	waits    map[string]bool
}

func (b *box) waiting() (ids []string) {
	for id := range b.waits {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func (b *box) unread() (orders []string) {
	if b.p != nil && b.p.alive {
		for _, o := range b.p.unread {
			orders = append(orders, o.ID)
		}
	}
	return orders
}

func (b *box) record(r *Record) {
	if b.hung {
		// Nobody reads what the program says, so that it waits for ever.
		b.p.hung = true
		return
	}
	r.N, r.Ms = uint64(len(b.recs))+1, b.c.w.now-b.born
	if ev := r.Event; ev != nil {
		b.c.w.say("  %s says %s %s%s%s%s", r.Program, ev.Id, ev.GetAgentMessage().GetText(), ev.GetToolCall().GetStatus(), ev.GetTurnEnd().GetReason(), ev.GetSessionState().GetState())
	} else {
		b.c.w.say("  %s: took %q did %q ended %v %s", r.Program, r.Took, r.Did, r.Ended, r.Err)
	}
	b.recs = append(b.recs, *r)
	if r.Event.GetTurnEnd() != nil {
		b.ended = r.N
	}
	b.kick()
}

// kick tells the daemon about new records, a few at a time.
func (b *box) kick() {
	if b.kicked || b.hung || b.sent >= len(b.recs) || b.ear != b.c.run {
		return
	}
	b.kicked = true
	ear := b.ear
	b.c.in(b.c.w.some(0, 40), func() {
		if b.kicked = false; ear != b.c.run {
			b.kick()
			return
		}
		if b.c.a == nil || b.c.a.State().Stay != b.stay {
			return
		}
		from := b.sent
		b.sent = len(b.recs)
		b.c.did(b.c.a.Heard(b.id, b.recs[from:]...))
	})
}

// end ends the keeper, and its program with it.
func (b *box) end() {
	if b.live {
		b.live = false
		if b.p != nil {
			b.p.gone()
		}
	}
}

// forgets: a power cut takes the last moment of its file, and what the steps did that began in it. The journal has most
// of it by then.
func (b *box) forgets(ms int64) {
	has, keep := uint64(0), len(b.recs)
	for _, l := range b.c.disk.lines {
		if l.Box == b.id {
			has = max(has, l.Rec)
		}
	}
	for keep > 0 && b.recs[keep-1].Ms > b.c.w.now-b.born-ms {
		keep--
	}
	for _, r := range b.recs[keep:] {
		if t := r.Event.GetToolCall(); r.N > has && t.GetStatus() == "in_progress" {
			delete(b.c.files, keyIn(t.GetTool().GetInputJson()))
		}
	}
	b.recs = b.recs[:keep]
}

// killed: the keeper is gone and its daemon notices.
func (b *box) killed() {
	b.end()
	b.c.here(b.c.w.some(10, 5000), func() { b.c.lost(b, "its keeper was killed") })
}

// take carries out an order, each once.
func (b *box) take(o *Order) {
	if b.did[o.ID] {
		return
	}
	b.did[o.ID] = true
	w := b.c.w
	if o.Do != Start && (b.p == nil || b.p.id != o.Program || !b.p.alive) {
		return
	}
	switch o.Do {
	case Start:
		if b.p != nil && b.p.alive {
			w.fail("%s starts while %s runs", o.Program, b.p.id)
		}
		b.p = &program{b: b, w: w, id: o.Program, harness: o.Harness, alive: true}
		b.c.in(w.some(50, 3000), func() { b.p.start(o) })
	case Send:
		b.p.hear(o)
	case Interrupt:
		if b.ended <= o.Heard {
			b.p.interrupt()
		}
	case Reply:
		delete(b.waits, o.Call)
		b.p.answered(o.Call, o.Answer)
	case Kill:
		p := b.p
		b.c.in(w.some(1, 3000), func() { p.die("killed") })
	case Shut:
	}
}

// program is a harness with its model.
type program struct {
	b           *box
	w           *world
	id, harness string
	alive, hung bool
	s           *session
	mind        *mind
	turns       int
	inTurn      bool
	unread      []*Order
	act         int // grows with every turn and cut: what was under way before does not happen
	n           int
	calls       map[string]func(Answer)
	failing     string
}

func (p *program) later(ms int64, do func()) {
	act := p.act
	p.b.c.in(ms, func() {
		if p.alive && !p.hung && p.act == act {
			do()
		}
	})
}

func (p *program) note(f *fact) {
	f.at = p.w.now
	p.s.facts = append(p.s.facts, *f)
	p.mind.take(f)
}

func (p *program) out(id string, ev *pb.StreamEvent) {
	ev.Id = id
	p.b.record(&Record{Program: p.id, Event: ev})
}

func (p *program) state(s string) {
	p.out("state", &pb.StreamEvent{Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: s}}})
}

func (p *program) start(o *Order) {
	c := p.b.c
	if !p.alive {
		return
	}
	if c.blanks > 0 {
		c.blanks--
		p.die(errFull.Error())
		return
	}
	p.s = c.homes[o.Harness+"/"+o.Session]
	switch {
	case p.s != nil:
	case o.Session != "" && o.Harness == "claude-code":
		p.die("no conversation found")
		return
	default:
		p.w.n++
		p.s = &session{id: fmt.Sprintf("s%d", p.w.n)}
		c.homes[o.Harness+"/"+p.s.id] = p.s
	}
	p.mind, p.calls = p.s.mind(), map[string]func(Answer){}
	if p.harness != "claude-code" {
		p.b.record(&Record{Program: p.id, Session: p.s.id})
	}
	p.b.record(&Record{Program: p.id, Did: o.ID})
	p.idle()
}

// die ends the program. It loses the last things it did not write down.
func (p *program) die(why string) {
	if p.alive {
		p.gone()
		p.b.record(&Record{Program: p.id, Ended: true, Err: why})
	}
}

func (p *program) gone() {
	p.alive = false
	clear(p.b.waits)
	if p.s != nil {
		p.s.loses(p.w.now - p.w.some(0, 2000))
	}
}

// hear is a text. One that comes in the middle of a turn waits for a moment to read it, or for the next turn.
func (p *program) hear(o *Order) {
	for _, mark := range marksIn(o.Text) {
		if slices.ContainsFunc(p.unread, func(u *Order) bool { return slices.Contains(marksIn(u.Text), mark) }) {
			p.w.fail("%s is told %s again and has not read it yet", p.id, mark)
		}
	}
	p.unread = append(p.unread, o)
	if !p.inTurn {
		p.act++
		p.later(p.w.some(1, 500), p.begin)
	}
}

func (p *program) read() {
	if len(p.unread) == 0 {
		return
	}
	for _, o := range p.unread {
		if p.harness == "claude-code" {
			p.b.record(&Record{Program: p.id, Took: o.ID})
		}
		p.note(&fact{text: o.Text, done: maps(p.b.c.files)})
	}
	if id := p.unread[0].ID; strings.HasPrefix(id, "turn:") {
		p.w.knows(p, id)
	}
	p.unread = nil
}

func maps(files map[string]int) map[string]bool {
	out := map[string]bool{}
	for k := range files {
		out[k] = true
	}
	return out
}

func (p *program) begin() {
	p.act++
	p.turns++
	p.inTurn = true
	if p.harness == "claude-code" {
		p.b.record(&Record{Program: p.id, Session: p.s.id})
	}
	p.state("running")
	p.read()
	if c := p.b.c; c.empties > 0 {
		c.empties--
		p.later(p.w.some(1, 2000), func() { p.end("completed", 0) })
		return
	}
	p.later(p.w.some(20, 4000), p.think)
}

func (p *program) end(reason string, tokens int64) {
	p.act++
	p.inTurn = false
	clear(p.b.waits)
	clear(p.calls)
	p.out(fmt.Sprintf("turn:%d", p.turns), &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason, OutputTokens: tokens}}})
	p.state("idle")
	p.idle()
}

// idle: it goes on by itself with what it did not read yet, and now and then with something of its own, but never before
// its first text: a program that goes on with a session does not know yet what that lacks.
func (p *program) idle() {
	switch {
	case len(p.unread) > 0:
		wait := p.w.some(1, 300)
		if c := p.b.c; c.late {
			c.late = false
			wait = p.w.some(1, minute)
		}
		p.later(wait, p.begin)
	case p.harness == "claude-code" && p.turns > 0 && !p.w.calm && p.w.r.IntN(8) == 0:
		p.later(p.w.some(1, 60_000), p.begin)
	}
}

func (p *program) words(mark string) {
	p.n++
	id, text := fmt.Sprintf("m:%d", p.n), "Here is ["+mark+"]."
	half := 1 + p.w.r.IntN(len(text)-1)
	p.note(&fact{wrote: mark})
	for k, part := range []string{text[:half], text[half:]} {
		p.out(id, &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: part, Append: k > 0}}})
	}
}

// think is one thing it does, then the next.
func (p *program) think() {
	w := p.w
	if how := p.failing; how != "" {
		p.failing = ""
		p.end(how, 0)
		return
	}
	if len(p.unread) > 0 && p.harness == "claude-code" {
		p.read()
	}
	key, ours, answer := p.mind.next()
	if p.mind.steps[key] == "begun" && p.b.c.files[key] > 0 {
		p.note(&fact{wrote: "r:" + key})
		key, ours, answer = p.mind.next()
	}
	switch {
	case answer != "":
		p.words(answer)
		p.later(w.some(20, 4000), p.think)
	case key != "":
		p.step(key, ours)
	case w.r.IntN(2) == 0:
		w.n++
		p.words(fmt.Sprintf("w%d", w.n))
		p.later(w.some(1, 1000), func() { p.end("completed", 5) })
	default:
		p.end("completed", 5)
	}
}

func (p *program) step(key string, ours bool) {
	p.n++
	w, c, id := p.w, p.b.c, fmt.Sprintf("t:%d", p.n)
	native := "Bash"
	if ours {
		native = "mcp__agent__do"
	}
	args := fmt.Sprintf(`{"key":%q}`, key)
	begin := func() {
		p.out(id, &pb.StreamEvent{Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: "in_progress", Tool: &pb.ToolInfo{Native: native, Title: "A step", InputJson: args}}}})
	}
	over := func(out string) {
		p.note(&fact{wrote: "r:" + key})
		p.out(id, &pb.StreamEvent{Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: "completed", Tool: &pb.ToolInfo{Native: native, Title: "A step"}, Output: out}}})
		p.later(w.some(20, 4000), p.think)
	}
	p.note(&fact{begun: key})
	if ours {
		call := fmt.Sprintf("%s.c%d", p.id, p.n)
		p.calls[call] = func(was Answer) { over(was.Text) }
		first := w.r.IntN(2) == 0
		if first {
			begin()
		}
		p.b.waits[call] = true
		p.b.record(&Record{Program: p.id, Call: &Call{ID: call, Tool: "do", Args: fmt.Sprintf(`{"key": %q}`, key)}})
		if !first {
			begin()
		}
		return
	}
	begin()
	long := w.some(10, 20_000)
	if c.slow {
		c.slow = false
		long = 2 * 60 * minute
	}
	p.later(w.some(1, long), func() {
		if c.files[key]++; c.files[key] > 1 {
			w.fail("%s is done twice on %s", key, c.name)
		}
	})
	p.later(long+1, func() { over("[r:" + key + "]") })
}

func (p *program) answered(call string, was Answer) {
	if do := p.calls[call]; do != nil {
		delete(p.calls, call)
		p.later(p.w.some(1, 300), func() { do(was) })
	}
}

func (p *program) interrupt() {
	if c := p.b.c; c.deaf {
		c.deaf = false
		return
	}
	if !p.inTurn || p.hung {
		return
	}
	p.act++
	clear(p.calls)
	p.later(p.w.some(1, 1000), func() {
		p.note(&fact{cut: true})
		p.end("interrupted", 3)
	})
}

// now does something to the program that runs, if one does.
func (b *box) now(do func(p *program)) {
	if b.p != nil && b.p.alive && b.p.mind != nil {
		do(b.p)
	}
}

// fails ends the turn the next time it asks its model for something.
func (p *program) fails(how string) {
	if p.inTurn {
		p.failing = how
	}
}
