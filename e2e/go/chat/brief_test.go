package chat

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerBrief = `{"rules":[
 {"match":["start: push"],"steps":[{"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Push"}},{"text":"pushed"}]},
 {"match":["start: notes"],"steps":[{"text":"Notes written."}]}
]}`

// The daily brief arrives in each project's chat at its time in your time zone, once a day, with the topics you
// picked; a quiet project says nothing needs you. A brief that would repeat the last one is not posted.
func TestDailyBrief(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	quiet := kit.NewProject(t, app, "Quiet")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Scenario: workerBrief, HostScripts: true})

	// Something to report: a resolved thread, one waiting on a push, a schedule that ran.
	done := kit.StartThread(t, app, pr.Id, "start: notes")
	kit.WaitFinished(t, app, done.Id, 1)
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: done.Id, Action: "resolve"}})
	push := kit.StartThread(t, app, pr.Id, "start: push")
	kit.WaitState(t, app, pr.Id, push.Id, "needs_you")
	sc := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Backup", Every: "6h", Kind: "script", Run: "echo ok", Notify: "never"})
	_, _ = kit.ActSchedule(app, sc.Id, "run_now")
	kit.WaitRuns(t, app, sc.Id, "backup ran", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	app.Subscribe("chat:" + quiet.Id)

	// The brief time is this minute in Ho Chi Minh City.
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	kit.SaveSettings(app, func(s *pb.Settings) {
		s.TimeZone, s.BriefTime = "Asia/Ho_Chi_Minh", time.Now().In(loc).Format("15:04")
		s.BriefTopics = []string{"threads", "approvals", "schedules"}
	})
	ev := app.Wait("chat:"+pr.Id, 15*time.Second, "brief in Shop", func(ev *pb.StreamEvent) bool { return ev.GetBriefPosted() != nil })
	brief := ev.GetBriefPosted()
	var lines []string
	for _, it := range brief.Items {
		lines = append(lines, it.State+": "+it.Text)
	}
	got := strings.Join(lines, "\n")
	for _, want := range []string{
		"now: start: push · needs you",
		"done: start: notes · done",
		"now: 1 approval waiting in the Inbox",
		"done: Backup ran 1 time",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("brief lacks %q:\n%s", want, got)
		}
	}
	if brief.Text != "Daily brief" || ev.Kind != "brief.posted" {
		t.Fatalf("brief %+v", ev)
	}
	q := app.Wait("chat:"+quiet.Id, 15*time.Second, "brief in Quiet", func(ev *pb.StreamEvent) bool { return ev.GetBriefPosted() != nil }).GetBriefPosted()
	if len(q.Items) != 1 || q.Items[0].Text != "Nothing needs you" {
		t.Fatalf("quiet brief %+v", q.Items)
	}

	// Once a day: a broker restart within the hour does not post it again.
	b.Restart()
	app2 := br.Open()
	app2.Subscribe("chat:" + pr.Id)
	time.Sleep(4 * time.Second)
	n := 0
	for _, ev := range app2.Events("chat:" + pr.Id) {
		if ev.GetBriefPosted() != nil {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d briefs after a restart", n)
	}

	// No news, no brief: the next day both briefs would say what the last ones said, so neither is posted again.
	b.Stop()
	b.SQL(`UPDATE settings SET value = '"2000-01-01"' WHERE key LIKE 'brief.last.%'`)
	b.Start()
	app2 = br.Open()
	app2.Subscribe("chat:" + pr.Id)
	app2.Subscribe("chat:" + quiet.Id)
	time.Sleep(4 * time.Second)
	for _, id := range []string{pr.Id, quiet.Id} {
		n = 0
		for _, ev := range app2.Events("chat:" + id) {
			if ev.GetBriefPosted() != nil {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("%d briefs in %s after a day with no news, want the first one only", n, id)
		}
	}

	// Off: an empty time posts nothing (a fresh project would otherwise get one).
	kit.SaveSettings(app2, func(s *pb.Settings) { s.BriefTime = "" })
	later := app2.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Later"}}).GetProject().GetProject()
	app2.Subscribe("chat:" + later.Id)
	time.Sleep(3 * time.Second)
	for _, ev := range app2.Events("chat:" + later.Id) {
		if ev.GetBriefPosted() != nil {
			t.Fatal("brief posted while off")
		}
	}
}
