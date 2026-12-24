//go:build integration

package threads_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/project/side"
	"example.com/app/project/threads"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// told is one thing that a person wrote in a story.
type told struct {
	id string
	// done: the work was over at some time after it, so no agent need hear of it.
	done bool
}

// Property: whatever you write to a thread, and whichever computer goes away, comes back or loses everything meanwhile,
// its agent hears each message once and in order. The thread is in a turn for as long as its agent has something to do,
// and both sides have the same journal in the end.
func TestAThreadIsWhereItsAgentIs(t *testing.T) {
	w := durableWorld(t)
	w.models.listed = map[string]bool{"claude-code/m": true, "claude-code/n": true, "codex/m": true, "codex/n": true}
	cs := []*pc{w.durably("m1"), w.durably("m2")}
	rapid.Check(t, func(rt *rapid.T) {
		for _, c := range cs {
			l := c.l
			*c = pc{w: w, id: c.id, d: c.d, l: l, read: len(l.events()), fail: rt.Fatalf}
			c.back()
		}
		th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Pages", Goal: "Make the first page", Harness: "claude-code"})
		if err != nil {
			rt.Fatal(err)
		}
		defer func() { _ = w.side.Hub.Act(w.ctx, th.Id, "resolve") }()
		s := &story{w: w, rt: rt, thread: th.Id, cs: cs}
		steps := map[string]func(*rapid.T){"": func(*rapid.T) { s.check() }}
		for name, do := range s.steps() {
			steps[name] = func(rt *rapid.T) { s.rt = rt; do() }
		}
		rt.Repeat(steps)
		s.rt = rt
		w.calm(cs...)
		s.over()
	})
}

type story struct {
	w      *world
	rt     *rapid.T
	thread string
	cs     []*pc
	said   []*told
}

func (s *story) one(of string, n int) int { return rapid.IntRange(0, n-1).Draw(s.rt, of) }

func (s *story) steps() map[string]func() {
	act := func(what string) func() {
		// Not everything is possible at all times, and then it is refused.
		return func() { _ = s.w.side.Hub.Act(s.w.ctx, s.thread, what) }
	}
	each := func(do func(c *pc)) func() {
		return func() { do(s.cs[s.one("computer", len(s.cs))]) }
	}
	return map[string]func(){
		"write":  func() { s.write(false) },
		"steer":  func() { s.write(true) },
		"stop":   act("stop"),
		"pause":  act("pause"),
		"resume": act("resume"),
		"retry":  act("retry"),
		"resolve": func() {
			act("resolve")()
			for _, m := range s.said {
				m.done = true
			}
		},
		"model": func() { s.pick("", []string{"m", "n"}[s.one("model", 2)]) },
		"agent": func() { s.pick([]string{"claude-code", "codex"}[s.one("harness", 2)], "m") },
		"hear":  each(func(c *pc) { c.hear() }),
		"hear all": each(func(c *pc) {
			for c.hear() {
			}
		}),
		"work": each(s.work),
		"post": each(func(c *pc) { c.post(1+s.one("lines", 6), s.one("heard", 4) > 0) }),
		"beat": each((*pc).beat),
		"away": each((*pc).away),
		"back": each((*pc).back),
		"given up": each(func(c *pc) {
			if c.d == nil {
				s.w.side.MachineLost(s.w.ctx, c.id, "offline")
			}
		}),
		"new disk": each(func(c *pc) {
			if s.one("sure", 3) == 0 {
				c.away()
				c.log, c.stored, c.run, c.accepted, c.left, c.finished, c.broken = nil, 0, "", false, false, false, ""
			}
		}),
		"cannot begin": each(func(c *pc) {
			if m := c.mind(); m.some() && !m.begun {
				c.leave("the disk is full")
			}
		}),
		"idle": each(func(c *pc) {
			if m := c.mind(); !m.some() {
				c.leave("")
			}
		}),
		"restart": func() {
			s.w.build(side.Config{Core: 1})
			for _, c := range s.cs {
				if c.d != nil {
					c.away()
					c.back()
				}
			}
		},
	}
}

func (s *story) write(now bool) {
	id, err := s.w.side.Hub.Message(s.w.ctx, threads.Message{Thread: s.thread, Text: "And now this", Trust: "human", Steer: now})
	if err != nil {
		s.rt.Fatal(err)
	}
	s.said = append(s.said, &told{id: id})
}

func (s *story) pick(harness, model string) {
	if s.w.thread(s.thread).State == "done" {
		return
	}
	if err := s.w.side.Hub.SetModel(s.w.ctx, s.thread, harness, model, "you"); err != nil {
		s.rt.Fatal(err)
	}
}

// work is the next thing that an agent does.
func (s *story) work(c *pc) {
	m := c.mind()
	if c.left || c.run == "" || !m.some() {
		return
	}
	switch s.one("what", 9) {
	case 0, 1, 2:
		c.end([]string{"failed", "limited", "blank"}[s.one("how", 3)])
	case 3, 4, 5:
		c.end("done")
	case 6:
		c.step()
	default:
		c.say("I am at it.")
	}
}

func (s *story) journal() (n int, idle bool, waits []string) {
	j, err := s.w.side.Journals.Read(s.w.ctx, s.thread)
	if err != nil {
		s.rt.Fatal(err)
	}
	for _, i := range j.Mail {
		if i.Do == "" || i.Do == "go on" {
			waits = append(waits, i.Id)
		}
	}
	return int(j.N), j.Idle, waits
}

// check is what is so after every step.
func (s *story) check() {
	th := s.w.thread(s.thread)
	_, idle, waits := s.journal()
	_, none := s.w.q.ActiveRunForThread(s.w.ctx, s.thread)
	switch still := slices.Contains([]string{"paused", "done", "failed"}, th.State); {
	case th.InTurn && (still || none != nil):
		s.fail("the thread is in a turn, and %s: %v", th.State, none)
	case !th.InTurn && !still && (!idle || len(waits) > 0):
		s.fail("the thread is between turns, and its agent has something to do: idle %v, %v waits", idle, waits)
	}
}

// over is what is so when nothing happens any more.
func (s *story) over() {
	th := s.w.thread(s.thread)
	n, _, waits := s.journal()
	if th.InTurn {
		s.fail("the thread is %s, and in a turn that nobody works on", th.State)
	}
	var log []*pb.AgentLine
	for after := 0; after < n; {
		page, err := s.w.side.Journals.Page(s.w.ctx, s.thread, uint64(after))
		if err != nil {
			s.rt.Fatal(err)
		}
		log = append(log, page.Lines...)
		after = len(log)
	}
	m := (&pc{log: log}).mind()
	switch {
	case th.State == "paused" && th.Reason != threads.PausedByYou:
		s.fail("the thread waits for nothing: %s", th.Reason)
	case th.State != "paused" && th.State != "done" && (len(waits) > 0 || m.some() && !m.broken):
		s.fail("the thread is %s and its agent has something to do: %v %+v", th.State, waits, m)
	case th.State == "failed" != (m.broken || m.rest && len(m.open) > 0) && th.State != "paused" && th.State != "done":
		s.fail("the thread is %s, its agent %+v", th.State, m)
	}
	heard := map[string]int{}
	var order []string
	for _, l := range log {
		if l.Got != "" {
			heard[l.Got]++
			order = append(order, l.Got)
		}
	}
	at := -1
	for k, m := range s.said {
		here := slices.Index(order, m.id)
		waits := slices.Contains(waits, m.id) && (th.State == "paused" || th.State == "done")
		if heard[m.id] > 1 || heard[m.id] == 0 && !m.done && !waits || here >= 0 && here < at {
			s.fail("message %d of %d was heard %d times, at %d after %d", k+1, len(s.said), heard[m.id], here, at)
		}
		at = max(at, here)
	}
	s.shown(log)
}

// shown: the apps have every event of the journal once, in its order.
func (s *story) shown(log []*pb.AgentLine) {
	var want, got []string
	for _, l := range log {
		if l.Event != nil {
			want = append(want, l.Run+":"+l.Event.Id)
		}
	}
	runs := map[string]bool{}
	for _, r := range s.w.runs(s.thread) {
		runs[r.ID] = true
	}
	steps := 0
	for _, ev := range s.w.events(eventlog.ThreadStream(s.thread)) {
		if run, id, _ := strings.Cut(ev.Id, ":"); runs[run] && strings.HasPrefix(id, "e") {
			got = append(got, ev.Id)
		}
		if ev.GetStep() != nil {
			if steps++; int(ev.GetStep().Index) != steps {
				s.fail("step %d has the number %d", steps, ev.GetStep().Index)
			}
		}
	}
	if !slices.Equal(got, want) {
		s.fail("the apps are shown\n%v\nof\n%v", got, want)
	}
}

// fail says what is wrong and how everything stands.
func (s *story) fail(format string, args ...any) {
	s.rt.Helper()
	var b strings.Builder
	fmt.Fprintf(&b, format+"\n", args...)
	th := s.w.thread(s.thread)
	fmt.Fprintf(&b, "thread: %s, in turn %v, %q\n", th.State, th.InTurn, th.Reason)
	for _, r := range s.w.runs(s.thread) {
		fmt.Fprintf(&b, "run: %s on %s, %s, %s\n", r.ID, r.MachineID.String, r.Harness, r.State)
	}
	if j, err := s.w.side.Journals.Read(s.w.ctx, s.thread); err == nil {
		fmt.Fprintf(&b, "journal: %+v\n", j)
	}
	for _, c := range s.cs {
		fmt.Fprintf(&b, "%s: run %s, there %v, accepted %v, left %v, finished %v, stored %d\n", c.id, c.run, c.d != nil, c.accepted, c.left, c.finished, c.stored)
		for _, l := range c.log {
			fmt.Fprintf(&b, "  %d %s %s %s %v\n", l.N, l.Run, l.Body, l.Got, l.Over)
		}
	}
	s.rt.Fatal(b.String())
}
