//go:build integration

package threads_test

import (
	"fmt"
	"net/http"
	"testing"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: what could not be read while a run was given to its computer counted as nothing: an agent began without the work
// that another computer had saved, and a script outside of its sandbox.
// Whichever query fails then, a run begins with all that is its, if only with the next look.
func TestARunBeginsWithAllThatIsIts(t *testing.T) {
	w := projectWorld(t)
	w.inBetween()
	w.machine("m1", computers.Facts{})
	w.machine("m2", computers.Facts{Harnesses: []string{"codex", "script"}, HostScripts: true, Sandbox: true, AllAgents: true})
	d, l := w.connect("m2")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.pool.Exec(w.ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE projects SET repository = 'ada/site', instructions = 'Write little.'`)
	backup := w.schedule(&pb.Schedule{Name: "Backup", Kind: "script", Run: "make backup", Runtime: "host", Every: "1h", TimeoutS: 77})
	cut := func(id string) { // off in a turn, by a restart
		exec(`UPDATE runs SET state = 'finished', native_session = 'native' WHERE thread_id = $1`, id)
		exec(`UPDATE threads SET in_turn = true, needs = '{"repo":"ada/site"}' WHERE id = $1`, id)
	}
	was := 0
	look := func() {
		w.side.Schedules.Tick(w.ctx)
		w.side.Hub.PlaceStrays(w.ctx)
		var has []string
		for _, a := range l.assigned()[was:] {
			has = append(has, a.Run.Id)
		}
		w.side.Hub.ReconcileRuns(w.ctx, d, has)
	}
	for name, c := range map[string]struct {
		before func(id string)
		begins string
	}{
		"it was on another computer": {func(id string) {
			run := w.goes(id, "r"+id, "m1")
			if got := w.ask(http.MethodPut, run, `{"kind":"git"}`, "work", 4); got.Code != http.StatusOK {
				t.Fatalf("its work is not kept: %d %s", got.Code, got.Body)
			}
			cut(id)
		}, `1 item, "Write little.", the project's branch true, 4 bytes, session "", 0 s, sandbox false`},
		"it was here, before agents had journals": {func(id string) {
			w.goes(id, "r"+id, "m2")
			cut(id)
		}, `1 item, "Write little.", the project's branch true, 0 bytes, session "native", 0 s, sandbox false`},
		"a script": {func(string) {
			exec(`UPDATE schedules SET next_run_at = now() - interval '1 second' WHERE id = $1`, backup)
		}, `1 item, "Write little.", the project's branch false, 0 bytes, session "", 77 s, sandbox true`},
	} {
		for n, more := 1, true; more; n++ {
			was = len(l.assigned())
			c.before(fmt.Sprintf("t%d-%d", len(name), n))
			more = w.hook.Break(n, look)
			look()
			look()
			as := l.assigned()[was:]
			if len(as) == 0 {
				t.Errorf("%s: query %d fails, and it does not begin", name, n)
			}
			for _, a := range as {
				begins := fmt.Sprintf("%d item, %q, the project's branch %v, %d bytes, session %q, %d s, sandbox %v", len(a.Agent.GetItems()),
					a.ProjectInstructions, a.BaseBranch == stategit.IntegrationBranch, a.Checkpoint.GetSize(), a.Agent.GetSession(), a.TimeoutS, a.Sandbox)
				if begins != c.begins {
					t.Errorf("%s: query %d fails, and it begins with\n%s, not with\n%s", name, n, begins, c.begins)
				}
				for _, ev := range w.events("thread:" + a.Thread.Id) {
					if th := ev.GetThreadState().GetThread(); th != nil && th.State != "working" {
						t.Errorf("%s: query %d fails, and the apps say that it is %s: %s", name, n, th.State, th.Reason)
					}
				}
				w.act(a.Thread.Id, "resolve")
			}
			look()
		}
	}
}

// Bug: a computer that came back while the database failed was not given again what had been on its way to it, and the
// thread stayed "working" with nobody at work.
func TestARunThatGotLostOnItsWayIsSentAgain(t *testing.T) {
	w := projectWorld(t)
	w.inBetween()
	c := w.pc("m1")
	w.start("Make a page")
	c.away()
	w.hook.Break(1, c.back)
	c.beat()
	if n := len(c.l.assigned()); n != 0 {
		t.Fatalf("it was given it %d times, and a heartbeat may be older than that", n)
	}
	c.beat()
	same(t, "it does not say that it has it", c.l.told(t), "goal: Make a page")
}
