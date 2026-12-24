package agent

import (
	"fmt"
	"slices"
)

// side is the project side: the mailbox, the copy of the journal, who has the agent, and the calls of our tools. It
// does what threads does today, seen from outside: it places, notices that a computer is away, and shows a state.
type side struct {
	w       *world
	mail    []Item // in order, in no line of the journal yet
	log     []Line
	stay    *placed // the one that is on, if any
	latest  string  // the last one that was made
	stays   int
	ended   Line   // the last turn's end
	state   string // idle, working, failed, paused, limited, done
	harness string
	model   string
	last    *pc
	calls   map[string]*work
	held    []func()       // calls whose line is not here yet
	done    map[string]int // how often a step of ours was carried out
	was     string         // the state before a pause
}

type placed struct {
	Stay
	pc   *pc
	away int64 // since when its computer is, 0 when it is there
}

// work is a call that is carried out once, however often it is sent. gone is one that nobody waits for any more.
type work struct {
	line       uint64
	over, gone bool
	was        Answer
}

// before: the agent was there before it had a journal, and the first computer has its session.
func (s *side) before() {
	const text, answer = "Do [m900].", "a900"
	s.w.pcs[0].homes["claude-code/before"] = &session{id: "before", facts: []fact{{at: -60 * minute, text: text}, {at: -59 * minute, wrote: answer}}}
	s.mail = append(s.mail, Item{ID: "talk", Do: Talk, Text: "[the person] " + text + "\n[the agent] Here is [" + answer + "]."})
}

// say is something for the agent. It goes out until a line shows it, always with everything that waits: one that came
// without those before it would be taken out of order.
func (s *side) say(i *Item) {
	s.w.say("said: %s %s %s", i.ID, i.Do, i.Text)
	s.mail = append(s.mail, *i)
	if i.Do == "" || i.Do == GoOn {
		if s.state != "paused" && s.state != "limited" {
			s.state = "working"
		}
	}
	if s.stay != nil {
		s.send()
	}
}

func (s *side) send() {
	p, mail := s.stay, slices.Clone(s.mail)
	p.pc.back(func() { s.w.take(p.pc, p.ID, mail...) })
}

func (w *world) take(c *pc, stay string, items ...Item) {
	if c.a != nil && c.a.State().Stay == stay {
		c.did(c.a.Take(items...))
	}
}

// hello: a computer is connected, or its daemon reads the journal again.
func (s *side) hello(c *pc) {
	p := s.stay
	if p == nil || p.pc != c {
		c.back(func() {
			if c.a != nil {
				c.did(c.a.Over("lost"))
			}
			if c.a != nil {
				c.did(c.a.Online())
			}
		})
		return
	}
	p.away = 0
	if has := c.a; has == nil || has.State().Stay != p.ID {
		if has == nil && len(c.disk.lines) > 0 && c.disk.lines[len(c.disk.lines)-1].Stay == p.ID {
			return // its journal is being read again
		}
		s.assign()
		return
	}
	c.back(func() {
		if c.a != nil && c.a.State().Stay == p.ID {
			c.did(c.a.Online())
		}
	})
	s.send()
	has := uint64(len(s.log))
	c.back(func() {
		if c.a != nil && c.a.State().Stay == p.ID {
			c.did(c.a.Stored(has))
		}
	})
}

// assign tells a computer that it has the agent, and what waits for it: a stay that only got that later could be over
// before it does.
func (s *side) assign() {
	p, has, mail := s.stay, uint64(len(s.log)), slices.Clone(s.mail)
	p.pc.back(func() {
		if s.stay == p {
			p.pc.assigned(&p.Stay, has, mail)
		}
	})
}

// lines are new ones. Only the last stay writes: what comes from an older one is not the agent's any more.
func (s *side) lines(c *pc, stay string, after uint64, lines []Line) {
	has := uint64(len(s.log))
	if stay != s.latest {
		c.back(func() {
			if c.a != nil && c.a.State().Stay == stay {
				c.did(c.a.Over("lost"))
				if c.a != nil {
					c.a.Offline()
				}
			}
		})
		return
	}
	if after <= has {
		for _, l := range lines {
			if l.N == uint64(len(s.log))+1 {
				s.log = append(s.log, l)
				s.saw(&l)
			}
		}
	}
	has = uint64(len(s.log))
	c.back(func() {
		if c.a != nil {
			c.did(c.a.Stored(has))
		}
	})
	held := s.held
	s.held = nil
	for _, do := range held {
		do()
	}
}

func (s *side) saw(l *Line) {
	got := l.Got()
	if l.Kind == KindEnd {
		s.ended = *l
	}
	s.mail = slices.DeleteFunc(s.mail, func(i Item) bool { return i.ID == got })
	for id, k := range s.calls {
		k.gone = k.gone || id == got || l.Kind == KindEnd && k.line < l.N && !slices.Contains(l.Waits, id)
	}
	switch reason := l.Event.GetTurnEnd().GetReason(); {
	case reason == "" || s.state == "paused" || s.state == "done":
	case reason == "limited":
		s.state = "limited"
		s.cancel("limit")
		s.w.in(s.w.some(1, 60)*minute, func() {
			if s.state == "limited" {
				s.state = "working"
			}
		})
	case l.More || s.waits():
	case reason == "error":
		s.state = "failed"
	default:
		if s.state = "idle"; s.stay == nil {
			s.over()
		}
	}
}

// waits: something that wants a turn is in the mail.
func (s *side) waits() bool {
	return slices.ContainsFunc(s.mail, func(i Item) bool { return i.Do == "" || i.Do == GoOn })
}

// over: no computer has the agent. The next stay begins with the model that was picked, and an idle thread has nothing
// to stop. It is not idle when an answer waits for the agent.
func (s *side) over() {
	s.stay = nil
	s.mail = slices.DeleteFunc(s.mail, func(i Item) bool { return i.Do == Model || i.Do == Stop && s.state == "idle" })
	for _, k := range s.calls {
		if s.state == "idle" && k.over && !k.gone {
			s.state = "working"
		}
	}
}

// cancel ends the stay. Its computer hears why.
func (s *side) cancel(why string) {
	if p := s.stay; p != nil {
		s.w.say("stay %s is over: %s", p.ID, why)
		s.over()
		p.pc.back(func() {
			if a := p.pc.a; a != nil && a.State().Stay == p.ID {
				p.pc.did(a.Over(why))
			}
		})
	}
}

// call is one of our tools. It is carried out once its line is here, for the stay that is the last one, and once, unless
// a turn has ended since and nobody waits for it any more.
func (s *side) call(c *pc, stay string, x *Call) {
	if stay != s.latest {
		return
	}
	if x.Line > uint64(len(s.log)) {
		s.held = append(s.held, func() { s.call(c, stay, x) })
		return
	}
	k := s.calls[x.ID]
	if k == nil {
		if x.Line < s.ended.N && !slices.Contains(s.ended.Waits, x.ID) {
			return
		}
		k = &work{line: x.Line}
		s.calls[x.ID] = k
		ms := s.w.some(5, 5000)
		if !s.w.calm && s.w.r.IntN(20) == 0 {
			ms = s.w.some(1, 90) * minute
		}
		s.w.in(ms, func() {
			key := keyIn(x.Args)
			if s.done[key]++; s.done[key] > 1 {
				s.w.fail("%s is carried out twice", key)
			}
			k.over, k.was = true, Answer{Text: "It is done: [r:" + key + "]"}
			s.answer(x.ID, k)
		})
		return
	}
	if k.over {
		s.answer(x.ID, k)
	}
}

// answer: an agent that is on no computer gets one, and asks for it there.
func (s *side) answer(id string, k *work) {
	if s.stay == nil {
		s.over()
	}
	if p := s.stay; p != nil {
		p.pc.back(func() {
			if p.pc.a != nil && p.pc.a.State().Stay == p.ID {
				p.pc.did(p.pc.a.Answered(id, k.was))
			}
		})
	}
}

// left: the computer says that the stay is over.
func (s *side) left(stay string, how Outcome, why string) {
	if s.stay == nil || s.stay.ID != stay {
		return
	}
	s.w.say("stay %s left: %s %s", stay, how, why)
	switch {
	case s.state != "working" || s.waits():
	case how == Failed:
		s.state = "failed"
	default:
		s.state = "idle"
	}
	s.over()
}

// look is what it does now and then: a computer that is away for a minute loses the agent, and one with work gets a
// computer.
func (s *side) look() {
	if p := s.stay; p != nil && p.pc.link == 0 {
		if p.away == 0 {
			p.away = s.w.now
		}
		if s.w.now-p.away > minute {
			s.w.say("stay %s is lost", p.ID)
			s.over()
		}
	}
	if s.stay == nil && s.state == "working" {
		s.place()
	}
}

func (s *side) place() {
	var there []*pc
	for _, c := range s.w.pcs {
		if c.link != 0 {
			there = append(there, c)
		}
	}
	if len(there) == 0 {
		return
	}
	c := s.last
	if c == nil || c.link == 0 || s.w.r.IntN(5) == 0 {
		c = there[s.w.r.IntN(len(there))]
	}
	s.stays++
	s.latest, s.last = fmt.Sprintf("st%d", s.stays), c
	s.stay = &placed{Stay: Stay{ID: s.latest, Computer: c.name, Harness: s.harness, Model: s.model}, pc: c}
	if h := c.homes[s.harness+"/before"]; h != nil && len(s.log) == 0 {
		s.stay.Session = h.id
	}
	s.w.say("stay %s on %s, with %s, after line %d", s.latest, c.name, s.harness, len(s.log))
	s.assign()
}

// What the person does.

func (s *side) message(now bool) {
	mark := fmt.Sprintf("m%d", len(s.w.asked)+1)
	s.w.asked = append(s.w.asked, mark)
	s.say(&Item{ID: "i" + mark, From: Human, Now: now, Text: "Do [" + mark + "]."})
}

func (s *side) order(do Do, model string) {
	s.w.n++
	s.say(&Item{ID: fmt.Sprintf("i%d", s.w.n), Do: do, From: Human, Model: model})
}

func (s *side) stop() {
	if s.stay != nil {
		s.order(Stop, "")
	}
}

func (s *side) retry() {
	if s.state == "failed" {
		s.order(GoOn, "")
	}
}

func (s *side) pause() {
	if s.state != "paused" && s.state != "done" {
		s.w.say("paused")
		s.was, s.state = s.state, "paused"
		s.cancel("paused")
	}
}

func (s *side) resume() {
	if s.state == "paused" {
		s.w.say("resumed")
		if s.state = s.was; s.state == "limited" || s.waits() {
			s.state = "working"
		}
		s.over()
	}
}

func (s *side) resolve() {
	if s.state != "done" {
		s.order(Settle, "")
		s.state = "done"
		s.cancel("resolved")
	}
}

func (s *side) pick(model string) {
	if s.model = model; s.stay != nil {
		s.order(Model, model)
	}
}

func (s *side) use(harness string) {
	if s.harness != harness {
		s.w.say("from now on with %s", harness)
		s.harness = harness
		s.cancel("another agent takes over")
	}
}
