//go:build integration

package threads_test

import (
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"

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
	w.exec(`UPDATE machines SET facts = facts || '{"signIns": [{"harness": "claude-code", "state": "yes", "kind": "api_key"}]}'`)
	return func() string { return time.Now().In(loc).Format(time.DateOnly) }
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
		w.exec(`UPDATE settings SET value = value || '{"dailySpendCapUsd": 5}' WHERE key = 'workspace'`)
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
				w.exec(`UPDATE settings SET value = value || jsonb_build_object('dailySpendCapUsd', $1::float8) WHERE key = 'workspace'`, limit)
				w.side.Hub.SettingsChanged(w.ctx)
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
