//go:build integration

package threads_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"example.com/app/project/inbox"
	"example.com/app/project/threads"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a machine was asked for again in the moment of your answer, two threads that began at once both asked, and an Allow was
// lost when the next query failed. Whenever two such things meet, and whichever query fails: you are asked once for a machine,
// and what you say counts, an Allow Once until its thread is resolved.
func TestYouAreAskedOnceForAMachineAndYourWordCounts(t *testing.T) {
	w := projectWorld(t)
	w.inBetween()
	w.computer("m1")
	exec := func(sql string) {
		t.Helper()
		if _, err := w.pool.Exec(w.ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	begins := func(title string) func() {
		return func() {
			if w.count(`SELECT count(*) FROM threads WHERE title = $1 AND state <> 'done'`, title) == 0 {
				_, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: title, Goal: "G", Harness: "claude-code"})
				w.wrong(err, t.Errorf)
			}
		}
	}
	asked := ""
	sees := func() {
		qs, err := w.q.OpenQuestions(w.ctx)
		if err != nil || len(qs) > 1 {
			t.Fatalf("%d questions are open: %v", len(qs), err)
		}
		for _, q := range qs {
			asked = q.ID
		}
	}
	says := func(option int32) func() {
		return func() {
			if w.count(`SELECT count(*) FROM questions WHERE state = 'open' AND id = $1`, asked) > 0 {
				ans := &pb.QuestionAnswer{Id: asked, Answers: []*pb.QuestionAnswerItem{{Chosen: []int32{option}}}}
				err := w.side.Inbox.AnswerQuestion(w.ctx, who.Identity{UserID: "u1", Name: "Ada"}, ans)
				if e := new(wire.Error); !errors.As(err, &e) || e.Code != "conflict" { // the thread was resolved meanwhile
					w.wrong(err, t.Errorf)
				}
			}
		}
	}
	allowedOne := func() {
		if _, err := w.side.Inbox.RequestMachines(w.ctx, "p1", []string{"name-m1"}); err != nil {
			t.Fatal(err)
		}
		sees()
		says(inbox.MachineOnce)()
	}
	looks := func() { w.side.Hub.ReplacePaused(w.ctx) }
	resolves := func() {
		ts, _ := w.q.ListThreadsByState(w.ctx, []string{"working", "needs_you", "paused"})
		for _, th := range ts {
			_, err := w.side.Hub.Resolve(w.ctx, th.ID)
			w.wrong(err, t.Errorf)
		}
	}
	stands := func() string {
		var out []string
		ts, _ := w.q.ListThreads(w.ctx, store.ListThreadsParams{ProjectID: "p1"})
		for _, th := range ts {
			if _, err := w.q.ActiveRunForThread(w.ctx, th.ID); err == nil {
				out = append(out, "it runs")
			} else if th.State != "done" {
				out = append(out, th.Reason)
			}
		}
		slices.Sort(out)
		return fmt.Sprintf("%s; asked %d, once %d, always %d", strings.Join(out, ", "), w.count(`SELECT count(*) FROM questions WHERE state = 'open'`),
			w.count(`SELECT count(*) FROM threads WHERE needs->'granted' ? 'm1'`), w.count(`SELECT count(*) FROM projects WHERE 'm1' = ANY (machines)`))
	}
	const waits = "Waiting for you to allow name-m1"
	for name, c := range map[string]struct {
		before, one, other func()
		ends               string
	}{
		"a place is looked for, and you refuse it":    {begins("A"), looks, says(inbox.MachineNo), "You did not allow name-m1 for this project; asked 0, once 0, always 0"},
		"a place is looked for, and you allow it":     {begins("A"), looks, says(inbox.MachineOnce), "it runs; asked 0, once 1, always 0"},
		"a place is looked for, and you always do":    {begins("A"), looks, says(inbox.MachineAlways), "it runs; asked 0, once 0, always 1"},
		"you allow it, and a place is looked for":     {begins("A"), says(inbox.MachineOnce), looks, "it runs; asked 0, once 1, always 0"},
		"you always do, and a place is looked for":    {begins("A"), says(inbox.MachineAlways), looks, "it runs; asked 0, once 0, always 1"},
		"you allow it, and the thread is resolved":    {begins("A"), func() { says(inbox.MachineOnce)(); resolves() }, resolves, "; asked 0, once 0, always 0"},
		"a thread begins where you had allowed one":   {allowedOne, begins("A"), looks, "it runs; asked 0, once 1, always 0"},
		"two threads begin":                           {func() {}, begins("A"), begins("B"), waits + ", " + waits + "; asked 1, once 0, always 0"},
		"two threads begin where you had allowed one": {allowedOne, begins("A"), begins("B"), waits + ", it runs; asked 1, once 1, always 0"},
	} {
		for how, meets := range map[string]func(n int) bool{
			"the second comes before query %d of the first": func(n int) bool { return w.hook.Before(n, c.other, c.one) },
			"query %d of the first fails":                   func(n int) bool { return w.hook.Break(n, c.one) },
		} {
			for n, more := 1, true; more; n++ {
				exec(`UPDATE projects SET machines = '{}'`)
				c.before()
				sees()
				more = meets(n)
				c.one()
				c.other()
				w.side.Hub.PlaceStrays(w.ctx)
				looks()
				if is := stands(); is != c.ends {
					t.Errorf("%s, "+how+":\n%s, not\n%s", name, n, is, c.ends)
				}
				resolves()
				exec(`DELETE FROM questions`)
			}
		}
	}
}
