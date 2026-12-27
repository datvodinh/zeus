//go:build integration

package threads_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/project/threads"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

const aKey = "claude-code:api_key"

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.pool.Exec(w.ctx, sql, args...); err != nil {
		w.t.Fatalf("%q: %v", sql, err)
	}
}

// onAKey has Claude Code run on a key that may cost five dollars a day, everywhere. The owner lives where it is another
// day than in UTC, for an hour at least; today is the day there.
func (w *world) onAKey() (today func() string) {
	w.t.Helper()
	zone := "Pacific/Kiritimati"
	if time.Now().UTC().Hour() < 11 {
		zone = "Etc/GMT+12"
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		w.t.Fatal(err)
	}
	w.exec(`INSERT INTO settings (key, value) VALUES ('workspace', jsonb_build_object('dailySpendCapUsd', 5, 'timeZone', $1::text))`, zone)
	w.runsOn("", "api_key")
	return func() string { return time.Now().In(loc).Format(time.DateOnly) }
}

// runsOn has a computer, or every one, say what Claude Code runs on there: api_key or subscription.
func (w *world) runsOn(machine, kind string) {
	w.t.Helper()
	w.exec(`UPDATE machines SET facts = facts || jsonb_build_object('signIns', jsonb_build_array(jsonb_build_object('harness', 'claude-code', 'state', 'yes', 'kind', $2::text)))
		WHERE $1 IN ('', id)`, machine, kind)
}

// mayCost is what a key may cost a day, 0 for any amount.
func (w *world) mayCost(usd float64) {
	w.t.Helper()
	w.exec(`UPDATE settings SET value = value || jsonb_build_object('dailySpendCapUsd', $1::float8) WHERE key = 'workspace'`, usd)
	w.side.Hub.SettingsChanged(w.ctx)
}

// paid is a turn that has cost that much.
func (c *pc) paid(usd float64) {
	c.say("I am at it.")
	c.end("done")
	c.log[len(c.log)-1].Event.GetTurnEnd().CostUsd = usd
	c.post(100, true)
}

// Bug: the apps heard late or never what a key had cost, and at its limit it took no thread on later days either.
// Property: whatever turns, reports, restarts, new days and new limits come, the apps show the limit and what the key has cost
// since the owner's day began, and it takes threads while that and what your other computers have spent is under the limit.
func TestTheAppsShowWhatAKeyCostToday(t *testing.T) {
	w := projectWorld(t)
	_, c := w.agentAtWork()
	today := w.onAKey()
	rapid.Check(t, func(rt *rapid.T) {
		w.exec(`DELETE FROM usage_meters`)
		w.build()
		var seen uint64
		if evs := w.events(eventlog.FleetStream); len(evs) > 0 {
			seen = evs[len(evs)-1].Seq
		}
		// over: the day has ended, and nothing happened since that takes note of it.
		on, cost, known, over := aKey, 0.0, false, false
		elsewhere, limit := 0.0, 5.0
		w.mayCost(limit)
		steps := map[string]func(*rapid.T){
			"a turn": func(rt *rapid.T) {
				usd := float64(rapid.IntRange(0, 12).Draw(rt, "quarters")) / 4
				c.paid(usd)
				if on != aKey || usd == 0 {
					return
				}
				if over {
					cost, over = 0, false
				}
				cost, known = cost+usd, true
			},
			"a report": func(rt *rapid.T) {
				on = rapid.SampledFrom([]string{aKey, "claude-code:subscription"}).Draw(rt, "login")
				w.side.Hub.UsageReport(w.ctx, &pb.UsageReport{Run: c.run, Usage: &pb.Usage{Login: on, Provider: "anthropic", Status: "allowed"}})
				known = known || on == aKey
			},
			"a restart": func(*rapid.T) {
				w.build()
				on = aKey                                                      // as its computer says
				w.side.Hub.SpentElsewhere(map[string]float64{aKey: elsewhere}) // the broker says it before anything else goes on
			},
			"another computer": func(rt *rapid.T) {
				was := elsewhere
				elsewhere = float64(rapid.IntRange(0, 12).Draw(rt, "quarters")) / 4
				if less := w.side.Hub.SpentElsewhere(map[string]float64{aKey: elsewhere}); less != (elsewhere < was) {
					rt.Fatalf("%v after %v dollars elsewhere: what waited may go on: %v", elsewhere, was, less)
				}
			},
			"another limit": func(rt *rapid.T) {
				limit = float64(rapid.IntRange(0, 9).Draw(rt, "dollars"))
				w.mayCost(limit)
			},
			"the day ends": func(*rapid.T) {
				w.exec(`UPDATE usage_meters SET spend_day = spend_day - 1`)
				over = cost > 0
			},
			"housekeeping": func(*rapid.T) {
				w.side.Hub.EndSpendDay(w.ctx)
				if over {
					cost, over = 0, false
				}
			},
			"": func(rt *rapid.T) {
				if over {
					return
				}
				evs, err := w.log.Since(w.ctx, eventlog.FleetStream, seen, 1000)
				if err != nil {
					rt.Fatal(err)
				}
				var shown *pb.Usage
				for _, ev := range evs {
					if ev.Id == "usage:"+aKey {
						shown = ev.GetUsage().GetUsage()
					}
				}
				if (shown != nil) != known || shown.GetSpendTodayUsd() != cost || known && shown.SpendCapUsd != limit {
					rt.Fatalf("the apps show %v, want %v dollars of %v", shown, cost, limit)
				}
				if cost > 0 && w.count(`SELECT count(*) FROM usage_meters WHERE spend_day = $1::text::date`, today()) != 1 {
					rt.Fatalf("the cost is not of %s, the owner's day", today())
				}
				cs, err := w.side.Hub.Candidates(w.ctx)
				if err != nil {
					rt.Fatal(err)
				}
				if takes := slices.Contains(cs[0].Harnesses, "claude-code"); on == aKey && takes != (limit == 0 || cost+elsewhere < limit) {
					rt.Fatalf("at %v and %v dollars of %v the key takes a thread: %v", cost, elsewhere, limit, takes)
				}
			},
		}
		rt.Repeat(steps)
	})
}

// spent has the key cost that much today, and no more elsewhere. What waited for room goes on.
func (w *world) spent(usd float64) {
	w.t.Helper()
	w.exec(`INSERT INTO usage_meters (login, provider, spend_day, spend_today_usd) VALUES ($1, 'anthropic', now()::date, $2)
		ON CONFLICT (login) DO UPDATE SET spend_day = excluded.spend_day, spend_today_usd = excluded.spend_today_usd`, aKey, usd)
	w.side.Hub.SpentElsewhere(nil)
	w.side.Hub.SettingsChanged(w.ctx)
}

// Bug: an agent that was still there took your next message also at the daily limit of its key, and the one after that.
// Property: whatever turns cost, and however days end and the limit moves, no turn begins on a key at its limit. What you
// say then waits and the thread says why, or a computer has it where the agent is on a plan. It is heard once, in order.
func TestNoTurnBeginsOnAKeyAtItsDailyLimit(t *testing.T) {
	begin := storyWorld(t)
	rapid.Check(t, func(rt *rapid.T) {
		s := begin(rt)
		defer s.resolve()
		s.settle()
		w, elsewhere, limit := s.w, 0.0, 5.0
		steps := map[string]func(){
			"you write": func() { s.write(s.one("now", 2) == 0) },
			"a turn ends": func() {
				if c := s.some(); c.turn() != "" {
					c.end("done")
					c.log[len(c.log)-1].Event.GetTurnEnd().CostUsd = s.quarters()
				}
			},
			"it goes on by itself": func() {
				if c := s.some(); !c.left && c.run != "" {
					c.say("One more thing.")
				}
			},
			"another computer": func() {
				elsewhere = s.quarters()
				if w.side.Hub.SpentElsewhere(map[string]float64{aKey: elsewhere}) {
					w.side.Hub.ReplacePaused(w.ctx)
				}
			},
			"another limit": func() {
				limit = float64(s.one("dollars", 10))
				w.mayCost(limit)
			},
			"the day ends": func() {
				w.exec(`UPDATE usage_meters SET spend_day = spend_day - 1`)
				w.side.Hub.EndSpendDay(w.ctx)
			},
			"away": func() { s.some().away() },
			"back": func() { s.some().back() },
			"a restart": func() {
				w.build()
				w.side.Hub.SpentElsewhere(map[string]float64{aKey: elsewhere})
				s.again()
			},
		}
		ran := map[string]bool{} // the turns that ran after the last step
		all := map[string]func(*rapid.T){"": func(rt *rapid.T) {
			s.rt = rt
			s.check()
			u, _ := w.q.GetUsage(w.ctx, aKey)
			room, works, there := limit == 0 || u.SpendTodayUsd+elsewhere < limit, false, false
			for _, c := range s.cs {
				now := c.turn()
				if now != "" && !ran[now] && c.d != nil && s.onKey(c) && !room {
					s.fail("a turn began on %s at %v and %v dollars of %v", c.id, u.SpendTodayUsd, elsewhere, limit)
				}
				ran[now], works, there = true, works || now != "" || c.d == nil, there || c.d != nil
			}
			th := w.thread(s.thread)
			if th.InTurn && !works {
				s.fail("the thread is in a turn that nobody works on")
			}
			if th.State == "paused" && there && (room || th.Reason != "The API key has reached its daily limit") {
				s.fail("the thread waits at %v and %v dollars of %v", u.SpendTodayUsd, elsewhere, limit)
			}
		}}
		for name, step := range steps {
			all[name] = func(rt *rapid.T) {
				s.rt = rt
				step()
				s.settle()
			}
		}
		rt.Repeat(all)
		s.rt = rt
		s.end()
	})
}

// Bug: when the meter of a key could not be read, a thread was placed on it as if it had room.
// Property: whichever query fails at the limit of a key, no agent is given anything that begins a turn on it.
func TestNoFailedReadIsRoomForAThread(t *testing.T) {
	w := projectWorld(t)
	hook := w.inBetween()
	th, c := w.agentAtWork()
	c.end("done")
	c.post(100, true)
	w.onAKey()
	w.spent(5)
	was := len(c.l.events())
	for what, do := range map[string]func(){
		"a thread begins": func() {
			_, _ = w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Pages", Goal: "Make a page", Harness: "claude-code"})
		},
		"you write": func() {
			_, _ = w.side.Hub.Message(w.ctx, threads.Message{Thread: th, Text: "And in blue", Trust: "human"})
		},
		"its heart beats": c.beat,
	} {
		for n := 1; hook.Break(n, do); n++ {
			if slices.ContainsFunc(c.l.events()[was:], func(ev *pb.Event) bool { return ev.GetRunAssigned() != nil || ev.GetRunInput() != nil }) {
				t.Fatalf("%s and query %d fails: an agent begins a turn on a key at its limit", what, n)
			}
		}
	}
}

// someKeys begins a story with nothing spent. On m1 Claude Code runs on the key, and on m2 perhaps.
func (w *world) someKeys(rt *rapid.T) {
	w.runsOn("m2", rapid.SampledFrom([]string{"api_key", "subscription"}).Draw(rt, "m2 is on"))
	w.mayCost(5)
	w.spent(0)
}

// onKey says whether Claude Code runs on the key on a computer.
func (s *story) onKey(c *pc) bool {
	return s.w.count(`SELECT count(*) FROM machines WHERE id = $1 AND facts @> '{"signIns": [{"kind": "api_key"}]}'`, c.id) == 1
}

// limit is the step after which the key is at its limit, or has room again.
func (s *story) limit() func() {
	usd := 9 * float64(s.one("spent", 2)) // of the five that it may cost
	return func() { s.w.spent(usd) }
}

func (s *story) some() *pc { return s.cs[s.one("computer", len(s.cs))] }

func (s *story) quarters() float64 { return float64(s.one("quarters", 13)) / 4 }

// settle has the computers hear all and say all, and begin what there is to do, as a daemon does at once.
func (s *story) settle() {
	for was := ""; ; {
		var stands []any
		for _, c := range s.cs {
			for c.hear() {
			}
			if !c.left && c.run != "" && c.mind().some() && c.turn() == "" {
				c.say("I am at it.")
			}
			c.post(1000, true)
			stands = append(stands, c.run, len(c.log), c.stored, c.finished, len(c.l.events()))
		}
		now := fmt.Sprintln(stands...)
		if now == was {
			return
		}
		was = now
	}
}

// turn is the one that runs, or "".
func (c *pc) turn() string {
	if c.run == "" || c.left || !c.mind().turn {
		return ""
	}
	for _, l := range slices.Backward(c.log) {
		if string(l.Body) == "turn" {
			return fmt.Sprint(c.run, " ", l.N)
		}
	}
	return ""
}

// Bug: of two reports of a meter at once, the apps could be shown the earlier one last.
// Property: wherever in one report another one comes, the last that the apps are shown is what the meter says by then.
func TestTheLastTheAppsAreShownOfAMeterIsWhatItSays(t *testing.T) {
	w := newWorld(t)
	hook := w.inBetween()
	report := func(full float64) func() {
		return func() {
			w.side.Hub.UsageReport(w.ctx, &pb.UsageReport{Usage: &pb.Usage{Login: aKey, Provider: "anthropic", Status: "allowed", Utilization: full}})
		}
	}
	for n := 1; hook.Before(n, report(0.2), report(0.1)); n++ {
		us, err := w.side.Hub.Usages(w.ctx)
		if err != nil {
			t.Fatal(err)
		}
		evs := w.events(eventlog.FleetStream)
		if shown := evs[len(evs)-1].GetUsage().GetUsage(); shown.GetUtilization() != us[0].Utilization {
			t.Fatalf("before query %d: the apps show %v, the meter says %v", n, shown.GetUtilization(), us[0].Utilization)
		}
	}
}
