package schedules

import (
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// The Schedules tab lists every project's schedules at once: each with its last runs newest first and without logs,
// and its fire times over the next two days. A paused schedule has none.
func TestSchedulesAcrossProjects(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	ops := kit.NewProject(t, app, "Ops")
	docs := kit.NewProject(t, app, "Docs")
	b.StartCoordinator(coordSchedules)
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true})

	backup := kit.SetSchedule(t, app, &pb.Schedule{Project: ops.Id, Name: "Backup", Every: "6h", Kind: "script", Run: "echo backed-up"})
	links := kit.SetSchedule(t, app, &pb.Schedule{Project: docs.Id, Name: "Link check", Cron: "0 18 * * *", Kind: "script", Run: "echo boom; exit 2"})
	idle := kit.SetSchedule(t, app, &pb.Schedule{Project: docs.Id, Name: "Idle", Every: "1h", Kind: "script", Run: "echo idle"})
	if _, err := kit.ActSchedule(app, idle.Id, "pause"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		_, _ = kit.ActSchedule(app, backup.Id, "run_now")
		kit.WaitRuns(t, app, backup.Id, "backup ran", func(r []*pb.ScheduleRun) bool { return len(r) == i+1 && r[0].State == "succeeded" })
	}
	_, _ = kit.ActSchedule(app, links.Id, "run_now")
	kit.WaitRuns(t, app, links.Id, "link check failed", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "failed" })

	all := app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{}}).GetSchedules().GetSchedules()
	byID := map[string]*pb.Schedule{}
	for _, sc := range all {
		byID[sc.Id] = sc
	}
	if len(all) != 3 || byID[backup.Id] == nil || byID[links.Id] == nil || byID[idle.Id] == nil {
		t.Fatalf("listed %d schedules across projects", len(all))
	}
	bk := byID[backup.Id]
	if len(bk.Recent) != 2 || bk.Recent[0].ForMs < bk.Recent[1].ForMs || bk.Recent[0].State != "succeeded" || bk.Recent[0].Log != "" || bk.Recent[0].MachineName != "runner" {
		t.Fatalf("backup recent runs %+v", bk.Recent)
	}
	if lc := byID[links.Id]; len(lc.Recent) != 1 || lc.Recent[0].State != "failed" || lc.Recent[0].ExitCode != 2 || lc.Project != docs.Id {
		t.Fatalf("link check recent %+v", lc.Recent)
	}
	// Every 6h fires up to four times inside two days, 6 hours apart, starting with the next run.
	if u := bk.UpcomingMs; len(u) != 4 || u[0] != bk.NextRunMs || u[1]-u[0] != (6*time.Hour).Milliseconds() || u[3] > time.Now().Add(48*time.Hour).UnixMilli() {
		t.Fatalf("backup upcoming %v (next %d)", u, bk.NextRunMs)
	}
	// Daily at 18:00 fires twice in the next two days, a day apart.
	if u := byID[links.Id].UpcomingMs; len(u) != 2 || u[1]-u[0] != (24*time.Hour).Milliseconds() {
		t.Fatalf("link check upcoming %v", u)
	}
	if u := byID[idle.Id].UpcomingMs; len(u) != 0 || byID[idle.Id].State != "paused" {
		t.Fatalf("a paused schedule has upcoming runs %v", u)
	}
	// One project's list stays one project's.
	if one := app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: ops.Id}}).GetSchedules().GetSchedules(); len(one) != 1 || one[0].Id != backup.Id {
		t.Fatalf("project list %d", len(one))
	}
}
