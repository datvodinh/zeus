package schedules

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func scheduleByID(app *stack.App, project, id string) *pb.Schedule {
	for _, sc := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: project}}).GetSchedules().GetSchedules() {
		if sc.Id == id {
			return sc
		}
	}
	return nil
}

// A schedule is a file, .zeus/schedules/<name>.yaml on the integration branch, following its row. A change made there
// is held for you (single-writer D4): kept, the schedule runs at its new time and keeps its runs, a file added is a
// schedule you saved, and a removal deletes its schedule.
func TestScheduleFollowsItsFileOnceKept(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Ops", Repository: "acme/web"}}).GetProject().GetProject()
	app.Subscribe("fleet", "inbox")
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true, Repos: map[string]string{"acme/web": b.GitHub.Checkout("acme/web")}})
	const repo, branch, path = "acme/web", "zeus/integration", ".zeus/schedules/backup.yaml"

	backup := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Backup", Every: "6h", Kind: "script", Run: "echo backed-up"})
	var body string
	stack.Eventually(t, 15*time.Second, "the schedule's file on the integration branch", func() bool {
		var ok bool
		body, ok = b.GitHub.File(repo, branch, path)
		return ok
	})
	for _, want := range []string{"id: " + backup.Id, "name: Backup", "kind: script", "every: 6h", "run: echo backed-up"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the file has no %q:\n%s", want, body)
		}
	}
	_, _ = kit.ActSchedule(app, backup.Id, "run_now")
	kit.WaitRuns(t, app, backup.Id, "the first run", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })

	at := time.Now().Add(20 * time.Second).UTC().Truncate(time.Second)
	b.GitHub.PutFile(repo, branch, path, strings.Replace(body, "every: 6h", "at: "+at.Format(time.RFC3339), 1), "Back up once, now")
	card := kit.HeldChange(t, app, path)
	if sc := scheduleByID(app, pr.Id, backup.Id); sc.GetEvery() != "6h" || sc.GetAtMs() != 0 {
		t.Fatalf("a change nobody kept moved the schedule: %+v", sc)
	}
	kit.Keep(t, app, card, true)
	stack.Eventually(t, 15*time.Second, "the schedule follows the kept file", func() bool {
		sc := scheduleByID(app, pr.Id, backup.Id)
		return sc != nil && sc.AtMs == at.UnixMilli() && sc.Every == ""
	})
	runs := kit.WaitRuns(t, app, backup.Id, "a run at the new time, after the first", func(r []*pb.ScheduleRun) bool {
		return len(r) == 2 && r[0].State == "succeeded"
	})
	if runs[0].ForMs != at.UnixMilli() {
		t.Fatalf("the run was for %v, want %v", time.UnixMilli(runs[0].ForMs), at)
	}

	b.GitHub.PutFile(repo, branch, ".zeus/schedules/report.yaml", "name: Report\nkind: script\ncron: \"0 9 * * 1\"\nrun: echo report\n", "Add a weekly report")
	added := kit.HeldChange(t, app, ".zeus/schedules/report.yaml")
	kit.Keep(t, app, added, true)
	var report *pb.Schedule
	stack.Eventually(t, 15*time.Second, "the kept file is a schedule", func() bool {
		for _, sc := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: pr.Id}}).GetSchedules().GetSchedules() {
			if sc.Name == "Report" {
				report = sc
			}
		}
		return report != nil
	})
	if report.State != "active" || report.CreatedBy != "Dana" || report.Cron != "0 9 * * 1" {
		t.Fatalf("the schedule from the file: %s, by %s, %q", report.State, report.CreatedBy, report.Cron)
	}
	b.GitHub.RemoveFile(repo, branch, ".zeus/schedules/report.yaml", "No more reports")
	removal := kit.HeldChange(t, app, ".zeus/schedules/report.yaml", added.Id)
	if scheduleByID(app, pr.Id, report.Id) == nil {
		t.Fatal("a removal nobody kept deleted the schedule")
	}
	kit.Keep(t, app, removal, true)
	stack.Eventually(t, 15*time.Second, "the kept removal deletes its schedule", func() bool {
		return scheduleByID(app, pr.Id, report.Id) == nil
	})
	if scheduleByID(app, pr.Id, backup.Id) == nil {
		t.Fatal("the backup schedule went too")
	}
}
