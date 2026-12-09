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

// A schedule is a file in the project's repository: .zeus/schedules/<name>.yaml on the integration branch.
// Edited there it runs at its new time and keeps its runs; a file added by hand is a new schedule, and one removed
// deletes its schedule. Schedules merge freely: nothing asks you.
func TestScheduleFollowsItsFile(t *testing.T) {
	t.Skip("schedules as files is paused half built: schedules are still rows (docs/engineering/gaps.md, Durable state in .zeus/)")
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Ops", Repository: "acme/web"}}).GetProject().GetProject()
	app.Subscribe("fleet")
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

	// Edited in the repository: once, a few seconds from now.
	at := time.Now().Add(4 * time.Second).UTC().Truncate(time.Second)
	b.GitHub.PutFile(repo, branch, path, strings.Replace(body, "every: 6h", "at: "+at.Format(time.RFC3339), 1), "Back up once, now")
	stack.Eventually(t, 15*time.Second, "the schedule follows its file", func() bool {
		sc := scheduleByID(app, pr.Id, backup.Id)
		return sc != nil && sc.AtMs == at.UnixMilli() && sc.Every == ""
	})
	runs := kit.WaitRuns(t, app, backup.Id, "a run at the new time, after the first", func(r []*pb.ScheduleRun) bool {
		return len(r) == 2 && r[0].State == "succeeded"
	})
	if runs[0].ForMs != at.UnixMilli() {
		t.Fatalf("the run was for %v, want %v", time.UnixMilli(runs[0].ForMs), at)
	}

	// A file added by hand is a schedule; removing it deletes the schedule.
	b.GitHub.PutFile(repo, branch, ".zeus/schedules/report.yaml", "name: Report\nkind: script\ncron: \"0 9 * * 1\"\nrun: echo report\n", "Add a weekly report")
	var report *pb.Schedule
	stack.Eventually(t, 15*time.Second, "the new file is a schedule", func() bool {
		for _, sc := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: pr.Id}}).GetSchedules().GetSchedules() {
			if sc.Name == "Report" {
				report = sc
			}
		}
		return report != nil
	})
	if report.State != "active" || report.CreatedBy != "repository" || report.Cron != "0 9 * * 1" {
		t.Fatalf("the schedule from the file: %s, by %s, %q", report.State, report.CreatedBy, report.Cron)
	}
	b.GitHub.RemoveFile(repo, branch, ".zeus/schedules/report.yaml", "No more reports")
	stack.Eventually(t, 15*time.Second, "the removed file's schedule is gone", func() bool {
		return scheduleByID(app, pr.Id, report.Id) == nil
	})
	if scheduleByID(app, pr.Id, backup.Id) == nil {
		t.Fatal("the backup schedule went too")
	}
}
