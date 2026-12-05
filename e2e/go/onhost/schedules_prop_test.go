package onhost

import (
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Bug: the Schedules tab (iPhone and Mac) stayed on "No schedules yet" although a project had schedules, and a
// failed run never showed there. The tab asks for every project's schedules at once (`schedule.list` with no
// project), and the broker answered that from its own records only, so the schedules of a project whose records
// are on its coordinator's computer (ADR 0007, every new project) were left out. Asking for one project's
// schedules worked, which is why the project's own Schedules list had them.
// Property: `schedule.list` with no project has every schedule that `schedule.list` for each listed project has,
// with the same last runs, wherever each project's records are.
func TestTheSchedulesTabHasTheSchedulesOfProjectsOnTheirComputers(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true})
	ops, docs := onHost(t, app, "Ops"), onHost(t, app, "Docs")

	backup := kit.SetSchedule(t, app, &pb.Schedule{Project: ops.Id, Name: "Nightly backup", Cron: "0 8 * * *", Kind: "script", Run: "echo backup-ok"})
	cache := kit.SetSchedule(t, app, &pb.Schedule{Project: docs.Id, Name: "Refresh the cache", Cron: "0 * * * *", Kind: "script", Run: "echo warming && exit 3"})
	idle := kit.SetSchedule(t, app, &pb.Schedule{Project: docs.Id, Name: "Weekly report", Cron: "0 9 * * 1", Kind: "script", Run: "echo report"})
	if _, err := kit.ActSchedule(app, idle.Id, "pause"); err != nil {
		t.Fatal(err)
	}
	for id, state := range map[string]string{backup.Id: "succeeded", cache.Id: "failed"} {
		if _, err := kit.ActSchedule(app, id, "run_now"); err != nil {
			t.Fatal(err)
		}
		kit.WaitRuns(t, app, id, "the run "+state, func(r []*pb.ScheduleRun) bool { return len(r) > 0 && r[0].State == state })
	}

	list := func(project string) map[string]*pb.Schedule {
		out := map[string]*pb.Schedule{}
		for _, sc := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: project}}).GetSchedules().GetSchedules() {
			if out[sc.Id] != nil {
				t.Fatalf("schedule %s listed twice (project %q)", sc.Id, project)
			}
			out[sc.Id] = sc
		}
		return out
	}
	all := list("")
	n := 0
	for _, pr := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		for id, one := range list(pr.Id) {
			n++
			got := all[id]
			if got == nil {
				t.Fatalf("%q of project %q is missing from the list of every project's schedules (%d listed)", one.Name, pr.Name, len(all))
			}
			if got.Project != pr.Id || got.State != one.State || got.LastState != one.LastState || len(got.Recent) != len(one.Recent) {
				t.Fatalf("%q: %+v across projects, %+v in its project", one.Name, got, one)
			}
		}
	}
	if n != 3 || len(all) != 3 {
		t.Fatalf("%d schedules in their projects, %d across projects", n, len(all))
	}
	// What the tab draws from: the failed run on top, the next fire times, and none for the paused one.
	if c := all[cache.Id]; c.LastState != "failed" || len(c.Recent) != 1 || c.Recent[0].ExitCode != 3 || time.Since(time.UnixMilli(c.Recent[0].ForMs)) > time.Hour {
		t.Fatalf("the failed run: %+v", c)
	}
	if len(all[backup.Id].UpcomingMs) == 0 || len(all[idle.Id].UpcomingMs) != 0 || all[idle.Id].State != "paused" {
		t.Fatalf("upcoming: backup %v, paused %v (%s)", all[backup.Id].UpcomingMs, all[idle.Id].UpcomingMs, all[idle.Id].State)
	}
}
