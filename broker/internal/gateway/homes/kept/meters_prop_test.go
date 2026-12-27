package kept

import (
	"context"
	"maps"
	"math"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: with one key on two computers the apps showed only what the one that spoke last had spent on it.
// Property: whatever each computer says of its keys and when, and however often the broker starts again, the apps have one
// meter of each key with what it has cost today on all of them, live as in a replay, and each computer the others' part.
func TestAKeyOnSeveralComputersHasOneCost(t *testing.T) {
	t.Parallel()
	const day = 24 * 60 * 60 * 1000
	logins, machines := []string{"claude-code:api_key", "computer-use:api_key"}, []string{"linux", "mac", "windows"}
	type key struct{ login, machine string }
	rapid.Check(t, func(rt *rapid.T) {
		ctx := context.Background()
		store, midnight, seq := newMemory(), int64(day), uint64(0)
		open := func() *Log {
			l := New(store)
			l.Midnight = func() int64 { return midnight }
			if err := l.Load(ctx); err != nil {
				rt.Fatal(err)
			}
			return l
		}
		l := open()
		cost, last := map[key]float64{}, map[string]uint64{}
		on := func(login string, but string) (usd float64) {
			for k, c := range cost {
				if k.login == login && k.machine != but {
					usd += c
				}
			}
			return usd
		}
		rt.Repeat(map[string]func(*rapid.T){
			"a turn": func(rt *rapid.T) {
				k := key{rapid.SampledFrom(logins).Draw(rt, "login"), rapid.SampledFrom(machines).Draw(rt, "machine")}
				cost[k] = float64(rapid.IntRange(0, 12).Draw(rt, "quarters")) / 4
				at := midnight + 1
				if rapid.IntRange(0, 3).Draw(rt, "heard late") == 0 {
					at = midnight - 1
				}
				seq++
				ev := &pb.StreamEvent{Id: "usage:" + k.login, Seq: seq, TsMs: at, Body: &pb.StreamEvent_Usage{Usage: &pb.UsageUpdated{Usage: &pb.Usage{Login: k.login, SpendTodayUsd: cost[k]}}}}
				if at < midnight {
					cost[k] = 0
				}
				last[k.login] = seq
				live := l.Shown(Row{Stream: eventlog.FleetStream, Machine: k.machine, Event: ev})
				l.Keep(ctx, eventlog.FleetStream, k.machine, ev, 0)
				if again := l.Between(eventlog.FleetStream, seq-1, seq); len(again) != 1 || !proto.Equal(again[0], live) {
					rt.Fatalf("a replay has %v, and live it was %v", again, live)
				}
			},
			"a day": func(*rapid.T) {
				midnight += day
				clear(cost)
			},
			"a restart": func(*rapid.T) { l = open() },
			"": func(rt *rapid.T) {
				shown, evs := map[string]uint64{}, l.Between(eventlog.FleetStream, 0, math.MaxInt64)
				for _, ev := range evs {
					u := ev.GetUsage().GetUsage()
					if shown[u.Login] = ev.Seq; u.SpendTodayUsd != on(u.Login, "") {
						rt.Fatalf("the apps have %v dollars on %s, want %v", u.SpendTodayUsd, u.Login, on(u.Login, ""))
					}
				}
				if len(evs) != len(last) || !maps.Equal(shown, last) {
					rt.Fatalf("the apps have the meters %v, want each once: %v", evs, last)
				}
				for _, m := range machines {
					told := l.Elsewhere(m)
					for _, login := range logins {
						if told[login] != on(login, m) {
							rt.Fatalf("%s hears of %v dollars on %s, want %v", m, told[login], login, on(login, m))
						}
					}
					if slices.Contains(slices.Collect(maps.Values(told)), 0) {
						rt.Fatalf("%s hears of keys that cost nothing: %v", m, told)
					}
				}
			},
		})
	})
}
