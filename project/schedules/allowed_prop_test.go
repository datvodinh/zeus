//go:build integration

package schedules

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Bug: the coordinator could have a script run that you had denied, or that it had changed while its schedule was paused.
// Property: whatever the coordinator and a person do with a schedule, and whenever a run begins, it runs a script that a
// person saved, allowed, resumed or ran as it is.
func TestAScheduleRunsOnlyWhatAPersonAllowed(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	rapid.Check(t, func(rt *rapid.T) {
		n, ok, id := 0, map[string]bool{}, ""
		tool := func(name string, more map[string]any) {
			args := map[string]any{"id": id, "name": "Report", "kind": "script", "every": "1h", "overlap": "queue"}
			maps.Copy(args, more)
			_, _ = w.s.Tool(ctx, "p1", name, args)
		}
		script := func() string { n++; return fmt.Sprintf("make %s-%d", id, n) }
		now := func() string { return Of(w.row(id)).Run }
		act := func(what string) {
			if _, err := w.s.Act(ctx, "Ada", id, what, false); err == nil && what != "pause" {
				ok[now()] = true
			}
		}
		decide := func(status string) {
			if sc := Of(w.row(id)); sc.State == "pending_approval" {
				w.s.Decided(ctx, "schedule:"+id, status, "Ada", Asking(sc))
				ok[sc.Run] = ok[sc.Run] || status == "allowed"
			}
		}
		save := func() {
			sc := Of(w.row(id))
			sc.Run = script()
			w.set(sc)
			ok[sc.Run] = true
		}
		first := script()
		tool("schedule_create", map[string]any{"run": first})
		all, err := w.s.List(ctx, "p1")
		if err != nil {
			rt.Fatal(err)
		}
		id = all[len(all)-1].Id
		begun := len(w.h.started)
		steps := map[string]func(){
			"it changes the script": func() { tool("schedule_update", map[string]any{"run": script()}) }, "it changes the time": func() { tool("schedule_update", map[string]any{"run": now(), "every": "2h"}) },
			"it runs it": func() { tool("schedule_run_now", nil) }, "it pauses it": func() { tool("schedule_pause", nil) },
			"you run it": func() { act("run_now") }, "you pause it": func() { act("pause") }, "you resume it": func() { act("resume") }, "you save it": save,
			"you allow it": func() { decide("allowed") }, "you deny it": func() { decide("denied") },
			"a run is over": func() {
				w.exec(`UPDATE threads SET state = 'done', in_turn = false WHERE id IN (SELECT thread_id FROM schedule_runs WHERE schedule_id = $1)`, id)
			},
			"a second": func() { w.s.Tick(ctx) },
		}
		names := []string{"a second", "a run is over"}
		for name := range steps {
			names = append(names, name)
		}
		slices.Sort(names)
		for range rapid.IntRange(1, 30).Draw(rt, "steps") {
			step := rapid.SampledFrom(names).Draw(rt, "step")
			steps[step]()
			// What was to be done at once is done by the next second, or here.
			for range 100 {
				if w.s.going.TryLock() {
					w.s.going.Unlock()
					break
				}
				time.Sleep(time.Millisecond)
			}
			w.s.GoOn(ctx)
			w.h.mu.Lock()
			started := slices.Clone(w.h.started[begun:])
			w.h.mu.Unlock()
			for _, a := range started {
				if !ok[a.Goal] {
					rt.Fatalf("%q ran, and no person allowed it: %v", a.Goal, ok)
				}
			}
		}
		if _, err := w.s.Act(ctx, "Ada", id, "delete", true); err != nil {
			rt.Fatal(err)
		}
	})
}
