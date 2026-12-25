package agent

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"pgregory.net/rapid"
)

// story is what happens to one agent: a seed for how long things take, and the strokes of fate.
type story struct {
	Seed    uint64
	PCs     int
	Strokes []stroke
}

type stroke struct {
	After int64 // milliseconds since the one before
	What  string
	Arg   int
}

// strokes are what can happen, and how often each does among the others.
var strokes = []struct {
	what string
	odds int
	do   func(w *world, c *pc, arg int)
}{
	{"message", 30, func(w *world, _ *pc, _ int) { w.side.message(false) }},
	{"message now", 6, func(w *world, _ *pc, _ int) { w.side.message(true) }},
	{"stop", 4, func(w *world, _ *pc, _ int) { w.side.stop() }},
	{"retry", 4, func(w *world, _ *pc, _ int) { w.side.retry() }},
	{"pause", 3, func(w *world, _ *pc, _ int) { w.side.pause() }},
	{"resume", 5, func(w *world, _ *pc, _ int) { w.side.resume() }},
	{"resolve", 1, func(w *world, _ *pc, _ int) { w.side.resolve() }},
	{"model", 2, func(w *world, _ *pc, arg int) { w.side.pick(strconv.Itoa(arg)) }},
	{"harness", 4, func(w *world, _ *pc, arg int) { w.side.use([]string{"claude-code", "codex", "opencode"}[arg%3]) }},
	{"connection drops", 6, func(_ *world, c *pc, arg int) { c.cut(int64(arg) * 200) }},
	{"daemon restarts", 6, func(w *world, c *pc, arg int) { c.restart(int64(arg) * 100) }},
	{"power cut", 3, func(_ *world, c *pc, arg int) { c.crash(int64(arg) * 1000) }},
	{"sleep", 2, func(_ *world, c *pc, arg int) { c.sleep(int64(arg) * 5000) }},
	{"disk full", 2, func(w *world, c *pc, arg int) { c.fill(int64(arg) * 500) }},
	{"no box", 1, func(w *world, c *pc, arg int) { c.bare = w.now + int64(arg)*1000 }},
	{"keeper killed", 3, func(_ *world, c *pc, _ int) { c.each(func(b *box) { b.killed() }) }},
	{"keeper hangs", 1, func(_ *world, c *pc, _ int) { c.each(func(b *box) { b.hung = true }) }},
	{"program ends", 5, func(_ *world, c *pc, _ int) {
		c.each(func(b *box) { b.now(func(p *program) { p.die("exit status 1") }) })
	}},
	{"program hangs", 2, func(_ *world, c *pc, _ int) { c.each(func(b *box) { b.now(func(p *program) { p.hung = true }) }) }},
	{"turn fails", 3, func(_ *world, c *pc, _ int) { c.each(func(b *box) { b.now(func(p *program) { p.fails("error") }) }) }},
	{"limit", 2, func(_ *world, c *pc, _ int) { c.each(func(b *box) { b.now(func(p *program) { p.fails("limited") }) }) }},
	{"programs do not start", 2, func(_ *world, c *pc, arg int) { c.blanks = 1 + arg%5 }},
	{"turns are empty", 2, func(_ *world, c *pc, arg int) { c.empties = 1 + arg%3 }},
	{"interrupts are ignored", 1, func(_ *world, c *pc, _ int) { c.deaf = true }},
	{"a step is long", 2, func(_ *world, c *pc, _ int) { c.slow = true }},
	{"a turn begins late", 3, func(_ *world, c *pc, _ int) { c.late = true }},
}

func drawStory(most int) *rapid.Generator[*story] {
	var odds []string
	for _, x := range strokes {
		for range x.odds {
			odds = append(odds, x.what)
		}
	}
	one := rapid.Custom(func(t *rapid.T) stroke {
		return stroke{
			After: rapid.OneOf(rapid.Int64Range(0, 2000), rapid.Int64Range(0, 60_000), rapid.Int64Range(0, 1_500_000)).Draw(t, "after"),
			What:  rapid.SampledFrom(odds).Draw(t, "what"), Arg: rapid.IntRange(0, 600).Draw(t, "arg"),
		}
	})
	return rapid.Custom(func(t *rapid.T) *story {
		return &story{
			Seed: rapid.Uint64().Draw(t, "seed"), PCs: rapid.IntRange(1, 3).Draw(t, "computers"),
			Strokes: rapid.SliceOfN(one, 1, most).Draw(t, "strokes"),
		}
	})
}

// tell lets a story happen, then lets everything heal, and says what is wrong at its end.
func (s *story) tell(trace *[]string) (w *world, err error) {
	defer func() {
		if r := recover(); r != nil {
			b, ok := r.(broken)
			if !ok {
				panic(r)
			}
			err = fmt.Errorf("%s", b.why)
		}
	}()
	w = newWorld(s.Seed, s.PCs, trace)
	w.side.message(false)
	at := int64(0)
	for _, x := range s.Strokes {
		at += x.After
		w.in(at-w.now, func() {
			w.say("*** %s %d", x.What, x.Arg)
			c := w.pcs[x.Arg%len(w.pcs)]
			if x.Arg%4 > 0 && w.side.stay != nil {
				c = w.side.stay.pc
			}
			for _, k := range strokes {
				if k.what == x.What {
					k.do(w, c, x.Arg)
				}
			}
		})
	}
	for w.now <= at {
		w.step()
	}
	w.heal()
	w.check()
	return w, nil
}

// heal: nothing breaks any more, and the person takes up again whatever stopped. Everything has to come to rest.
func (w *world) heal() {
	w.say("*** nothing breaks any more")
	w.calm = true
	for _, c := range w.pcs {
		c.bare, c.blanks, c.empties, c.deaf, c.slow, c.late, c.disk.full = 0, 0, 0, false, false, false, false
	}
	for end := w.now + 10*60*minute; !w.rests(); w.step() {
		w.side.resume()
		w.side.retry()
		if w.now > end {
			w.fail("it does not come to rest: %s", w.side.why())
		}
	}
}

func (w *world) rests() bool {
	s := w.side
	if w.flying > 0 || s.state != "idle" && s.state != "done" || len(s.mail) > 0 && s.state != "done" {
		return false
	}
	for _, k := range s.calls {
		if !k.over {
			return false
		}
	}
	c := s.last
	switch {
	case c == nil:
		return true
	case c.again:
		return false
	}
	if a := c.a; s.stay == nil {
		// The last stay may never have begun there.
		return c.run > 0 && c.link != 0 && (a == nil || a.s.Left != "" && (a.s.Stay != s.latest || a.stored == a.s.N))
	} else if a == nil || c.link == 0 || a.s.Stay != s.latest || a.stored != a.s.N {
		return false
	}
	return !c.a.s.busy() && len(c.a.s.Calls) == 0
}

func (s *side) why() string {
	out := fmt.Sprintf("the thread is %s, %d items wait", s.state, len(s.mail))
	if s.stay == nil {
		return out + ", nobody has it"
	}
	a := s.stay.pc.a
	if a == nil {
		return out + ", " + s.stay.pc.name + " has no agent"
	}
	return fmt.Sprintf("%s, %s has it and says %+v in %+v", out, s.stay.pc.name, Next(a.s, &a.v), a.s)
}

// check is what has to be true at the end of every story.
func (w *world) check() {
	for _, c := range w.pcs {
		c.same()
	}
	s := w.side
	answers, texts := map[string]int{}, map[string]string{}
	var order []string
	for k := range s.log {
		l := &s.log[k]
		if l.N != uint64(k+1) {
			w.fail("line %d stands at %d", l.N, k+1)
		}
		if m := l.Event.GetAgentMessage(); m != nil {
			id := l.Stay + l.Event.Id
			if _, is := texts[id]; !is {
				order = append(order, id)
			}
			texts[id] += m.Text
		}
	}
	for _, id := range order {
		for _, mark := range marksIn(texts[id]) {
			answers[mark]++
		}
	}
	excused, arrived, taken := w.items()
	if !slices.Equal(arrived[:min(len(taken), len(arrived))], taken) {
		w.fail("said in the order %v, taken in the order %v", arrived, taken)
	}
	for _, m := range w.asked {
		n := answers["a"+m[1:]]
		if n > 1 || n == 0 && !excused[m] {
			w.fail("%s is answered %d times", m, n)
		}
		steps, ours := plan(m)
		for k := 0; n > 0 && k < steps; k++ {
			key, done := fmt.Sprintf("%s/s%d", m, k), 0
			if ours(k) {
				done = s.done[key]
			} else {
				for _, c := range w.pcs {
					done += c.files[key]
				}
			}
			if done == 0 {
				w.fail("%s is answered and %s was never done", m, key)
			}
		}
	}
}

// items are the messages in the journal: those that a stop left undone, all of them, and those a turn took. A stop also
// drops the results that were still to come, so any message before it can be without an answer. If the turn came to its
// own end first, those are the ones that had such a result to wait for.
func (w *world) items() (excused map[string]bool, arrived, taken []string) {
	excused = map[string]bool{}
	texts, calls := map[string]string{}, map[string]string{}
	stop := false
	var open []string
	for k := range w.side.log {
		l := &w.side.log[k]
		switch {
		case l.Kind == KindCall:
			msg, _, _ := strings.Cut(keyIn(l.Args), "/")
			texts[lateID(l.Call)], calls[l.Call] = "["+msg+"]", msg
		case l.Kind == KindDid:
			delete(calls, l.Call)
		case l.Kind == KindItem && l.Item.Do == "":
			texts[l.Item.ID] = l.Item.Text
			arrived = append(arrived, l.Item.ID)
		case l.Kind == KindItem:
			stop = stop || l.Item.Do == Stop || l.Item.Do == Settle
		}
		for _, id := range l.Takes {
			if slices.Contains(arrived, id) && !slices.Contains(taken, id) {
				taken = append(taken, id)
			}
			open = append(open, id)
			if l.Kind == KindEnd && texts[id] != "" {
				excused[marksIn(texts[id])[0]] = true
			}
		}
		if l.Kind != KindEnd {
			continue
		}
		for call, msg := range calls {
			if !slices.Contains(l.Waits, call) {
				excused[msg] = excused[msg] || stop
				delete(calls, call)
			}
		}
		if l.Outcome != Done && l.Outcome != Stopped {
			continue
		}
		if stop {
			open = taken
		}
		for _, id := range open {
			if l.Outcome == Stopped && texts[id] != "" {
				excused[marksIn(texts[id])[0]] = true
			}
		}
		open, stop = nil, false
	}
	// A thread was resolved and its agent does not know yet: it hears of it when somebody writes to it again.
	for k, i := range w.side.mail {
		if i.Do != Settle {
			continue
		}
		for _, before := range w.side.mail[:k] {
			if before.Do == "" {
				texts[before.ID] = before.Text
			}
		}
		for _, text := range texts {
			excused[marksIn(text)[0]] = true
		}
	}
	return excused, arrived, taken
}

// knows: a program that was just given a turn has heard of everything that the journal says happened before, and a step
// that it is told was cut off was one of a program that is over.
func (w *world) knows(p *program, order *Order) {
	n, _ := strconv.Atoi(strings.TrimPrefix(order.ID, "turn:"))
	texts, items, began := map[string]string{}, map[string]string{}, map[string][]string{}
	must := func(line uint64, text string) {
		for _, mark := range marksIn(text) {
			if !p.mind.know[mark] {
				w.fail("%s was given the turn of line %d and does not know of %s, line %d", p.id, n, mark, line)
			}
		}
	}
	for k := range p.b.c.disk.lines[:n] {
		l := &p.b.c.disk.lines[k]
		if l.Kind == KindItem {
			items[l.Item.ID] = l.Item.Text
		}
		for _, id := range l.Takes {
			must(l.N, items[id])
		}
		if l.Program == "" {
			continue
		}
		if m := l.Event.GetAgentMessage(); m != nil {
			id := l.Stay + l.Event.Id
			texts[id] += m.Text
			must(l.N, texts[id])
		}
		call := l.Event.GetToolCall()
		must(l.N, call.GetOutput())
		if key := keyIn(call.GetTool().GetInputJson()); key != "" {
			began[key] = append(began[key], l.Program)
		}
	}
	for line := range strings.SplitSeq(order.Text, "\n") {
		if key := keyIn(line); strings.HasPrefix(line, "[the app] This step was cut off") && !slices.ContainsFunc(began[key], w.over) {
			w.fail("%s is told that %s was cut off, and %v is at it", p.id, key, began[key])
		}
	}
}

func (w *world) over(program string) bool {
	for _, c := range w.pcs {
		for _, b := range c.boxes {
			if b.p != nil && b.p.id == program {
				return !b.p.alive
			}
		}
	}
	return true
}
