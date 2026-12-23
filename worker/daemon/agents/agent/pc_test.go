package agent

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	pb "example.com/app/shared/gen/protocolv1"
)

// pc is a computer with its daemon.
type pc struct {
	w      *world
	name   string
	up     bool
	link   int   // the connection it has, 0 without one
	run    int   // grows with every daemon, 0 while there is none
	runs   int   // how many there were
	boots  int   // how often its power was cut
	sleeps int64 // until then
	slept  int64
	bare   int64 // until then no box can be made here

	a     *Agent
	again bool // it is read again soon
	disk  *disk
	boxes []*box
	homes map[string]*session // what the harnesses keep
	files map[string]int      // the steps that were done in the agent's folder
	wants int                 // the box that is being made
	order int64               // when the last order arrives
	to    [2]int64            // when the last thing on the connection arrives there, and here

	blanks, empties int  // programs that come to nothing here, and turns
	deaf, slow      bool // the next interrupt, the next step
	late            bool // the next turn that a program begins by itself
}

// in runs something on this computer later, once it is awake.
func (c *pc) in(ms int64, do func()) {
	c.w.in(ms, func() {
		if c.sleeps > c.w.now {
			c.in(c.sleeps-c.w.now, do)
			return
		}
		do()
	})
}

// here is in, if its daemon is still the same.
func (c *pc) here(ms int64, do func()) {
	run := c.run
	c.in(ms, func() {
		if c.run == run {
			do()
		}
	})
}

// over sends something over the connection, there (0) or here (1). It arrives in order, or not at all.
func (c *pc) over(way int, do func()) {
	link, run := c.link, c.run
	if link == 0 {
		return
	}
	c.to[way] = max(c.to[way]+1, c.w.now+c.w.some(1, 80))
	c.w.flying++
	c.w.in(c.to[way]-c.w.now, func() {
		c.w.flying--
		if c.link == link && c.run == run {
			do()
		}
	})
}

func (c *pc) there(do func()) { c.over(0, do) }
func (c *pc) back(do func())  { c.over(1, do) }

func (c *pc) options() *Options {
	o := c.w.opt
	o.Boot = fmt.Sprintf("%s-%d", c.name, c.boots)
	return &o
}

// start starts the daemon.
func (c *pc) start() {
	c.runs++
	c.run = c.runs
	c.w.say("%s: the daemon starts", c.name)
	c.load()
	c.here(c.w.some(200, 2000), c.connect)
}

// stop ends the daemon. Its keepers go on.
func (c *pc) stop() {
	c.same()
	c.run, c.link, c.a, c.again = 0, 0, nil, false
}

// load reads the journal, and looks for the keeper of the stay it is in.
func (c *pc) load() {
	a, err := Load(c.disk, c, c.options())
	if err != nil {
		c.w.fail("load: %v", err)
	}
	defer func() {
		if c.link != 0 {
			c.w.side.hello(c)
		}
	}()
	if a.State().Stay == "" {
		return
	}
	c.a = a
	b := c.box()
	switch {
	case b == nil:
		c.did(a.Lost("", "there was no box yet"))
	case b.live && !b.hung:
		from := int(a.After(b.id))
		b.ear, b.sent = c.run, len(b.recs)
		if err = a.Heard(b.id, b.recs[from:]...); err == nil {
			err = a.Found(b.id, b.waiting(), b.unread())
		}
		c.did(err)
	default:
		// One that does not answer is ended.
		b.end()
		c.lost(b, "its keeper is gone")
	}
}

// lost tells the agent that a box is gone, after everything that it wrote down.
func (c *pc) lost(b *box, why string) {
	a := c.a
	if a == nil || a.State().Stay != b.stay {
		return
	}
	if err := a.Heard(b.id, b.recs[min(int(a.After(b.id)), len(b.recs)):]...); err != nil {
		c.did(err)
		return
	}
	c.did(a.Lost(b.id, why))
}

// did looks at what an agent said. One that failed is read again a little later.
func (c *pc) did(err error) {
	if err == nil {
		return
	}
	c.w.say("%s: %v", c.name, err)
	c.a = nil
	if errors.Is(err, ErrBehind) {
		c.w.fail("%s is behind the project side", c.name)
	}
	if c.again {
		return
	}
	c.again = true
	c.here(1000, func() {
		if c.again = false; c.a == nil {
			c.load()
		}
	})
}

// box is the last one of the stay.
func (c *pc) box() *box {
	for _, b := range slices.Backward(c.boxes) {
		if b.stay == c.a.State().Stay {
			return b
		}
	}
	return nil
}

func (c *pc) connect() {
	if c.link != 0 {
		return
	}
	c.w.n++
	c.link = c.w.n
	c.w.say("%s is connected", c.name)
	c.there(func() { c.w.side.hello(c) })
	c.prepare()
}

// cut drops the connection, for a while.
func (c *pc) cut(ms int64) {
	if c.link == 0 {
		return
	}
	c.w.say("%s loses its connection for %d s", c.name, ms/1000)
	c.link = 0
	if c.a != nil {
		c.a.Offline()
	}
	c.here(ms, c.connect)
}

// crash is a power cut: every program is gone, and what was not on a disk.
func (c *pc) crash(ms int64) {
	if !c.up {
		return
	}
	c.w.say("%s: the power is cut for %d s", c.name, ms/1000)
	c.up, c.sleeps, c.slept = false, 0, 0
	c.boots++
	c.stop()
	for _, b := range c.boxes {
		if b.live {
			b.end()
			b.forgets(c.w.some(0, 1000))
		}
	}
	for _, s := range c.homes {
		s.loses(c.w.now - c.w.some(0, 35_000))
	}
	c.w.in(ms, func() {
		c.up = true
		c.start()
	})
}

// Prepare makes a box, once there is a connection.
func (c *pc) Prepare(*State) {
	c.wants++
	c.prepare()
}

func (c *pc) prepare() {
	if c.wants == 0 || c.link == 0 || c.a == nil {
		return
	}
	a, link, wants := c.a, c.link, c.wants
	c.here(c.w.some(50, 3000), func() {
		switch {
		case c.a != a || c.wants != wants || c.link != link:
			return
		case c.bare > c.w.now:
			c.did(a.Ready("", errFull.Error()))
		default:
			b := &box{c: c, id: fmt.Sprintf("%s-box%d", c.name, len(c.boxes)+1), stay: a.State().Stay, live: true, ear: c.run, born: c.w.now, did: map[string]bool{}, waits: map[string]bool{}}
			c.boxes = append(c.boxes, b)
			c.did(a.Ready(b.id, ""))
		}
		c.wants = 0
	})
}

func (c *pc) Order(o Order) {
	b := c.box()
	c.w.say("%s: %s %s %q", c.name, o.Do, o.ID, o.Text+o.Answer.Text)
	c.order = max(c.order+1, c.w.now+c.w.some(0, 20))
	c.here(c.order-c.w.now, func() {
		switch {
		case o.Do == Shut:
			b.end()
			c.lost(b, "it was shut")
		case b.live && !b.hung:
			b.take(&o)
		}
	})
}

func (c *pc) Call(x Call) {
	stay := c.a.State().Stay
	c.there(func() { c.w.side.call(c, stay, &x) })
}

func (c *pc) Ship(after uint64, lines []Line) {
	stay := c.a.State().Stay
	c.there(func() { c.w.side.lines(c, stay, after, lines) })
}

func (c *pc) Usage(*pb.Usage) {}

func (c *pc) Left(s *State) {
	stay, left, why := s.Stay, s.Left, s.Reason
	c.there(func() { c.w.side.left(stay, left, why) })
}

// assigned: the project side placed the agent here. What an older stay left here ends first.
func (c *pc) assigned(stay *Stay, has uint64, mail []Item) {
	switch {
	case c.a != nil && c.a.State().Stay == stay.ID:
		return
	case c.a != nil && c.a.State().Left == "" && c.box() != nil && c.box().live && c.w.r.IntN(50) > 0:
		c.did(c.a.Over("it goes on elsewhere"))
		c.back(func() { c.assigned(stay, has, mail) })
		return
	}
	for _, b := range c.boxes {
		b.end()
	}
	if err := c.past(); err != nil {
		c.did(err)
		return
	}
	c.a, c.wants = nil, 0
	after, err := Common(c.disk, has)
	if err != nil {
		c.w.fail("common: %v", err)
	}
	c.there(func() {
		theirs := slices.Clone(c.w.side.log[after:])
		c.back(func() {
			if c.a != nil || c.w.side.latest != stay.ID {
				return
			}
			c.w.say("%s: stay %s begins, with %s, after line %d", c.name, stay.ID, stay.Harness, after)
			own := slices.Clone(c.disk.lines)
			a, err := Begin(c.disk, c, c.options(), stay, after, theirs, mail...)
			if c.a = a; err != nil {
				c.did(err)
				return
			}
			c.undo(own)
			c.there(func() { c.w.side.hello(c) })
		})
	})
}

// undo takes the agent's folder back to what the journal says. Another computer went on since, so what was done here in
// the meantime is not the agent's.
func (c *pc) undo(own []Line) {
	same := 0
	for same < min(len(own), len(c.disk.lines)) && own[same].Stay == c.disk.lines[same].Stay {
		same++
	}
	for _, l := range own[same:] {
		if t := l.Event.GetToolCall(); t.GetStatus() == "in_progress" {
			delete(c.files, keyIn(t.GetTool().GetInputJson()))
		}
	}
}

// past writes down what the box of an older stay still said, or the next stay would not know of it.
func (c *pc) past() (err error) {
	if c.a == nil {
		if c.a, err = Load(c.disk, c, c.options()); err != nil {
			return err
		}
	}
	a, b := c.a, c.box()
	if b == nil || a.State().Left != "" {
		return nil
	}
	const why = "it goes on elsewhere"
	if err = a.Over(why); err == nil {
		err = a.Heard(b.id, b.recs[min(int(a.After(b.id)), len(b.recs)):]...)
	}
	if err == nil {
		err = a.Lost(b.id, why)
	}
	return err
}

// same checks that the journal on the disk says what the agent in memory thinks.
func (c *pc) same() {
	if c.a == nil {
		return
	}
	again := NewState()
	for k := range c.disk.lines {
		again.Read(&c.disk.lines[k])
	}
	if s := c.a.State(); !reflect.DeepEqual(s, again) {
		c.w.fail("the journal of %s says\n%+v\nand the agent\n%+v", c.name, *again, *s)
	}
}

// restart ends the daemon and starts it after a while.
func (c *pc) restart(ms int64) {
	if !c.up || c.run == 0 || c.sleeps > c.w.now {
		return
	}
	c.w.say("%s: the daemon ends for %d s", c.name, ms/1000)
	c.stop()
	boots := c.boots
	c.w.in(ms, func() {
		if c.up && c.boots == boots && c.run == 0 {
			c.start()
		}
	})
}

// sleep closes the lid: nothing on it runs, and when it opens a long time has gone by at once.
func (c *pc) sleep(ms int64) {
	if !c.up || c.run == 0 || c.sleeps > c.w.now {
		return
	}
	c.sleeps, c.slept = c.w.now+ms, ms
	c.cut(ms)
}

// fill leaves no room on its disk, for a while.
func (c *pc) fill(ms int64) {
	c.disk.full = true
	c.w.in(ms, func() { c.disk.full = false })
}

// each is every keeper that runs there.
func (c *pc) each(do func(b *box)) {
	for _, b := range c.boxes {
		if b.live && c.sleeps <= c.w.now {
			do(b)
		}
	}
}
