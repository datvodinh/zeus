package e2e

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// The coordinator side of schedules: it creates them (they wait in the Inbox) and widens them (they wait again).
const coordSchedules = `{"rules":[
 {"match":["chat.message","make a nightly backup"],"steps":[
   {"mcp":"schedule_create","args":{"name":"Nightly backup","cron":"0 2 * * *","kind":"script","run":"echo nightly","notify":"always"}},
   {"mcp":"post_message","args":{"text":"Created {{last.id}}, waiting for you in the Inbox."}}]},
 {"match":["chat.message","\"text\":\"sch_"],"steps":[
   {"mcp":"schedule_update","args":{"id":"{{env.text}}","name":"Nightly backup","cron":"0 2 * * *","kind":"script","run":"echo nightly","notify":"always","secrets":["openrouter/api-key"]}},
   {"mcp":"post_message","args":{"text":"Updated: {{last.state}}"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

func setSchedule(t *testing.T, app *stack.App, sc *pb.Schedule) *pb.Schedule {
	t.Helper()
	return app.Do(&pb.Request_ScheduleSet{ScheduleSet: &pb.ScheduleSet{Schedule: sc}}).GetSchedule()
}

func actSchedule(app *stack.App, id, action string) (*pb.Response, error) {
	return app.Try(&pb.Request_ScheduleAct{ScheduleAct: &pb.ScheduleAct{Id: id, Action: action}})
}

func scheduleRuns(app *stack.App, id string) []*pb.ScheduleRun {
	return app.Do(&pb.Request_ScheduleRuns{ScheduleRuns: &pb.ScheduleRuns{Id: id}}).GetScheduleHistory().GetRuns()
}

func getSchedule(t *testing.T, app *stack.App, project, id string) *pb.Schedule {
	t.Helper()
	for _, sc := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: project}}).GetSchedules().GetSchedules() {
		if sc.Id == id {
			return sc
		}
	}
	t.Fatalf("schedule %s not listed", id)
	return nil
}

// waitRuns waits until the schedule's history has runs whose states (newest first) satisfy f.
func waitRuns(t *testing.T, app *stack.App, id, what string, f func([]*pb.ScheduleRun) bool) []*pb.ScheduleRun {
	t.Helper()
	var runs []*pb.ScheduleRun
	stack.Eventually(t, 60*time.Second, what, func() bool {
		runs = scheduleRuns(app, id)
		return f(runs)
	})
	return runs
}

func states(runs []*pb.ScheduleRun) string {
	var s []string
	for _, r := range runs {
		s = append(s, r.State)
	}
	return strings.Join(s, ",")
}

func chatSays(t *testing.T, app *stack.App, project, text string) *pb.ChatMessage {
	t.Helper()
	return app.Wait("chat:"+project, 60*time.Second, "chat says "+text, func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && strings.Contains(m.Text, text)
	}).GetChatMessage()
}

// Script schedules from the app: they run on a computer with their secret, report exit codes and logs, stop at
// their time limit, honour overlap, fire on their own at their time, and pause, resume and delete.
func TestScriptSchedules(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Ops")
	b.StartCoordinator(coordSchedules)
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true})
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Name: "openrouter/api-key", Env: "dev", Value: "sk-or-test-1234"}})
	app.Subscribe("schedules:" + pr.Id)

	// 1. A script that succeeds, with its secret in the environment and never in the log.
	ok := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Backup", Every: "6h", Kind: "script", Notify: "always",
		Run: `test "$OPENROUTER_API_KEY" = "sk-or-test-1234" && echo has-key; echo backed-up`, Secrets: []string{"openrouter/api-key"}})
	if ok.State != "active" || ok.Label == "" || ok.NextRunMs < time.Now().Add(5*time.Hour).UnixMilli() || ok.Overlap != "skip" || ok.Catchup != "latest:1h" || ok.Retries != 2 || ok.TimeoutS != 600 {
		t.Fatalf("new schedule %+v", ok)
	}
	if _, err := actSchedule(app, ok.Id, "run_now"); err != nil {
		t.Fatal(err)
	}
	runs := waitRuns(t, app, ok.Id, "backup succeeded", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if r := runs[0]; r.ExitCode != 0 || !strings.Contains(r.Log, "has-key") || !strings.Contains(r.Log, "backed-up") || strings.Contains(r.Log, "sk-or-test") || r.MachineName != "runner" || r.Attempt != 1 || r.EndedMs < r.StartedMs {
		t.Fatalf("backup run %+v", r)
	}
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "runner" && mc.LastActiveMs < runs[0].StartedMs {
			t.Fatalf("runner's last activity %d is before its run at %d", mc.LastActiveMs, runs[0].StartedMs)
		}
	}
	done := chatSays(t, app, pr.Id, "Backup finished.")
	if len(done.Outputs) != 1 || done.Outputs[0].Kind != "log" {
		t.Fatalf("finished message %+v", done)
	}
	if sc := getSchedule(t, app, pr.Id, ok.Id); sc.LastState != "succeeded" {
		t.Fatalf("list last state %q", sc.LastState)
	}
	// The Schedules screen follows the project's schedules stream: each change in order, runs without their logs.
	if got := scheduleKinds(app, pr.Id, ok.Id); got != "schedule.created,schedule.fired,schedule.run_started,schedule.run_finished" {
		t.Fatalf("schedule events %s", got)
	}
	for _, ev := range app.Events("schedules:" + pr.Id) {
		if r := ev.GetScheduleEvent().GetRun(); r != nil && r.Log != "" {
			t.Fatal("a run log on the schedules stream")
		}
	}

	// 2. A script that fails: its own exit code is reported and it is not retried.
	bad := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Lint", Every: "6h", Kind: "script", Run: "echo boom; exit 3"})
	_, _ = actSchedule(app, bad.Id, "run_now")
	runs = waitRuns(t, app, bad.Id, "lint failed", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "failed" })
	if runs[0].ExitCode != 3 || !strings.Contains(runs[0].Log, "boom") {
		t.Fatalf("failed run %+v", runs[0])
	}
	chatSays(t, app, pr.Id, "Lint failed (exit 3).")
	time.Sleep(2 * time.Second)
	if n := len(scheduleRuns(app, bad.Id)); n != 1 {
		t.Fatalf("a script's own failure retried: %d runs", n)
	}

	// 3. A script past its time limit is stopped.
	slow := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Slow", Every: "6h", Kind: "script", Run: "echo start; sleep 30", TimeoutS: 1})
	_, _ = actSchedule(app, slow.Id, "run_now")
	runs = waitRuns(t, app, slow.Id, "slow timed out", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "timed_out" })
	if runs[0].ExitCode != 124 || runs[0].EndedMs == 0 || runs[0].EndedMs-runs[0].StartedMs > 15000 {
		t.Fatalf("timed out run %+v", runs[0])
	}
	chatSays(t, app, pr.Id, "Slow timed out after 1s.")
	if got := scheduleKinds(app, pr.Id, slow.Id); !strings.HasSuffix(got, "schedule.run_timed_out") {
		t.Fatalf("slow events %s", got)
	}

	// 4. Overlap "skip": a second firing while one runs is recorded as skipped.
	skip := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Sync", Every: "6h", Kind: "script", Run: "sleep 4; echo synced", Notify: "never"})
	_, _ = actSchedule(app, skip.Id, "run_now")
	waitRuns(t, app, skip.Id, "sync running", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "running" })
	_, _ = actSchedule(app, skip.Id, "run_now")
	waitRuns(t, app, skip.Id, "sync skipped then succeeded", func(r []*pb.ScheduleRun) bool {
		return strings.Contains(states(r), "skipped") && strings.Contains(states(r), "succeeded") && !strings.Contains(states(r), "running")
	})

	// 5. Overlap "queue": one waits for the running one, a third is skipped; the queued one runs next.
	q := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Index", Every: "6h", Kind: "script", Run: "sleep 3; echo indexed", Overlap: "queue", Notify: "never"})
	_, _ = actSchedule(app, q.Id, "run_now")
	waitRuns(t, app, q.Id, "index running", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "running" })
	_, _ = actSchedule(app, q.Id, "run_now")
	waitRuns(t, app, q.Id, "index queued", func(r []*pb.ScheduleRun) bool { return strings.Contains(states(r), "queued") })
	_, _ = actSchedule(app, q.Id, "run_now")
	runs = waitRuns(t, app, q.Id, "queued run finished", func(r []*pb.ScheduleRun) bool {
		n := 0
		for _, x := range r {
			if x.State == "succeeded" {
				n++
			}
		}
		return n == 2
	})
	if !strings.Contains(states(runs), "skipped") || len(runs) != 3 {
		t.Fatalf("queue history %s", states(runs))
	}

	// 6. A one-off at a time fires on its own.
	at := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Once", AtMs: time.Now().Add(3 * time.Second).UnixMilli(), Kind: "script", Run: "echo once", Notify: "never"})
	waitRuns(t, app, at.Id, "one-off fired", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if sc := getSchedule(t, app, pr.Id, at.Id); sc.NextRunMs != 0 {
		t.Fatalf("one-off still has a next run: %d", sc.NextRunMs)
	}

	// 7. Pause clears the next run and records when, resume sets it and forgets the pause, delete removes it.
	before := time.Now().UnixMilli()
	if r, _ := actSchedule(app, ok.Id, "pause"); r.GetSchedule().State != "paused" || r.GetSchedule().NextRunMs != 0 || r.GetSchedule().PausedMs < before {
		t.Fatalf("paused %+v", r.GetSchedule())
	}
	if sc := getSchedule(t, app, pr.Id, ok.Id); sc.PausedMs < before {
		t.Fatalf("listed without when it was paused: %d", sc.PausedMs)
	}
	if r, _ := actSchedule(app, ok.Id, "resume"); r.GetSchedule().State != "active" || r.GetSchedule().NextRunMs == 0 || r.GetSchedule().PausedMs != 0 {
		t.Fatalf("resumed %+v", r.GetSchedule())
	}
	if _, err := actSchedule(app, ok.Id, "delete"); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 5*time.Second, "pause, resume and delete events", func() bool {
		return strings.HasSuffix(scheduleKinds(app, pr.Id, ok.Id), "schedule.paused,schedule.updated,schedule.deleted")
	})
	for _, sc := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: pr.Id}}).GetSchedules().GetSchedules() {
		if sc.Id == ok.Id {
			t.Fatal("deleted schedule still listed")
		}
	}

	// 8. Bad input is refused with the reason.
	for _, bad := range []*pb.Schedule{
		{Project: pr.Id, Name: "", Every: "1h", Kind: "script", Run: "x"},
		{Project: pr.Id, Name: "Fast", Every: "10s", Kind: "script", Run: "x"},
		{Project: pr.Id, Name: "Two", Every: "1h", Cron: "* * * * *", Kind: "script", Run: "x"},
		{Project: pr.Id, Name: "Empty", Every: "1h", Kind: "script"},
		{Project: pr.Id, Name: "Goal", Every: "1h", Kind: "agent"},
		{Project: pr.Id, Name: "Tz", Every: "1h", Kind: "script", Run: "x", Tz: "Mars/Olympus"},
	} {
		if _, err := app.Try(&pb.Request_ScheduleSet{ScheduleSet: &pb.ScheduleSet{Schedule: bad}}); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

// Schedules the coordinator makes wait in the Inbox with exactly what they may do; widening one asks again;
// production schedules from the app ask too; an agent schedule opens a labelled thread.
func TestScheduleApprovals(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Ops")
	b.StartCoordinator(coordSchedules)
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", Scenario: `{"rules":[{"match":["Write the changelog"],"steps":[{"text":"Changelog written."}]}]}`})

	// 1. The coordinator creates one: it is pending, the Inbox shows the trigger and grant, Run Now is refused.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "make a nightly backup"}})
	ap := app.Wait("inbox", 30*time.Second, "schedule approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Action == "schedule"
	}).GetApprovalRequested().Approval
	if ap.Detail != "echo nightly" || ap.ThreadTitle != "New schedule" || ap.Why == "" || !strings.Contains(strings.Join(ap.Facts, ";"), "runs on dev") {
		t.Fatalf("schedule card %+v", ap)
	}
	var id string
	for _, sc := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: pr.Id}}).GetSchedules().GetSchedules() {
		if sc.Name == "Nightly backup" {
			id = sc.Id
			if sc.State != "pending_approval" || sc.NextRunMs != 0 || sc.CreatedBy != "coordinator" {
				t.Fatalf("pending schedule %+v", sc)
			}
		}
	}
	if _, err := actSchedule(app, id, "run_now"); err == nil || !strings.Contains(err.Error(), "Inbox") {
		t.Fatalf("run now on a pending schedule: %v", err)
	}
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: ap.Id, Decision: "allow", Scope: "once"}})
	app.Wait("chat:"+pr.Id, 20*time.Second, "schedule on line", func(ev *pb.StreamEvent) bool {
		l := ev.GetQuietLine()
		return l != nil && strings.Contains(l.Text, `"Nightly backup" is on`)
	})
	if sc := getSchedule(t, app, pr.Id, id); sc.State != "active" || sc.NextRunMs == 0 || sc.ApprovedBy == "" {
		t.Fatalf("approved schedule %+v", sc)
	}

	// 2. The coordinator widens it with a secret: it waits again, showing the secret; denying pauses it.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: id}})
	ap2 := app.Wait("inbox", 30*time.Second, "widened schedule approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Action == "schedule" && a.Approval.Id != ap.Id
	}).GetApprovalRequested().Approval
	if !strings.Contains(strings.Join(ap2.Facts, ";"), "secrets openrouter/api-key") {
		t.Fatalf("widened card facts %v", ap2.Facts)
	}
	chatSays(t, app, pr.Id, "Updated: pending_approval")
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: ap2.Id, Decision: "deny"}})
	stack.Eventually(t, 10*time.Second, "denied schedule paused", func() bool { return getSchedule(t, app, pr.Id, id).State == "paused" })

	// 3. A production schedule from the app also waits; an approved agent schedule opens a labelled thread.
	prod := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Prod report", Every: "24h", Kind: "agent", Goal: "Write the changelog", Env: "prod"})
	if prod.State != "pending_approval" {
		t.Fatalf("prod schedule %+v", prod)
	}
	pap := app.Wait("inbox", 30*time.Second, "prod schedule approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Action == "schedule" && a.Approval.Detail == "Write the changelog"
	}).GetApprovalRequested().Approval
	if pap.Risk != "high" || pap.Env != "prod" {
		t.Fatalf("prod schedule card %+v", pap)
	}
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: pap.Id, Decision: "deny"}})

	agent := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Changelog", Every: "24h", Kind: "agent", Goal: "Write the changelog", Notify: "always"})
	_, _ = actSchedule(app, agent.Id, "run_now")
	th := app.Wait("chat:"+pr.Id, 30*time.Second, "scheduled thread", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadStarted()
		return s != nil && s.Thread.Title == "Changelog"
	}).GetThreadStarted().Thread
	if !strings.HasPrefix(th.ScheduleLabel, "Scheduled · ") {
		t.Fatalf("scheduled thread label %q", th.ScheduleLabel)
	}
	runs := waitRuns(t, app, agent.Id, "agent run succeeded", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if runs[0].Thread != th.Id || !strings.Contains(runs[0].Log, "Changelog written.") {
		t.Fatalf("agent run %+v", runs[0])
	}
	chatSays(t, app, pr.Id, "Changelog finished.")
}

// Infrastructure failures retry with backoff, then report; missed runs follow the catch-up rule after downtime.
func TestScheduleRetriesAndCatchup(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-schedule-retry", "1s"}})
	br, app := b.Owner()
	pr := newProject(t, app, "Ops")
	b.StartCoordinator(coordSchedules)

	// 1. A computer whose script runner is missing: each attempt fails to start, retries run, then it reports.
	broken := b.Pair(app, stack.MachineOpts{Name: "broken", Role: "code", Bins: map[string]string{"script": "/nonexistent/sh"}, HostScripts: true})
	sc := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Flaky", Every: "6h", Kind: "script", Run: "echo hi", Retries: 1, Runtime: "host"})
	_, _ = actSchedule(app, sc.Id, "run_now")
	runs := waitRuns(t, app, sc.Id, "two failed attempts", func(r []*pb.ScheduleRun) bool {
		return len(r) == 2 && r[0].State == "failed" && r[1].State == "failed"
	})
	if runs[0].Attempt != 2 || runs[1].Attempt != 1 || runs[0].ForMs != runs[1].ForMs {
		t.Fatalf("attempts %+v", runs)
	}
	chatSays(t, app, pr.Id, "Flaky failed")
	time.Sleep(2 * time.Second)
	if n := len(scheduleRuns(app, sc.Id)); n != 2 {
		t.Fatalf("retried past the limit: %d runs", n)
	}
	_, _ = actSchedule(app, sc.Id, "delete")
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == broken.Name {
			app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mc.Id, Decision: "revoke"}})
		}
	}

	// 2. The broker is down for five hours. "none" records the miss and waits for the next time;
	// "latest:3h" records the miss and runs the latest time still inside its window once.
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true})
	none := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Hourly none", Every: "1h", Kind: "script", Run: "echo none", Catchup: "none", Notify: "never"})
	latest := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Hourly latest", Every: "1h", Kind: "script", Run: "echo latest", Catchup: "latest:3h", Notify: "never"})
	b.Stop()
	b.SQL(`UPDATE schedules SET next_run_at = now() - interval '5 hours' WHERE id = ANY($1)`, []string{none.Id, latest.Id})
	b.Start()
	app = br.Open()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")

	app.Subscribe("schedules:" + pr.Id)
	waitRuns(t, app, none.Id, "none: missed", func(r []*pb.ScheduleRun) bool { return len(r) >= 1 })
	time.Sleep(3 * time.Second)
	if runs = scheduleRuns(app, none.Id); states(runs) != "missed" {
		t.Fatalf("catchup none history %s", states(runs))
	}
	if got := scheduleKinds(app, pr.Id, none.Id); !strings.HasSuffix(got, "schedule.missed") {
		t.Fatalf("missed events %s", got)
	}
	if next := getSchedule(t, app, pr.Id, none.Id).NextRunMs; next < time.Now().UnixMilli() {
		t.Fatalf("next run still in the past: %d", next)
	}
	runs = waitRuns(t, app, latest.Id, "latest: missed then one catch-up run", func(r []*pb.ScheduleRun) bool {
		return strings.Contains(states(r), "missed") && strings.Contains(states(r), "succeeded")
	})
	if len(runs) != 2 {
		t.Fatalf("catchup latest history %s", states(runs))
	}
	var missed, ran *pb.ScheduleRun
	for _, r := range runs {
		if r.State == "missed" {
			missed = r
		} else {
			ran = r
		}
	}
	if age := time.Now().UnixMilli() - ran.ForMs; ran.ForMs <= missed.ForMs || age > (3*time.Hour+time.Minute).Milliseconds() {
		t.Fatalf("caught up the wrong time: missed %d ran %d", missed.ForMs, ran.ForMs)
	}
}

// scheduleKinds lists one schedule's event kinds on the project's schedules stream, in order.
func scheduleKinds(app *stack.App, project, id string) string {
	var out []string
	for _, ev := range app.Events("schedules:" + project) {
		if e := ev.GetScheduleEvent(); e != nil && e.Schedule.GetId() == id {
			out = append(out, ev.Kind)
		}
	}
	return strings.Join(out, ",")
}
