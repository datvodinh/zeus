//go:build integration

package schedules

import (
	"context"
	"testing"
	"time"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestARunIsOverOnceItsThreadIs(t *testing.T) {
	cases := []struct {
		name          string
		notify        string
		failed        bool
		exit          int32
		state         string
		wantExit      int32
		event, posted string
	}{
		{name: "a success is quiet by default", state: "succeeded", event: "schedule.run_finished"},
		{name: "a success posts when asked", notify: "always", state: "succeeded", event: "schedule.run_finished", posted: "Report finished."},
		{name: "a failure posts its exit code", failed: true, exit: 3, state: "failed", wantExit: 3, event: "schedule.run_failed", posted: "Report failed (exit 3)."},
		{name: "a failure with no exit code counts as 1", failed: true, state: "failed", wantExit: 1, event: "schedule.run_failed", posted: "Report failed (exit 1)."},
		{name: "a failure is quiet when told never", notify: "never", failed: true, exit: 3, state: "failed", wantExit: 3, event: "schedule.run_failed"},
		{name: "exit 124 from the script runner is a timeout", failed: true, exit: 124, state: "timed_out", wantExit: 124, event: "schedule.run_timed_out", posted: "Report timed out after 600s."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			ctx := context.Background()
			in := script("Report")
			in.Notify = c.notify
			sc := w.set(in)
			th := w.fire(sc, time.Now())
			if _, err := w.log.Append(ctx, eventlog.ThreadStream(th.ID), &pb.StreamEvent{Id: "x:t:script", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{ExitCode: c.exit, Output: "the script's output"}}}); err != nil {
				t.Fatal(err)
			}
			w.rests(th.ID, map[bool]string{true: "failed", false: "done"}[c.failed])
			runs, _ := w.s.Runs(ctx, sc.Id)
			if len(runs) != 1 || runs[0].State != c.state || runs[0].ExitCode != c.wantExit || runs[0].Log != "the script's output" || runs[0].EndedMs == 0 {
				t.Fatalf("runs = %v", runs)
			}
			if kinds := w.h.kinds(eventlog.SchedulesStream("p1")); kinds[len(kinds)-1] != c.event {
				t.Errorf("last event = %s, want %s", kinds[len(kinds)-1], c.event)
			}
			chat := w.h.on(eventlog.ChatStream("p1"))
			if c.posted == "" {
				if len(chat) != 0 {
					t.Fatalf("posted in the chat: %v", chat)
				}
				return
			}
			if len(chat) != 1 || chat[0].GetChatMessage().GetText() != c.posted || chat[0].GetChatMessage().Outputs[0].Url != "schedule:"+sc.Id+":"+runs[0].Id {
				t.Fatalf("chat = %v, want %q with a link to the log", chat, c.posted)
			}
			w.rests(th.ID, "failed")
			if again, _ := w.s.Runs(ctx, sc.Id); again[0].State != c.state || len(w.h.on(eventlog.ChatStream("p1"))) != 1 {
				t.Errorf("a thread that came to rest twice changed its run or posted again")
			}
		})
	}
}

func TestOfThreadIsTheScheduleAThreadRunsFor(t *testing.T) {
	w := newWorld(t)
	sc := w.set(script("Report"))
	th := w.fire(sc, time.Now())
	if got, err := w.s.OfThread(context.Background(), th.ID); err != nil || got.Id != sc.Id || got.Name != "Report" {
		t.Errorf("OfThread = %v: %v", got, err)
	}
	if got, err := w.s.OfThread(context.Background(), "thr_other"); err != nil || got.Id != "" {
		t.Errorf("OfThread of a thread no schedule started = %v, want an empty schedule: %v", got, err)
	}
}

func TestDecidedTurnsAWaitingScheduleOnOrPausesIt(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	on, off, already := w.set(script("On")), w.set(script("Off")), w.set(script("Already"))
	w.exec(`UPDATE schedules SET state = 'pending_approval', next_run_at = NULL WHERE id IN ($1, $2)`, on.Id, off.Id)
	w.s.Decided(ctx, "schedule:"+on.Id, "allowed", "u9", Asking(on))
	w.s.Decided(ctx, "schedule:"+off.Id, "denied", "u9", Asking(off))
	w.s.Decided(ctx, "schedule:"+already.Id, "denied", "u9", Asking(already))
	w.s.Decided(ctx, "schedule:sch_nope", "allowed", "u9", "")
	if r := w.row(on.Id); r.State != "active" || !r.NextRunAt.Valid || Of(r).ApprovedBy != "u9" {
		t.Errorf("allowed: %+v", r)
	}
	if r := w.row(off.Id); r.State != "paused" || r.NextRunAt.Valid {
		t.Errorf("denied: %+v", r)
	}
	if r := w.row(already.Id); r.State != "active" {
		t.Errorf("a schedule that was not waiting became %s", r.State)
	}
	chat := w.h.on(eventlog.ChatStream("p1"))
	if len(chat) != 1 || chat[0].GetQuietLine().GetText() != `Schedule "On" is on, Every 1h` {
		t.Errorf("chat = %v", chat)
	}
}

func TestListShowsRecentRunsAndUpcomingTimes(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.exec(`INSERT INTO projects (id, name) VALUES ('p2', 'Two')`)
	sc := w.set(script("Report"))
	other := script("Elsewhere")
	other.Project = "p2"
	w.set(other)
	for i := range 20 {
		w.exec(`INSERT INTO schedule_runs (id, schedule_id, for_at, state, attempt) VALUES ($1, $2, now() - $3 * interval '1 hour', 'succeeded', 1)`, "sr_"+string(rune('a'+i)), sc.Id, i+1)
	}
	w.exec(`INSERT INTO schedule_runs (id, schedule_id, for_at, state, attempt) SELECT 'sr_retry', schedule_id, for_at, 'failed', 2 FROM schedule_runs WHERE id = 'sr_a'`)
	list, err := w.s.List(ctx, "p1")
	if err != nil || len(list) != 1 {
		t.Fatalf("List(p1) = %v, %v", list, err)
	}
	got := list[0]
	if got.LastState != "failed" || len(got.Recent) != 14 || got.Recent[0].Id != "sr_retry" || got.Recent[1].Id != "sr_b" {
		t.Errorf("last %s, %d recent, first two %s %s; want the latest attempt of each time, 14 at most", got.LastState, len(got.Recent), got.Recent[0].Id, got.Recent[1].Id)
	}
	if len(got.UpcomingMs) != 4 || got.UpcomingMs[0] != got.NextRunMs || got.UpcomingMs[1]-got.UpcomingMs[0] != time.Hour.Milliseconds() {
		t.Errorf("upcoming = %v", got.UpcomingMs)
	}
	all, err := w.s.List(ctx, "")
	if err != nil || len(all) != 2 {
		t.Errorf("List of every project = %d schedules, %v", len(all), err)
	}
}

func TestRequestAnswersTheSchedulesScreen(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	res, err := w.s.Request(ctx, "u1", &pb.Request{Params: &pb.Request_ScheduleSet{ScheduleSet: &pb.ScheduleSet{Schedule: script("Report")}}})
	if err != nil {
		t.Fatal(err)
	}
	id := res.GetSchedule().GetId()
	res, err = w.s.Request(ctx, "u1", &pb.Request{Params: &pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: "p1"}}})
	if err != nil || len(res.GetSchedules().GetSchedules()) != 1 {
		t.Fatalf("list = %v, %v", res, err)
	}
	res, err = w.s.Request(ctx, "u1", &pb.Request{Params: &pb.Request_ScheduleAct{ScheduleAct: &pb.ScheduleAct{Id: id, Action: "delete"}}})
	if err != nil || res.GetSchedule().GetState() != "deleted" {
		t.Fatalf("a person's delete = %v, %v", res, err)
	}
	res, err = w.s.Request(ctx, "u1", &pb.Request{Params: &pb.Request_ScheduleRuns{ScheduleRuns: &pb.ScheduleRuns{Id: id}}})
	if err != nil || res.GetScheduleHistory() == nil {
		t.Fatalf("runs = %v, %v", res, err)
	}
	_, err = w.s.Request(ctx, "u1", &pb.Request{Params: &pb.Request_ProjectList{}})
	wantCode(t, err, "bad_request")
}
