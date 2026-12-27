//go:build integration

package threads_test

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"pgregory.net/rapid"

	"example.com/app/project/threads"
	"example.com/app/shared/db/gen/store"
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
	stories(t, func(*story, map[string]func() func()) map[string]func() { return nil })
}

// stories has a thread go through random steps, one after the other: those that a story has, and more, which are made of
// them.
func stories(t *testing.T, more func(*story, map[string]func() func()) map[string]func()) {
	begin := storyWorld(t)
	rapid.Check(t, func(rt *rapid.T) {
		s := begin(rt)
		defer s.resolve()
		steps := map[string]func(*rapid.T){"": func(*rapid.T) { s.check(); s.handed() }}
		for name, step := range s.steps() {
			steps[name] = func(rt *rapid.T) { s.rt = rt; step()() }
		}
		for name, do := range more(s, s.steps()) {
			steps[name] = func(rt *rapid.T) { s.rt = rt; do() }
		}
		rt.Repeat(steps)
		s.rt = rt
		s.end()
	})
}

// storyWorld has two computers, m1 on a key. What it returns begins a story there, with a thread that was just started.
func storyWorld(t *testing.T) func(rt *rapid.T) *story {
	w := projectWorld(t)
	w.inBetween()
	w.models.listed = map[string]bool{"claude-code/m": true, "claude-code/n": true, "codex/m": true, "codex/n": true}
	cs := []*pc{w.pc("m1"), w.pc("m2")}
	w.onAKey()
	return func(rt *rapid.T) *story {
		for _, c := range cs {
			*c = pc{w: w, id: c.id, d: c.d, l: c.l, read: len(c.l.events()), was: len(c.l.events()), fail: rt.Fatalf}
			c.back()
		}
		w.someKeys(rt)
		th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Pages", Goal: "Make the first page", Harness: "claude-code"})
		if err != nil {
			rt.Fatal(err)
		}
		return &story{w: w, rt: rt, thread: th.Id, cs: cs, there: map[string]bool{}, missed: map[string]int{}}
	}
}

type story struct {
	w      *world
	rt     *rapid.T
	thread string
	cs     []*pc
	said   []*told
	begun  []string        // the runs that a computer was given, in order
	there  map[string]bool // the computers that were there after the last step
	beaten *pc             // whose heart beat in it
	missed map[string]int  // the heartbeats of a run's computer that did not have it any more
	opened int             // how long the journal was when somebody opened the thread again, whatever was left open in it
	cut    bool            // the project's side was stopped in the middle of something
}

func (s *story) one(of string, n int) int { return rapid.IntRange(0, n-1).Draw(s.rt, of) }

// steps are what can happen. Each one picks first what is left open in it, and what comes back does it.
func (s *story) steps() map[string]func() func() {
	act := func(what string) func() func() {
		// Not everything is possible at all times, and then it is refused.
		return func() func() { return func() { _ = s.w.side.Hub.Act(s.w.ctx, s.thread, what) } }
	}
	each := func(do func(c *pc) func()) func() func() {
		return func() func() { return do(s.cs[s.one("computer", len(s.cs))]) }
	}
	now := func(do func(c *pc)) func() func() {
		return each(func(c *pc) func() { return func() { do(c) } })
	}
	return map[string]func() func(){
		"write":   func() func() { return func() { s.write(false) } },
		"steer":   func() func() { return func() { s.write(true) } },
		"stop":    act("stop"),
		"pause":   act("pause"),
		"resume":  act("resume"),
		"retry":   act("retry"),
		"resolve": func() func() { return s.resolve },
		"reopen":  func() func() { return s.reopen },
		"model": func() func() {
			model := []string{"m", "n"}[s.one("model", 2)]
			return func() { s.pick("", model) }
		},
		"agent": func() func() {
			harness := []string{"claude-code", "codex"}[s.one("harness", 2)]
			return func() { s.pick(harness, "m") }
		},
		"hear": now(func(c *pc) { c.hear() }),
		"hear all": now(func(c *pc) {
			for c.hear() {
			}
		}),
		"work": each(s.work),
		"post": each(func(c *pc) func() {
			lines, heard := 1+s.one("lines", 6), s.one("heard", 4) > 0
			return func() { c.post(lines, heard) }
		}),
		"reset":    func() func() { return func() { s.w.side.Hub.ReplacePaused(s.w.ctx) } },
		"limit":    s.limit,
		"beat":     now(s.beat),
		"away":     now((*pc).away),
		"back":     now((*pc).back),
		"given up": now(func(c *pc) { s.w.side.MachineLost(s.w.ctx, c.id, "it may have no threads any more") }),
		"new disk": each(func(c *pc) func() {
			sure := s.one("sure", 3) == 0
			return func() {
				if sure {
					c.away()
					*c = pc{w: c.w, id: c.id, fail: c.fail, l: c.l, read: c.read, told: c.told}
				}
			}
		}),
		"a minute": func() func() {
			sure := s.one("sure", 3) == 0
			return func() {
				if sure {
					s.w.aMinute()
				}
			}
		},
		"cannot begin": now(func(c *pc) {
			if m := c.mind(); m.some() && !m.begun {
				c.leave("the disk is full")
			}
		}),
		"idle": now(func(c *pc) {
			if m := c.mind(); !m.some() {
				c.leave("")
			}
		}),
		"restart": func() func() {
			return func() {
				s.w.build()
				s.again()
			}
		},
	}
}

// again: the project side has just started. It knows of nobody, and every computer comes back to it.
func (s *story) again() {
	clear(s.missed)
	for _, c := range s.cs {
		if c.d != nil {
			c.away()
			c.back()
		}
	}
}

// stay are the computers that are there in the end. One of them may be gone for good, and then that is told as often as
// the project side is started.
func (s *story) stay() []*pc {
	k := s.one("gone for good", len(s.cs)+1)
	if k == len(s.cs) {
		return s.cs
	}
	s.cs[k].away()
	s.w.side.MachineLost(s.w.ctx, s.cs[k].id, "the machine went offline")
	return slices.Delete(slices.Clone(s.cs), k, k+1)
}

func (s *story) write(now bool) {
	id, err := s.w.side.Hub.Message(s.w.ctx, threads.Message{Thread: s.thread, Text: "And now this", Trust: "human", Steer: now})
	// One that the apps show was said, also when whoever said it got no answer.
	if !s.w.wrong(err, s.rt.Fatalf) || slices.ContainsFunc(s.w.events(eventlog.ThreadStream(s.thread)), func(ev *pb.StreamEvent) bool { return ev.Id == id }) {
		s.said = append(s.said, &told{id: id})
	}
}

func (s *story) resolve() {
	_ = s.w.side.Hub.Act(s.w.ctx, s.thread, "resolve")
	for _, m := range s.said {
		m.done = true
	}
}

func (s *story) reopen() {
	j, _ := s.w.q.GetJournal(s.w.ctx, s.thread)
	was := s.w.thread(s.thread).State
	_ = s.w.side.Hub.Act(s.w.ctx, s.thread, "reopen")
	if is := s.w.thread(s.thread).State; is != was && (was == "done" || was == "failed") {
		s.opened = int(j.N)
	}
	// What nobody has heard yet, of a thread that could not begin, goes on with the next look for those.
	s.w.side.Hub.PlaceStrays(s.w.ctx)
}

func (s *story) pick(harness, model string) {
	err := s.w.side.Hub.SetModel(s.w.ctx, s.thread, harness, model, "you")
	if err == nil || s.w.thread(s.thread).State != "done" {
		s.w.wrong(err, s.rt.Fatalf)
	}
}

// work is the next thing that an agent does.
func (s *story) work(c *pc) func() {
	what, how := s.one("what", 9), []string{"failed", "limited", "blank"}[s.one("how", 3)]
	return func() {
		if c.left || c.run == "" || !c.mind().some() {
			return
		}
		switch what {
		case 0, 1, 2:
			c.end(how)
		case 3, 4, 5:
			c.end("done")
		case 6:
			c.step()
		default:
			c.say(fmt.Sprintf("This is line %d.", len(c.log)+1))
		}
	}
}

// journal is how the project side has the agent's journal, and what waits. settled: the agent has not heard yet that its
// work is over, so nor is what the journal has open to do any more, whatever becomes of it on its computer until then.
func (s *story) journal() (n int, idle, settled bool, waits []string) {
	j, err := s.w.side.Journals.Read(s.w.ctx, s.thread)
	if err != nil {
		s.rt.Fatal(err)
	}
	idle = j.Idle
	for _, i := range j.Mail {
		switch i.Do {
		case "", "go on":
			waits = append(waits, i.Id)
		case "settle":
			idle, settled, waits = true, true, nil
		}
	}
	return int(j.N), idle, settled, waits
}

// check is what is so after every step.
func (s *story) check() {
	th := s.w.thread(s.thread)
	n, idle, _, waits := s.journal()
	_, none := s.w.q.ActiveRunForThread(s.w.ctx, s.thread)
	switch still := slices.Contains([]string{"paused", "done", "failed"}, th.State); {
	case th.InTurn && (still || none != nil):
		s.fail("the thread is in a turn, and %s: %v", th.State, none)
	case !th.InTurn && !still && (!idle && n > s.opened || len(waits) > 0):
		s.fail("the thread is between turns, and its agent has something to do: idle %v, %v waits", idle, waits)
	}
	s.apps()
}

// last is the run that had the thread's agent last, and its computer.
func (s *story) last() (string, *pc) {
	if len(s.begun) == 0 {
		return "", nil
	}
	run := s.begun[len(s.begun)-1]
	return run, s.at(s.w.run(run).MachineID.String)
}

func (s *story) at(machine string) *pc {
	return s.cs[slices.IndexFunc(s.cs, func(c *pc) bool { return c.id == machine })]
}

func (s *story) beat(c *pc) {
	last, had := s.last()
	over := had == c && slices.Contains([]string{"finished", "failed"}, s.w.run(last).State)
	was := s.w.thread(s.thread).InTurn
	c.beat()
	if over && c.d != nil && !slices.Contains(c.runs(), last) {
		s.missed[last]++
	}
	run, err := s.w.q.ActiveRunForThread(s.w.ctx, s.thread)
	th := s.w.thread(s.thread)
	still := th.State == "paused" || th.State == "done" // somebody did that at the same time
	if err == nil && run.ID == c.run && was && !c.left && c.mind().some() && !th.InTurn && !still {
		s.fail("a heartbeat ended a turn that the agent on %s has not ended", c.id)
	}
	s.beaten = c
}

// handed: a thread's next run waits for the computer that had its agent until that has brought all of its work, unless
// that is away or takes longer than a minute. It waits for nobody else.
func (s *story) handed() {
	for _, r := range s.w.runs(s.thread) {
		if slices.Contains(s.begun, r.ID) {
			continue
		}
		at := s.at(r.MachineID.String)
		last, had := s.last()
		given := at.d != nil && slices.ContainsFunc(at.l.assigned(), func(a *pb.RunAssigned) bool { return a.Run.Id == r.ID })
		other, soon := had != nil && had != at, time.Since(r.CreatedAt.Time) < time.Minute
		// Nobody has heard yet that it is away, or that a minute is over, before the next heartbeat.
		here := other && had.d != nil && s.there[had.id] && soon
		switch {
		case given && here && had.brings(last):
			s.fail("%s begins while %s still has %s", r.ID, had.id, last)
		case given:
			s.begun = append(s.begun, r.ID)
		case r.State != "queued" || at.d == nil || !s.there[at.id]:
		case other && had.d != nil && soon && (had.brings(last) || s.missed[last] < 2 && !slices.Contains(had.told, last)):
		case s.beaten == at || !other || here:
			s.fail("%s waits for nobody after %s", r.ID, last)
		}
	}
	for _, c := range s.cs {
		s.there[c.id] = c.d != nil
	}
	s.beaten = nil
}

// end lets everything come to its end, with room on the key.
func (s *story) end() {
	s.w.mayCost(0)
	s.w.calm(s.stay()...)
	s.over()
}

// over is what is so when nothing happens any more.
func (s *story) over() {
	th := s.w.thread(s.thread)
	n, idle, settled, waits := s.journal()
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
	case th.State != "paused" && th.State != "done" && (len(waits) > 0 || !idle && !m.broken):
		s.fail("the thread is %s and its agent has something to do: %v %+v", th.State, waits, m)
	case th.State == "failed" && !m.broken && !m.failed,
		th.State != "failed" && !settled && m.at > s.opened && (m.broken || m.rest && len(m.open) > 0) && th.State != "paused" && th.State != "done":
		// It may be either when it was stopped right after its turn had failed.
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
	if r, err := s.w.q.ActiveRunForThread(s.w.ctx, s.thread); err == nil {
		for _, c := range s.cs {
			if c.run == r.ID && !c.left && c.model != th.Model {
				s.fail("its agent has the model %q, not %q", c.model, th.Model)
			}
		}
	}
	s.shown(log)
	s.apps()
}

// shown: the apps have every event of the journal once, in its order, and see each run that is over as that, unless the
// project's side was stopped before it could say so.
func (s *story) shown(log []*pb.AgentLine) {
	var want, got []string
	for _, l := range log {
		if l.Event != nil {
			want = append(want, l.Run+":"+l.Event.Id)
		}
	}
	runs := map[string]string{}
	for _, r := range s.w.runs(s.thread) {
		runs[r.ID] = r.State
	}
	steps, sees := 0, map[string]string{}
	for _, ev := range s.w.events(eventlog.ThreadStream(s.thread)) {
		if run, id, _ := strings.Cut(ev.Id, ":"); runs[run] != "" && strings.HasPrefix(id, "e") {
			got = append(got, ev.Id)
		}
		if r := ev.GetRunPlaced().GetRun(); r != nil {
			sees[r.Id] = r.State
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
	for run, state := range runs {
		if (state == "finished" || state == "failed") && sees[run] != state && !s.cut {
			s.fail("the apps see run %s as %q", run, sees[run])
		}
	}
}

// apps: the apps are shown the thread as it is, on its page and on its card. An app has both, and keeps the newest of all.
func (s *story) apps() {
	th := s.w.thread(s.thread)
	cards, err := s.w.q.EventsByID(s.w.ctx, store.EventsByIDParams{Stream: eventlog.ChatStream("p1"), ID: "card:" + s.thread})
	if err != nil {
		s.rt.Fatal(err)
	}
	var card []*pb.StreamEvent
	for _, r := range cards {
		ev := &pb.StreamEvent{}
		if err := protojson.Unmarshal(r.Body, ev); err != nil {
			s.rt.Fatal(err)
		}
		card = append(card, ev)
	}
	stands := func(at *pb.Thread) bool {
		return at.GetState() == th.State && at.GetActive() == th.InTurn && at.GetReason() == th.Reason
	}
	var keeps *pb.Thread
	for _, evs := range [][]*pb.StreamEvent{s.w.events(eventlog.ThreadStream(s.thread)), card} {
		var last *pb.Thread
		for _, ev := range evs {
			if at := cmp.Or(ev.GetThreadState().GetThread(), ev.GetThreadStarted().GetThread(), ev.GetThreadFinished().GetThread()); at != nil {
				last = at
				if at.UpdatedMs >= keeps.GetUpdatedMs() {
					keeps = at
				}
			}
		}
		if !stands(last) {
			s.fail("the apps are shown %v", last)
		}
	}
	if !stands(keeps) || !th.InTurn && (keeps.GetLatest() != th.Latest || !s.cut && keeps.GetUpdatedMs() != th.UpdatedAt.Time.UnixMilli()) {
		s.fail("the apps keep %v", keeps)
	}
}

// fail says what is wrong and how everything stands.
func (s *story) fail(format string, args ...any) {
	s.rt.Helper()
	var b strings.Builder
	fmt.Fprintf(&b, format+"\n", args...)
	th := s.w.thread(s.thread)
	fmt.Fprintf(&b, "thread: %s, in turn %v, %q, says %q, at %d\n", th.State, th.InTurn, th.Reason, th.Latest, th.UpdatedAt.Time.UnixMilli())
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
