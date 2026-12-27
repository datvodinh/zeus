//go:build integration

package chat_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/project/side/sidetest"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Property: whatever a project's coordinator is woken for, and whichever computer goes away, comes back or loses
// everything meanwhile, also when the project's side is stopped in the middle of it: the coordinator does one thing at a
// time, your words before any news, and is done with each once. The chat has every word of it once.
func TestACoordinatorIsDoneWithEachThingOnce(t *testing.T) {
	w := offices(t)
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		s := &tale{w: w, t: t, rt: rt, project: fmt.Sprintf("p%d", n)}
		s.begin()
		steps := map[string]func(*rapid.T){"": func(*rapid.T) { s.check() }}
		for name, step := range s.steps() {
			steps[name] = func(rt *rapid.T) { s.rt = rt; step()() }
		}
		rt.Repeat(steps)
		s.rt = rt
		s.calm()
		s.over()
	})
}

type tale struct {
	w       *sidetest.World
	t       *testing.T
	rt      *rapid.T
	project string
	os      []*office
	home    string    // the computer that you gave the project to
	spent   bool      // the first host is on a key that has cost its day's limit
	limits  int       // so often the chat spoke of that
	was     []wakeRow // the wakes after the last step
	words   int
}

func (s *tale) one(of string, n int) int { return rapid.IntRange(0, n-1).Draw(s.rt, of) }

func (s *tale) begin() {
	set(s.t, s.w, `DELETE FROM projects`)
	signedIn(s.t, s.w, "unknown")
	hosted(s.t, s.w, s.project)
	s.home = "m1"
	for _, id := range []string{"m1", "m2"} {
		if d := s.w.Online.Get(id); d != nil {
			s.w.Online.Remove(d)
		}
		s.os = append(s.os, opened(s.w, id, s.rt.Fatalf))
	}
	s.write()
	s.w.Side.Coordinator.Pass(context.Background(), 0)
}

// steps are what can happen. Each one picks first what is left open in it, and what comes back does it.
func (s *tale) steps() map[string]func() func() {
	ctx, side := context.Background(), func() *sidetest.World { return s.w }
	// Most of it happens on the computer that has the coordinator.
	each := func(do func(o *office) func()) func() func() {
		return func() func() {
			o, other := s.os[0], s.os[1]
			if r, err := side().Q.GetCoordinatorAgent(ctx, s.project); err == nil && r.MachineID == other.id {
				o, other = other, o
			}
			if s.one("the other computer", 6) == 0 {
				o = other
			}
			return do(o)
		}
	}
	now := func(do func(o *office)) func() func() {
		return each(func(o *office) func() { return func() { do(o) } })
	}
	pass := func(passed time.Duration) func() func() {
		return func() func() { return func() { side().Side.Coordinator.Pass(ctx, passed) } }
	}
	post := each(func(o *office) func() {
		lines, heard := 1+s.one("lines", 6), s.one("heard", 4) > 0
		return func() { o.post(lines, heard) }
	})
	steps := map[string]func() func(){
		"write": func() func() { return s.write },
		"news": func() func() {
			return func() { side().Side.Coordinator.Wake(ctx, s.project, "thread.idle", `{"kind":"thread.idle"}`) }
		},
		"pass":  pass(time.Second),
		"go on": pass(time.Second),
		"too long": func() func() {
			if s.one("sure", 3) > 0 {
				return pass(time.Second)()
			}
			return pass(time.Hour)()
		},
		"the first is tried again": func() func() {
			return func() {
				set(s.t, s.w, `UPDATE coordinator_state SET switched_until = now() - interval '1 second' WHERE project_id = $1`, s.project)
			}
		},
		"signed in": func() func() {
			state := []string{"no", "yes"}[s.one("signed in", 2)]
			return func() { signedIn(s.t, s.w, state); s.spent = false }
		},
		"its key": func() func() {
			cost, limit := 25*s.one("cost", 2), 20*s.one("limit", 3)
			return func() {
				onAKey(s.t, s.w)
				mayCost(s.t, s.w, float64(limit))
				set(s.t, s.w, `INSERT INTO usage_meters (login, provider, spend_day, spend_today_usd) VALUES ('claude-code:api_key', 'anthropic', now(), $1)
					ON CONFLICT (login) DO UPDATE SET spend_today_usd = $1`, cost)
				s.spent = limit > 0 && cost >= limit
			}
		},
		"move": func() func() {
			to := s.os[s.one("to", len(s.os))].id
			return func() {
				set(s.t, s.w, `UPDATE projects SET coordinator_machine = $2 WHERE id = $1`, s.project, to)
				s.home = to
				side().Side.Coordinator.HostMoved(ctx, s.project)
			}
		},
		"hear":         now(func(o *office) { o.hear() }),
		"work":         each(s.work),
		"work on":      each(s.work),
		"work and say": each(s.work),
		"post":         post,
		"post more":    post,
		"beat": each(func(o *office) func() {
			beats := 1 + s.one("beats", 3)
			return func() {
				for range beats {
					o.beat()
				}
			}
		}),
		"away": now((*office).away),
		"back": now((*office).back),
		"new disk": now(func(o *office) {
			o.away()
			*o = office{w: o.w, id: o.id, l: o.l, fail: o.fail}
			o.back()
		}),
		"cannot go on": each(func(o *office) func() {
			noLogin := s.one("no sign-in", 2) == 0
			return func() {
				if o.stay != nil && !o.left && o.mind().some() {
					o.leave("no program starts")
					o.noLogin = noLogin
				}
			}
		}),
		"by itself": each(func(o *office) func() {
			do := s.turn()
			return func() {
				if m := o.mind(); o.stay != nil && !o.left && !m.turn && !m.some() && len(m.open) == 0 {
					o.begin()
					do(o)
				}
			}
		}),
		"idle": now(func(o *office) {
			if !o.mind().some() {
				o.leave("")
			}
		}),
		"restart": func() func() { return s.again },
	}
	// In these the project's side has a part.
	parts := []string{"write", "news", "pass", "too long", "move", "post", "beat", "away", "back", "new disk"}
	steps["stopped"] = func() func() {
		do, n := steps[parts[s.one("in", len(parts))]](), 1+s.one("query", 30)
		return func() { s.w.Hook.Stop(n, do); s.again() }
	}
	steps["stopped again"] = steps["stopped"]
	steps["a query fails"] = func() func() {
		do, n := steps[parts[s.one("in", len(parts))]](), 1+s.one("query", 30)
		return func() { s.w.Hook.Break(n, do) }
	}
	steps["another query fails"] = steps["a query fails"]
	return steps
}

func (s *tale) write() {
	if _, err := s.w.Side.Coordinator.Send(context.Background(), ada, &pb.ChatSend{Project: s.project, Text: "And now this"}); err != nil && !s.w.Hook.Stopped() {
		s.rt.Fatal(err)
	}
}

// work is the next thing that a coordinator does, once it heard what there is.
func (s *tale) work(o *office) func() {
	do := s.turn()
	return func() {
		if o.hearAll(); o.stay != nil && !o.left && o.mind().some() {
			do(o)
		}
	}
}

// turn is a word, and what may follow it: the turn's end, of any kind.
func (s *tale) turn() func(o *office) {
	how := map[int]string{0: "error", 1: "limited", 2: "completed", 3: "completed"}[s.one("what", 8)]
	return func(o *office) {
		if s.say(o); how != "" {
			o.end(how)
		}
	}
}

func (s *tale) say(o *office) {
	s.words++
	o.say(fmt.Sprintf("Word %d", s.words))
}

// again: the project's side is started again. It knows of nobody, and every computer comes back to it.
func (s *tale) again() {
	s.w.Again(s.t)
	for _, o := range s.os {
		if o.d != nil {
			o.away()
			o.back()
		}
	}
}

// names are what the chat calls the hosts.
var names = map[string]string{"claude-code": "Claude", "codex": "Codex", "opencode": "OpenCode"}

func isOver(state string) bool { return state == "done" || state == "failed" }

// check is what is so after every step.
func (s *tale) check() {
	now, running := wakesOf(s.t, s.w, s.project), 0
	for k, w := range now {
		if w.State == "running" {
			running++
		}
		if s.spent && w.State == "running" && k < len(s.was) && s.was[k].State == "queued" {
			if r, err := s.w.Q.GetCoordinatorAgent(context.Background(), s.project); err != nil || r.Harness == "claude-code" {
				s.rt.Fatalf("a wake began on a key at its daily limit: %v", err)
			}
		}
		switch {
		case k >= len(s.was):
		case isOver(s.was[k].State) && w != s.was[k]:
			s.rt.Fatalf("one that was over is not any more: %v, now %v", s.was[k], w)
		case s.was[k].State == "queued" && w.State != "queued" && w.Kind != "chat.message":
			for j, o := range s.was {
				if o.State == "queued" && now[j].State == "queued" && o.Kind == "chat.message" {
					s.rt.Fatalf("news came before what you wrote")
				}
			}
		}
	}
	if running > 1 {
		s.rt.Fatalf("%d at once: %v", running, now)
	}
	limits := strings.Count(strings.Join(told(s.w.Events(s.t, eventlog.ChatStream(s.project))), " "), "daily limit")
	if limits > s.limits && !s.spent {
		s.rt.Fatalf("the chat speaks of a daily limit, and there is room")
	}
	s.was, s.limits = now, limits
	if pr, err := s.w.Q.GetProject(context.Background(), s.project); err != nil || pr.CoordinatorMachine != s.home {
		s.rt.Fatalf("the project is on %q and not on %q: %v", pr.CoordinatorMachine, s.home, err)
	}
}

// calm lets everything come to its end: every computer is there, hears all, does its work and says so. One that the project
// does not need may be gone for good.
func (s *tale) calm() {
	if pr, err := s.w.Q.GetProject(context.Background(), s.project); err != nil {
		s.rt.Fatal(err)
	} else if s.one("gone for good", 2) == 0 {
		s.os = slices.DeleteFunc(s.os, func(o *office) bool {
			if o.id == pr.CoordinatorMachine {
				return false
			}
			o.away()
			return true
		})
	}
	stands := func() string {
		var b strings.Builder
		for _, w := range wakesOf(s.t, s.w, s.project) {
			fmt.Fprint(&b, w.State, " ")
		}
		for _, o := range s.os {
			fmt.Fprint(&b, o.run(), " ", o.finished, " ", len(o.log), " ", o.stored, ";")
		}
		return b.String()
	}
	for still, round := 0, 0; still < 4; round++ {
		was := stands()
		if round == 500 {
			s.rt.Fatalf("it never comes to an end: %s", was)
		}
		for _, o := range s.os {
			o.back()
			o.hearAll()
			if o.stay != nil && !o.left && o.mind().some() {
				s.say(o)
				o.end("completed")
			}
			o.post(1000, true)
			o.beat()
		}
		s.w.Side.Coordinator.Pass(context.Background(), time.Second)
		if still++; stands() != was {
			still = 0
		}
	}
}

// over is what is so when nothing happens any more.
func (s *tale) over() {
	ctx, stream := context.Background(), eventlog.ChatStream(s.project)
	var log []*pb.AgentLine
	if r, err := s.w.Q.GetCoordinatorAgent(ctx, s.project); err == nil {
		page, err := s.w.Side.Journals.Page(ctx, r.Agent, 0)
		if err != nil {
			s.rt.Fatal(err)
		}
		log = page.Lines
	}
	had, err := tries(log)
	if err != nil {
		s.rt.Fatal(err)
	}
	marks, ends := map[string]string{}, map[string]int{}
	var shown []string
	on, by, limits := "claude-code", "", 0
	// Bug (2026-12-27): the chat called whatever kept the first host from a wake a limit, and said that it is back before it
	// had done anything. After each answer it names who gave it, and it speaks of no more limits than there were.
	isRight := func() {
		if !strings.HasPrefix(on, by) && !strings.HasPrefix(on, "Coordinator on "+names[by]) {
			s.rt.Fatalf("%s gave an answer, and the chat says %q\n%s", by, on, in(log))
		}
		by = ""
	}
	for _, ev := range s.w.Events(s.t, stream) {
		if ev.GetHostChanged().GetReason() != "back" {
			isRight() // of the answer before it
		}
		for _, said := range told([]*pb.StreamEvent{ev}) {
			on = said
			limits += strings.Count(said, ": limit")
		}
		switch what, id, _ := strings.Cut(ev.Id, ":"); what {
		case "coordinator":
			marks[id] = ev.GetSessionState().GetState()
		case "turn":
			ends[id]++
			if had[id] != nil {
				by = had[id].by
			}
		case "co":
			shown = append(shown, ev.GetChatMessage().GetText())
		}
	}
	isRight()
	if there := strings.Count(in(log), ": end limited "); limits > there {
		s.rt.Fatalf("the chat speaks of %d limits, and there were %d\n%s", limits, there, in(log))
	}
	for _, w := range wakesOf(s.t, s.w, s.project) {
		h := had[w.ID]
		once := w.State == "failed" && ends[w.ID] == 0 ||
			w.State == "done" && ends[w.ID] == 1 && h != nil && h.done && int(w.Attempts) <= h.most
		if !once || marks[w.ID] == "running" {
			s.rt.Fatalf("%v is %+v, it ended %d times, and the chat says %q\n%s", w, h, ends[w.ID], marks[w.ID], in(log))
		}
	}
	if want := words(log); !slices.Equal(shown, want) {
		s.rt.Fatalf("the chat has\n%v\nof\n%v", shown, want)
	}
}
