package connections

import (
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// allowedIn is where the connection deploy is allowed, as its page lists it: "<thread or schedule> <title>".
func allowedIn(app *stack.App) []string {
	var out []string
	for _, c := range app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials() {
		if c.Name != "deploy" {
			continue
		}
		for _, u := range c.Allowed {
			out = append(out, u.Thread+u.Schedule+" "+u.Title+" in "+u.ProjectName)
		}
	}
	slices.Sort(out)
	return out
}

// newestCard is the id of the latest connection question a thread asked.
func newestCard(app *stack.App, thread string) string {
	id := ""
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "secret" && a.Thread == thread {
			id = a.Id
		}
	}
	return id
}

func waitAllowed(t *testing.T, app *stack.App, what string, want ...string) {
	t.Helper()
	slices.Sort(want)
	stack.Eventually(t, 30*time.Second, what, func() bool { return slices.Equal(allowedIn(app), want) })
}

// A connection's page lists the threads you allowed it in, until each resolves, and the schedules you saved naming
// it (connectors P8). Revoke in a thread takes it away there, so the thread asks again; Delete Connection takes it
// from every schedule too. The project is on its computer: the broker learns all of it from the project side.
func TestAConnectionListsWhereItIsAllowed(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	storeDeploy(t, app)
	co := b.StartCoordinator(fileRule)
	pr := kit.NewProject(t, app, "Shop")
	scenario := `{"rules":[{"match":["start: "],"steps":[` + approvalCommand + `,{"text":"Done."}]}]}`
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: scenario})
	if got := allowedIn(app); len(got) != 0 {
		t.Fatalf("a new connection is allowed in %v", got)
	}

	th := kit.StartThread(t, app, pr.Id, "start: ship")
	if err := kit.Resolve(app, kit.ConnectionCard(t, app, th.Id, "deploy").Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	mine := th.Id + " " + th.Title + " in Shop"
	waitAllowed(t, app, "the thread is listed once allowed", mine)
	kit.WaitIdle(t, app, pr.Id, th.Id)

	sc := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Nightly deploy", Every: "24h", Kind: "agent", Goal: "nightly deploy", Secrets: []string{"deploy"}})
	nightly := sc.Id + " Nightly deploy in Shop"
	waitAllowed(t, app, "the schedule you saved is listed", mine, nightly)

	// Revoke in the thread: gone from the page, the approval is revoked on the project's computer, and the thread's
	// next turn asks again.
	app.Do(&pb.Request_CredentialDisallow{CredentialDisallow: &pb.CredentialDisallow{Name: "deploy", Thread: th.Id}})
	waitAllowed(t, app, "the revoked thread is gone", nightly)
	q := `SELECT status FROM ` + co.RecordsSchema() + `.approvals WHERE thread_id = $1 AND pattern = 'secret|deploy'`
	if got := b.Strings(q, th.Id); !slices.Equal(got, []string{"revoked"}) {
		t.Fatalf("the thread's approval is %v", got)
	}
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "start: again"}})
	stack.Eventually(t, 60*time.Second, "the thread asks again", func() bool { return connectionCards(app, th.Id) == 2 })
	if err := kit.Resolve(app, newestCard(app, th.Id), "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	waitAllowed(t, app, "allowed again, the thread is listed again", mine, nightly)
	kit.WaitIdle(t, app, pr.Id, th.Id)

	// A thread that resolves leaves the page.
	other := kit.StartThread(t, app, pr.Id, "start: other")
	if err := kit.Resolve(app, kit.ConnectionCard(t, app, other.Id, "deploy").Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	waitAllowed(t, app, "the other thread is listed", mine, nightly, other.Id+" "+other.Title+" in Shop")
	kit.WaitIdle(t, app, pr.Id, other.Id)
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: other.Id, Action: "resolve"}})
	waitAllowed(t, app, "the resolved thread is gone", mine, nightly)

	// Delete Connection: no schedule names it any more.
	app.Do(&pb.Request_CredentialRevoke{CredentialRevoke: &pb.CredentialRevoke{Kind: "connection", Name: "deploy", Delete: true}})
	stack.Eventually(t, 30*time.Second, "the schedule no longer names it", func() bool {
		for _, s := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: pr.Id}}).GetSchedules().GetSchedules() {
			if s.Id == sc.Id {
				return !slices.Contains(s.Secrets, "deploy")
			}
		}
		return false
	})
}
