//go:build integration

package chat_test

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/project/side/sidetest"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// onAKey has Claude Code run on a key everywhere.
func onAKey(t *testing.T, w *sidetest.World) {
	t.Helper()
	set(t, w, `UPDATE machines SET facts = facts || '{"signIns": [{"harness": "claude-code", "state": "yes", "kind": "api_key"}]}'`)
}

// mayCost is your daily limit for a key, 0 for none.
func mayCost(t *testing.T, w *sidetest.World, usd float64) {
	t.Helper()
	set(t, w, `UPDATE settings SET value = value || jsonb_build_object('dailySpendCapUsd', $1::float8) WHERE key = 'workspace'`, usd)
}

// paid is the end of a turn that has cost that much.
func (o *office) paid(usd float64) {
	o.say("Here you are.")
	o.end("completed")
	o.log[len(o.log)-1].Event.GetTurnEnd().CostUsd = usd
	o.post(100, true)
}

// asked is your message, and who has it: "" is nobody.
func asked(t *testing.T, w *sidetest.World, o *office) string {
	t.Helper()
	say(t, w, "And now this")
	for range 3 {
		w.Side.Coordinator.Pass(context.Background(), 0)
	}
	if o.hearAll(); !strings.HasSuffix(states(t, w), "running") {
		return ""
	}
	return o.stay.Run.Harness
}

// Bug: what a project's coordinator did on an API key was in no amount, and went on after the key's daily limit.
// Property: whatever it and other computers spend, and however days end and the limit moves, the apps show today's cost here
// and the key has your message only under the limit. The next agent has it otherwise, and the chat says why.
func TestACoordinatorKeepsToTheDailyLimitOfItsKey(t *testing.T) {
	ctx := context.Background()
	w := offices(t)
	onAKey(t, w)
	w.Online.Remove(w.Online.Get("m1"))
	o := opened(w, "m1", t.Fatalf)
	rapid.Check(t, func(rt *rapid.T) {
		set(t, w, `DELETE FROM projects`)
		set(t, w, `DELETE FROM usage_meters`)
		set(t, w, `DELETE FROM events`)
		hosted(t, w, "p1")
		w.Side.Hub.SpentElsewhere(nil)
		cost, elsewhere, limit, by := 0.0, 0.0, 20.0, ""
		mayCost(t, w, limit)
		rt.Repeat(map[string]func(*rapid.T){
			"you write": func(rt *rapid.T) {
				want, says := "claude-code", ""
				if limit > 0 && cost+elsewhere >= limit {
					want, says = "codex", "Coordinator on Codex for now: Claude's API key has reached its daily limit"
				} else if by == "codex" {
					says = "claude-code: back"
				}
				was := len(told(w.Events(t, eventlog.ChatStream("p1"))))
				if got := asked(t, w, o); got != want {
					rt.Fatalf("at %v and %v dollars of %v %q has your message", cost, elsewhere, limit, got)
				}
				usd := 0.0
				if want == "claude-code" {
					usd = float64(rapid.IntRange(0, 12).Draw(rt, "quarters")) / 4
				}
				o.paid(usd)
				if want == by {
					says = ""
				}
				got := strings.Join(told(w.Events(t, eventlog.ChatStream("p1")))[was:], ", ")
				if got != says {
					rt.Fatalf("%s after %q: the chat says %q", want, by, got)
				}
				cost, by = cost+usd, want
			},
			"another computer": func(rt *rapid.T) {
				elsewhere = float64(rapid.IntRange(0, 12).Draw(rt, "quarters")) / 4
				w.Side.Hub.SpentElsewhere(map[string]float64{"claude-code:api_key": elsewhere})
			},
			"your limit": func(rt *rapid.T) {
				limit = float64(rapid.IntRange(0, 4).Draw(rt, "dollars"))
				mayCost(t, w, limit)
			},
			"the day ends": func(*rapid.T) {
				set(t, w, `UPDATE usage_meters SET spend_day = spend_day - 1`)
				w.Side.Hub.EndSpendDay(ctx)
				cost = 0
			},
			"": func(rt *rapid.T) {
				shown := 0.0
				for _, ev := range w.Events(t, eventlog.FleetStream) {
					if u := ev.GetUsage().GetUsage(); u.GetLogin() == "claude-code:api_key" {
						shown = u.SpendTodayUsd
					}
				}
				if shown != cost {
					rt.Fatalf("the apps show %v dollars, want %v", shown, cost)
				}
			},
		})
	})
}

// With no other agent in your order nobody can answer, and the chat says that it is the limit. On a plan there is none.
func TestNobodyAnswersOnAKeyAtItsDailyLimit(t *testing.T) {
	w, o := atWork(t)
	set(t, w, `UPDATE settings SET value = '{"coordinatorHosts": [{"harness": "claude-code", "model": "a"}], "dailySpendCapUsd": 1}'`)
	o.paid(2)
	if got := asked(t, w, o); got != "claude-code" {
		t.Fatalf("on a plan %q has your message", got)
	}
	onAKey(t, w)
	o.paid(1)
	if got := asked(t, w, o); got != "" || states(t, w) != "done done failed" {
		t.Fatalf("at the limit %q has your message: %s", got, states(t, w))
	}
	const says = "The coordinator can't answer right now: Claude's API key has reached its daily limit. Raise it in the settings under Advanced, or ask again tomorrow"
	if evs := w.Events(t, eventlog.ChatStream("p1")); !slices.ContainsFunc(evs, func(ev *pb.StreamEvent) bool { return ev.GetQuietLine().GetText() == says }) {
		t.Fatalf("the chat has %v", evs)
	}
	mayCost(t, w, 5)
	if got := asked(t, w, o); got != "claude-code" {
		t.Fatalf("with room again %q has your message: %s", got, fmt.Sprint(wakesOf(t, w, "p1")))
	}
}

// A read that failed does not say that a key has room: your message waits for the next look then.
func TestNoFailedReadIsRoomOnAKey(t *testing.T) {
	ctx := context.Background()
	w, o := atWork(t)
	onAKey(t, w)
	mayCost(t, w, 1)
	o.paid(1)
	for n, more := 1, true; more; n++ {
		set(t, w, `DELETE FROM coordinator_state`) // the first host has the next one
		say(t, w, "And now this")
		more = w.Hook.Break(n, func() { w.Side.Coordinator.Pass(ctx, 0) })
		for !strings.HasSuffix(states(t, w), "running") {
			w.Side.Coordinator.Pass(ctx, 0)
		}
		if o.hearAll(); o.stay.Run.Harness != "codex" {
			t.Fatalf("query %d failed, and %s has your message", n, o.stay.Run.Harness)
		}
		o.paid(0)
	}
}

// Bug: what a project's coordinator heard of its plan's limits reached no app, and threads began on a plan at its limit.
// Property: whoever hears of a plan, a coordinator or a thread, the apps show the last word on each of its limits, and a
// thread may begin on it unless it is at one.
func TestTheAppsShowWhatWasHeardOfAPlanLast(t *testing.T) {
	w, o := atWork(t)
	rapid.Check(t, func(rt *rapid.T) {
		set(t, w, `DELETE FROM usage_meters`)
		want := map[string]float64{}
		for range rapid.IntRange(1, 6).Draw(rt, "reports") {
			u := &pb.Usage{Login: "claude-code:subscription", Provider: "anthropic", ResetsMs: time.Now().Add(time.Hour).UnixMilli()}
			u.Status = rapid.SampledFrom([]string{"allowed", "limited"}).Draw(rt, "status")
			for _, name := range rapid.SliceOfDistinct(rapid.SampledFrom([]string{"session", "week"}), rapid.ID[string]).Draw(rt, "limits") {
				want[name] = float64(rapid.IntRange(0, 100).Draw(rt, name)) / 100
				u.Windows = append(u.Windows, &pb.UsageWindow{Name: name, Utilization: want[name]})
			}
			o.ask(&pb.UsageReport{Run: rapid.SampledFrom([]string{o.run(), "r1"}).Draw(rt, "run"), Usage: u})
			evs := w.Events(t, eventlog.FleetStream)
			shown, got := evs[len(evs)-1].GetUsage().GetUsage(), map[string]float64{}
			for _, l := range shown.GetWindows() {
				got[l.Name] = l.Utilization
			}
			if !maps.Equal(got, want) || shown.GetStatus() != u.Status {
				rt.Fatalf("the apps show %v, want it %s with %v", shown, u.Status, want)
			}
			ms, err := w.Side.Hub.Candidates(context.Background())
			if err != nil {
				rt.Fatal(err)
			}
			if takes := slices.Contains(ms[0].Harnesses, "claude-code"); takes != (u.Status == "allowed") {
				rt.Fatalf("on a plan that is %s a thread may begin: %v", u.Status, takes)
			}
		}
	})
}
