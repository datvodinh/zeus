package schedules

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The coordinator side of schedules: it creates them (they wait in the Inbox) and widens them (they wait again).
const coordSchedules = `{"rules":[
 {"match":["chat.message","make a nightly backup"],"steps":[
   {"mcp":"schedule_create","args":{"name":"Nightly backup","cron":"0 2 * * *","kind":"script","run":"echo nightly","notify":"always"}},
   {"mcp":"post_message","args":{"text":"Created {{last.id}}, {{last.state}}."}}]},
 {"match":["chat.message","\"text\":\"sch_"],"steps":[
   {"mcp":"schedule_update","args":{"id":"{{env.text}}","name":"Nightly backup","cron":"0 2 * * *","kind":"script","run":"echo nightly","notify":"always","secrets":["deploy/token"]}},
   {"mcp":"post_message","args":{"text":"Updated: {{last.state}}"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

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

func states(runs []*pb.ScheduleRun) string {
	var s []string
	for _, r := range runs {
		s = append(s, r.State)
	}
	return strings.Join(s, ",")
}

// Script schedules from the app: they run on a computer with their secret, report exit codes and logs, stop at
// their time limit, honour overlap, fire on their own at their time, and pause, resume and delete.
func TestScriptSchedules(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Ops")
	b.StartCoordinator(coordSchedules)
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true})
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
		Kind: "connection", Name: "deploy/token", Description: "The backup target",
		Values: []*pb.CredentialValue{{Key: "DEPLOY_TOKEN", Value: "sk-or-test-1234"}},
	}})
	app.Subscribe("schedules:" + pr.Id)

	// 1. A script that succeeds, with its secret in the environment and never in the log.
	ok := kit.SetSchedule(t, app, &pb.Schedule{
		Project: pr.Id, Name: "Backup", Every: "6h", Kind: "script", Notify: "always",
		Run: `test "$DEPLOY_TOKEN" = "sk-or-test-1234" && echo has-key; echo backed-up`, Secrets: []string{"deploy/token"},
	})
	if ok.State != "active" || ok.Label == "" || ok.NextRunMs < time.Now().Add(5*time.Hour).UnixMilli() || ok.Overlap != "skip" || ok.Catchup != "latest:1h" || ok.Retries != 2 || ok.TimeoutS != 600 {
		t.Fatalf("new schedule %+v", ok)
	}
	if _, err := kit.ActSchedule(app, ok.Id, "run_now"); err != nil {
		t.Fatal(err)
	}
	runs := kit.WaitRuns(t, app, ok.Id, "backup succeeded", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if r := runs[0]; r.ExitCode != 0 || !strings.Contains(r.Log, "has-key") || !strings.Contains(r.Log, "backed-up") || strings.Contains(r.Log, "sk-or-test") || r.MachineName != "runner" || r.Attempt != 1 || r.EndedMs < r.StartedMs {
		t.Fatalf("backup run %+v", r)
	}
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "runner" && mc.LastActiveMs < runs[0].StartedMs {
			t.Fatalf("runner's last activity %d is before its run at %d", mc.LastActiveMs, runs[0].StartedMs)
		}
	}
	done := kit.ChatSays(t, app, pr.Id, "Backup finished.")
	if len(done.Outputs) != 1 || done.Outputs[0].Kind != "log" {
		t.Fatalf("finished message %+v", done)
	}
	if sc := getSchedule(t, app, pr.Id, ok.Id); sc.LastState != "succeeded" {
		t.Fatalf("list last state %q", sc.LastState)
	}
	// The Schedules screen follows the project's schedules stream: each change in order, runs without their logs.
	stack.Eventually(t, 10*time.Second, "the backup's events", func() bool {
		return scheduleKinds(app, pr.Id, ok.Id) == "schedule.created,schedule.fired,schedule.run_started,schedule.run_finished"
	})
	for _, ev := range app.Events("schedules:" + pr.Id) {
		if r := ev.GetScheduleEvent().GetRun(); r != nil && r.Log != "" {
			t.Fatal("a run log on the schedules stream")
		}
	}

	// 2. A script that fails: its own exit code is reported and it is not retried.
	bad := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Lint", Every: "6h", Kind: "script", Run: "echo boom; exit 3"})
	_, _ = kit.ActSchedule(app, bad.Id, "run_now")
	runs = kit.WaitRuns(t, app, bad.Id, "lint failed", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "failed" })
	if runs[0].ExitCode != 3 || !strings.Contains(runs[0].Log, "boom") {
		t.Fatalf("failed run %+v", runs[0])
	}
	kit.ChatSays(t, app, pr.Id, "Lint failed (exit 3).")
	time.Sleep(2 * time.Second)
	if n := len(kit.ScheduleRuns(app, bad.Id)); n != 1 {
		t.Fatalf("a script's own failure retried: %d runs", n)
	}

	// 3. A script past its time limit is stopped.
	slow := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Slow", Every: "6h", Kind: "script", Run: "echo start; sleep 30", TimeoutS: 1})
	_, _ = kit.ActSchedule(app, slow.Id, "run_now")
	runs = kit.WaitRuns(t, app, slow.Id, "slow timed out", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "timed_out" })
	if runs[0].ExitCode != 124 || runs[0].EndedMs == 0 || runs[0].EndedMs-runs[0].StartedMs > 15000 {
		t.Fatalf("timed out run %+v", runs[0])
	}
	kit.ChatSays(t, app, pr.Id, "Slow timed out after 1s.")
	stack.Eventually(t, 10*time.Second, "the slow run's events", func() bool {
		return strings.HasSuffix(scheduleKinds(app, pr.Id, slow.Id), "schedule.run_timed_out")
	})

	// 4. Overlap "skip": a second firing while one runs is recorded as skipped.
	skip := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Sync", Every: "6h", Kind: "script", Run: "sleep 4; echo synced", Notify: "never"})
	_, _ = kit.ActSchedule(app, skip.Id, "run_now")
	kit.WaitRuns(t, app, skip.Id, "sync running", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "running" })
	_, _ = kit.ActSchedule(app, skip.Id, "run_now")
	kit.WaitRuns(t, app, skip.Id, "sync skipped then succeeded", func(r []*pb.ScheduleRun) bool {
		return strings.Contains(states(r), "skipped") && strings.Contains(states(r), "succeeded") && !strings.Contains(states(r), "running")
	})

	// 5. Overlap "queue": one waits for the running one, a third is skipped; the queued one runs next.
	q := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Index", Every: "6h", Kind: "script", Run: "sleep 3; echo indexed", Overlap: "queue", Notify: "never"})
	_, _ = kit.ActSchedule(app, q.Id, "run_now")
	kit.WaitRuns(t, app, q.Id, "index running", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "running" })
	_, _ = kit.ActSchedule(app, q.Id, "run_now")
	kit.WaitRuns(t, app, q.Id, "index queued", func(r []*pb.ScheduleRun) bool { return strings.Contains(states(r), "queued") })
	_, _ = kit.ActSchedule(app, q.Id, "run_now")
	runs = kit.WaitRuns(t, app, q.Id, "queued run finished", func(r []*pb.ScheduleRun) bool {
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
	at := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Once", AtMs: time.Now().Add(3 * time.Second).UnixMilli(), Kind: "script", Run: "echo once", Notify: "never"})
	kit.WaitRuns(t, app, at.Id, "one-off fired", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if sc := getSchedule(t, app, pr.Id, at.Id); sc.NextRunMs != 0 {
		t.Fatalf("one-off still has a next run: %d", sc.NextRunMs)
	}

	// 7. Pause clears the next run and records when, resume sets it and forgets the pause, delete removes it.
	before := time.Now().UnixMilli()
	if r, _ := kit.ActSchedule(app, ok.Id, "pause"); r.GetSchedule().State != "paused" || r.GetSchedule().NextRunMs != 0 || r.GetSchedule().PausedMs < before {
		t.Fatalf("paused %+v", r.GetSchedule())
	}
	if sc := getSchedule(t, app, pr.Id, ok.Id); sc.PausedMs < before {
		t.Fatalf("listed without when it was paused: %d", sc.PausedMs)
	}
	if r, _ := kit.ActSchedule(app, ok.Id, "resume"); r.GetSchedule().State != "active" || r.GetSchedule().NextRunMs == 0 || r.GetSchedule().PausedMs != 0 {
		t.Fatalf("resumed %+v", r.GetSchedule())
	}
	if _, err := kit.ActSchedule(app, ok.Id, "delete"); err != nil {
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

// scheduleCard waits for the Inbox card of a schedule waiting for you that names name, one not in seen.
func scheduleCard(t *testing.T, app *stack.App, name string, seen ...string) *pb.Approval {
	t.Helper()
	var card *pb.Approval
	stack.Eventually(t, 30*time.Second, "the card of schedule "+name, func() bool {
		for _, ev := range app.Events("inbox") {
			if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "schedule" && strings.Contains(a.Detail, name) && !slices.Contains(seen, a.Id) {
				card = a
				return true
			}
		}
		return false
	})
	return card
}

// single-writer D3: the coordinator's schedule that runs a script or names a connection waits for you in the Inbox,
// and so does a change to it; approved it runs, denied it is paused. Schedules from the app are active at once and ask
// nothing, and an agent schedule opens a labelled thread.
func TestTheCoordinatorsScriptScheduleWaitsForYou(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Ops")
	b.StartCoordinator(coordSchedules)
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true, Scenario: `{"rules":[{"match":["Write the changelog"],"steps":[{"text":"Changelog written."}]}]}`})

	// 1. The coordinator makes a script schedule: it shows in the chat and waits for you, with no next run.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "make a nightly backup"}})
	id := app.Wait("chat:"+pr.Id, 30*time.Second, "schedule in chat", func(ev *pb.StreamEvent) bool {
		e := ev.GetScheduleEvent()
		return e != nil && ev.Kind == "schedule.created" && e.Schedule.Name == "Nightly backup"
	}).GetScheduleEvent().Schedule.Id
	if sc := getSchedule(t, app, pr.Id, id); sc.State != "pending_approval" || sc.NextRunMs != 0 || sc.CreatedBy != "coordinator" {
		t.Fatalf("coordinator schedule %+v", sc)
	}
	kit.ChatSays(t, app, pr.Id, "Created "+id+", pending_approval.")
	card := scheduleCard(t, app, "Nightly backup")
	if !strings.Contains(card.Detail, `runs "echo nightly"`) || card.Project != pr.Id {
		t.Fatalf("the card: %+v", card)
	}
	if _, err := kit.ActSchedule(app, id, "run_now"); err == nil {
		t.Fatal("a schedule waiting for you ran")
	}

	// 2. Approved, it is active and runs.
	if err := kit.Resolve(app, card.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	if sc := getSchedule(t, app, pr.Id, id); sc.State != "active" || sc.NextRunMs == 0 {
		t.Fatalf("approved: %+v", sc)
	}
	if _, err := kit.ActSchedule(app, id, "run_now"); err != nil {
		t.Fatalf("run now: %v", err)
	}
	kit.WaitRuns(t, app, id, "the approved script ran", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })

	// 3. Naming a connection, it waits again with a card that says so; denied, it is paused, and an update leaves it so.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: id}})
	kit.ChatSays(t, app, pr.Id, "Updated: pending_approval")
	again := scheduleCard(t, app, "Nightly backup", card.Id)
	if !strings.Contains(again.Detail, "uses the connections deploy/token") {
		t.Fatalf("the second card: %+v", again)
	}
	if err := kit.Resolve(app, again.Id, "deny", "once", nil); err != nil {
		t.Fatal(err)
	}
	if sc := getSchedule(t, app, pr.Id, id); sc.State != "paused" {
		t.Fatalf("denied: %+v", sc)
	}
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: id}})
	kit.ChatSays(t, app, pr.Id, "Updated: paused")

	// 4. A schedule from the app is active at once.
	report := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Report", Every: "24h", Kind: "script", Run: "echo report"})
	if report.State != "active" {
		t.Fatalf("schedule from the app %+v", report)
	}
	n := 0
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "schedule" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("%d schedule cards, want the two of the coordinator's", n)
	}
	_, _ = kit.ActSchedule(app, report.Id, "pause")

	agent := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Changelog", Every: "24h", Kind: "agent", Goal: "Write the changelog", Notify: "always"})
	_, _ = kit.ActSchedule(app, agent.Id, "run_now")
	th := app.Wait("chat:"+pr.Id, 30*time.Second, "scheduled thread", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadStarted()
		return s != nil && s.Thread.Title == "Changelog"
	}).GetThreadStarted().Thread
	if !strings.HasPrefix(th.ScheduleLabel, "Scheduled · ") {
		t.Fatalf("scheduled thread label %q", th.ScheduleLabel)
	}
	runs := kit.WaitRuns(t, app, agent.Id, "agent run succeeded", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if runs[0].Thread != th.Id || !strings.Contains(runs[0].Log, "Changelog written.") {
		t.Fatalf("agent run %+v", runs[0])
	}
	kit.ChatSays(t, app, pr.Id, "Changelog finished.")
}

// Infrastructure failures retry with backoff, then report; missed runs follow the catch-up rule after downtime.
func TestScheduleRetriesAndCatchup(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-schedule-retry", "1s"}})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Ops")
	b.StartCoordinator(coordSchedules)

	// 1. A computer whose script runner is missing: each attempt fails to start, retries run, then it reports.
	broken := b.Pair(app, stack.MachineOpts{Name: "broken", Role: "code", Bins: map[string]string{"script": "/nonexistent/sh"}, HostScripts: true})
	sc := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Flaky", Every: "6h", Kind: "script", Run: "echo hi", Retries: 1, Runtime: "host"})
	_, _ = kit.ActSchedule(app, sc.Id, "run_now")
	runs := kit.WaitRuns(t, app, sc.Id, "two failed attempts", func(r []*pb.ScheduleRun) bool {
		return len(r) == 2 && r[0].State == "failed" && r[1].State == "failed"
	})
	if runs[0].Attempt != 2 || runs[1].Attempt != 1 || runs[0].ForMs != runs[1].ForMs {
		t.Fatalf("attempts %+v", runs)
	}
	kit.ChatSays(t, app, pr.Id, "Flaky failed")
	time.Sleep(2 * time.Second)
	if n := len(kit.ScheduleRuns(app, sc.Id)); n != 2 {
		t.Fatalf("retried past the limit: %d runs", n)
	}
	_, _ = kit.ActSchedule(app, sc.Id, "delete")
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == broken.Name {
			app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mc.Id, Decision: "revoke"}})
		}
	}

	// 2. The broker is down for five hours. "none" records the miss and waits for the next time;
	// "latest:3h" records the miss and runs the latest time still inside its window once.
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true})
	none := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Hourly none", Every: "1h", Kind: "script", Run: "echo none", Catchup: "none", Notify: "never"})
	latest := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Hourly latest", Every: "1h", Kind: "script", Run: "echo latest", Catchup: "latest:3h", Notify: "never"})
	b.Stop()
	// The schedules are where the project's records are: on the coordinator's computer.
	for _, schema := range b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_name = 'schedules' AND (table_schema = 'public' OR table_schema LIKE 'records\_%')`) {
		b.SQL(`UPDATE `+schema+`.schedules SET next_run_at = now() - interval '5 hours' WHERE id = ANY($1)`, []string{none.Id, latest.Id})
	}
	b.Start()
	app = br.Open()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")

	app.Subscribe("schedules:" + pr.Id)
	kit.WaitRuns(t, app, none.Id, "none: missed", func(r []*pb.ScheduleRun) bool { return len(r) >= 1 })
	time.Sleep(3 * time.Second)
	if runs = kit.ScheduleRuns(app, none.Id); states(runs) != "missed" {
		t.Fatalf("catchup none history %s", states(runs))
	}
	if got := scheduleKinds(app, pr.Id, none.Id); !strings.HasSuffix(got, "schedule.missed") {
		t.Fatalf("missed events %s", got)
	}
	if next := getSchedule(t, app, pr.Id, none.Id).NextRunMs; next < time.Now().UnixMilli() {
		t.Fatalf("next run still in the past: %d", next)
	}
	runs = kit.WaitRuns(t, app, latest.Id, "latest: missed then one catch-up run", func(r []*pb.ScheduleRun) bool {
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
