//go:build integration

package threads_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a scheduled run, its next attempt or its end was forgotten when the project's side stopped at the wrong moment.
// Property: wherever it stops, and whichever query fails, each time of a schedule comes to one end, each attempt has one
// thread and never two are at work at once, the chat is told once, and the apps are shown what the records say.
func TestEachTimeOfAScheduleComesToOneEnd(t *testing.T) {
	w := projectWorld(t)
	w.inBetween()
	c := w.pc("m1")
	rapid.Check(t, func(rt *rapid.T) {
		*c = pc{w: w, id: c.id, d: c.d, l: c.l, read: len(c.l.events()), was: len(c.l.events()), fail: rt.Fatalf}
		s := &timed{w: w, rt: rt, c: c, overlap: rapid.SampledFrom([]string{"skip", "queue"}).Draw(rt, "overlap")}
		s.id = w.schedule(&pb.Schedule{Name: "Backup", Kind: "script", Run: "make backup", Every: "1h", Overlap: s.overlap, Notify: "always", Retries: 1})
		steps := map[string]func(){
			"it is time": s.time, "a second": func() { w.side.Schedules.Tick(w.ctx) }, "run now": s.now, "a minute": s.aMinute,
			"hear": func() { s.hear() }, "post": func() { c.post(1000, true) }, "beat": s.beat,
			"it begins": s.begins, "it is done": func() { s.ends("done") }, "it fails": func() { s.ends("failed") }, "no shell": s.noShell,
		}
		names := []string{"it is time", "a second", "run now", "a minute", "hear", "post", "beat", "it begins", "it is done", "it fails", "no shell"}
		for range rapid.IntRange(1, 25).Draw(rt, "steps") {
			do := steps[rapid.SampledFrom(names).Draw(rt, "step")]
			switch n := rapid.IntRange(-20, 25).Draw(rt, "before query"); {
			case n < 1:
				do()
			case rapid.Bool().Draw(rt, "only that fails"):
				w.hook.Break(n, do)
			default:
				w.stopped(n, do)
				c.away()
				c.back()
			}
			if at := w.count(`SELECT count(*) FROM schedule_runs r JOIN threads t ON t.id = r.thread_id WHERE r.schedule_id = $1 AND t.in_turn`, s.id); at > 1 {
				s.fail("%d of them are at work at once", at)
			}
		}
		s.calm()
		s.check()
		if _, err := w.side.Schedules.Act(w.ctx, "Ada", s.id, "pause", true); err != nil {
			rt.Fatal(err)
		}
	})
}

// schedule is a new one of the project, which a person makes.
func (w *world) schedule(sc *pb.Schedule) string {
	w.t.Helper()
	sc.Project = "p1"
	made, err := w.side.Schedules.Set(w.ctx, "Ada", sc)
	if err != nil {
		w.t.Fatal(err)
	}
	return made.Id
}

// timed is a story of one schedule, whose script runs on one computer.
type timed struct {
	w           *world
	rt          *rapid.T
	c           *pc
	id, overlap string
	thread      string // whose agent the computer has
	due         []time.Time
	asked, sure int // how often it was to run now, and how often that was accepted
}

func (s *timed) exec(sql string, args ...any) {
	if _, err := s.w.pool.Exec(s.w.ctx, sql, args...); err != nil {
		s.rt.Fatal(err)
	}
}

// time has its next time come, unless that is there already.
func (s *timed) time() {
	var at time.Time
	if s.w.pool.QueryRow(s.w.ctx, `UPDATE schedules SET next_run_at = now() - interval '1 second' WHERE id = $1 AND next_run_at > now() RETURNING next_run_at`, s.id).Scan(&at) == nil {
		s.due = append(s.due, at)
	}
}

func (s *timed) now() {
	s.asked++
	if _, err := s.w.side.Schedules.Act(s.w.ctx, "Ada", s.id, "run_now", true); !s.w.wrong(err, s.rt.Fatalf) {
		s.sure++
	}
}

func (s *timed) aMinute() {
	s.exec(`UPDATE runs SET created_at = created_at - interval '1 minute'`)
	s.exec(`UPDATE schedule_runs SET created_at = created_at - interval '1 minute' WHERE schedule_id = $1`, s.id)
}

// hear has the computer take the next thing that it was sent. The script of the thread before is over there by then.
func (s *timed) hear() bool {
	c, evs := s.c, s.c.l.events()
	if c.d == nil || c.read == len(evs) {
		return false
	}
	if next := evs[c.read].GetRunAssigned().GetThread().GetId(); next != "" && next != s.thread {
		for tries := 0; c.run != "" && !c.finished; tries++ {
			c.leave("")
			if c.post(1000, true); s.w.hook.Stopped() || tries == 10 {
				return false
			}
		}
		s.thread, c.log, c.stored, c.run = next, nil, 0, ""
	}
	return c.hear()
}

func (s *timed) beat() {
	for s.c.read < s.c.was {
		if !s.hear() {
			break
		}
	}
	s.c.beat()
}

func (s *timed) begins() {
	for s.hear() {
	}
	if c := s.c; c.run != "" && !c.left && !c.mind().begun {
		c.say("Working on it.")
		c.post(1000, true)
	}
}

func (s *timed) ends(how string) {
	if c := s.c; c.run != "" && !c.left && c.mind().turn {
		c.over(how)
	}
}

func (s *timed) noShell() {
	if c := s.c; c.run != "" && !c.left && !c.mind().begun {
		c.leave("could not start script: there is no sh")
		c.post(1000, true)
		c.post(1000, true)
	}
}

// calm lets everything come to its end.
func (s *timed) calm() {
	for round := range 200 {
		s.w.side.Schedules.Tick(s.w.ctx)
		s.w.side.Hub.ShowThreads(s.w.ctx)
		s.w.side.Hub.PlaceStrays(s.w.ctx)
		s.hear()
		s.begins()
		s.ends("done")
		s.c.post(1000, true)
		s.beat()
		s.aMinute()
		open := s.w.count(`SELECT count(*) FROM schedule_runs WHERE schedule_id = $1 AND state IN ('queued', 'running')`, s.id)
		if round > 20 && open+s.w.count(`SELECT count(*) FROM runs WHERE state NOT IN ('finished', 'failed')`) == 0 {
			return
		}
	}
	s.fail("a run never comes to its end")
}

func (s *timed) check() {
	type run struct {
		id, state, thread string
		attempt           int
		at                time.Time
	}
	rows, err := s.w.pool.Query(s.w.ctx, `SELECT id, state, coalesce(thread_id, ''), attempt, for_at FROM schedule_runs WHERE schedule_id = $1 ORDER BY for_at, attempt`, s.id)
	if err != nil {
		s.rt.Fatal(err)
	}
	var runs []run
	for rows.Next() {
		var r run
		if err := rows.Scan(&r.id, &r.state, &r.thread, &r.attempt, &r.at); err != nil {
			s.rt.Fatal(err)
		}
		runs = append(runs, r)
	}
	last := map[int64]run{}
	for _, r := range runs {
		if before, is := last[r.at.UnixMicro()]; is && (before.state != "failed" || r.attempt != before.attempt+1) || !is && r.attempt != 1 {
			s.fail("attempt %d comes after %v", r.attempt, before)
		}
		last[r.at.UnixMicro()] = r
	}
	for _, at := range s.due {
		if _, is := last[at.UnixMicro()]; !is {
			s.fail("its time %v was forgotten", at)
		}
	}
	if now := len(last) - len(s.due); now < s.sure || now > s.asked {
		s.fail("%d times were to run now, and %d were accepted, but %d were recorded", s.asked, s.sure, now)
	}
	item := func(stream, id string) *pb.StreamEvent {
		ev, err := s.w.log.Item(s.w.ctx, stream, id)
		if err != nil {
			s.rt.Fatal(err)
		}
		return ev
	}
	threads := map[string]bool{}
	for _, r := range runs {
		ran, final := r.state == "succeeded" || r.state == "failed", last[r.at.UnixMicro()].id == r.id
		if threads[r.thread] || ran != (r.thread != "") {
			s.fail("%v has not a thread of its own", r)
		}
		threads[r.thread] = r.thread != ""
		if told := item(eventlog.ChatStream("p1"), "sched:"+r.id) != nil; told != (ran && final) {
			s.fail("the chat is told how %v came out: %v, and it is the last attempt: %v", r, told, final)
		}
		if is := item(eventlog.SchedulesStream("p1"), "run:"+r.id).GetScheduleEvent().GetRun(); is.GetState() != r.state || is.GetThread() != r.thread {
			s.fail("the apps are shown %v, and it is %v", is, r)
		}
	}
	if n := s.w.count(`SELECT count(*) FROM threads t WHERE t.title = 'Backup' AND NOT EXISTS (SELECT 1 FROM schedule_runs r WHERE r.thread_id = t.id)`); n > 0 {
		s.fail("%d threads are of no run", n)
	}
}

func (s *timed) fail(format string, args ...any) {
	s.rt.Helper()
	var b strings.Builder
	fmt.Fprintf(&b, format+"\n", args...)
	runs, _ := s.w.side.Schedules.Runs(s.w.ctx, s.id)
	slices.Reverse(runs)
	for _, r := range runs {
		fmt.Fprintf(&b, "%s of %s, attempt %d: %s", r.Id, time.UnixMilli(r.ForMs).Format("15:04:05.000"), r.Attempt, r.State)
		if r.Thread != "" {
			th := s.w.thread(r.Thread)
			fmt.Fprintf(&b, ", thread %s is %s, in a turn: %v", th.ID, th.State, th.InTurn)
		}
		fmt.Fprintln(&b)
	}
	s.rt.Fatal(b.String())
}
