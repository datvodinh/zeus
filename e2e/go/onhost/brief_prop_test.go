package onhost

import (
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Bug: what a project's last daily brief said, and the day it was posted, are kept as settings named after the
// project, and did not go with the project when its records were carried to its computer. That computer then knew
// of no brief and posted the same one again the same day (found when a project made before any computer began to
// go to the first one that connects, in chat.TestDailyBrief).
// Property: for every project, however many there are and wherever its records go, one day has one daily brief.
func TestADailyBriefIsNotPostedAgainWhenItsProjectGoesToItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	owner, app := b.Owner()
	var ids []string
	for _, name := range []string{"One", "Two", "Three"} {
		pr := kit.NewProject(t, app, name)
		app.Subscribe("chat:" + pr.Id)
		ids = append(ids, pr.Id)
	}
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	kit.SaveSettings(app, func(s *pb.Settings) {
		s.TimeZone, s.BriefTime = "Asia/Ho_Chi_Minh", time.Now().In(loc).Format("15:04")
	})
	for _, id := range ids {
		app.Wait("chat:"+id, 15*time.Second, "the brief while the broker holds the project", func(ev *pb.StreamEvent) bool { return ev.GetBriefPosted() != nil })
	}

	b.StartCoordinator(coordStreaming)
	stack.Eventually(t, 60*time.Second, "every project is on the computer", func() bool {
		held := machine(t, app, stack.CoordinatorName).HostedProjects
		return b.Strings(`SELECT count(*)::text FROM public.projects`)[0] == "0" && !slices.ContainsFunc(ids, func(id string) bool { return !slices.Contains(held, id) })
	})
	// Long enough for that computer to look at its briefs a few times.
	time.Sleep(4 * time.Second)
	later := owner.Open()
	for _, id := range ids {
		later.Subscribe("chat:" + id)
	}
	time.Sleep(2 * time.Second)
	for _, id := range ids {
		n := 0
		for _, ev := range later.Events("chat:" + id) {
			if ev.GetBriefPosted() != nil {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("%d daily briefs in %s after it went to its computer, want the one posted before", n, id)
		}
	}
}
