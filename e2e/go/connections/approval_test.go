package connections

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const approvalToken = "tok-e2e-approval-0123456789"

// approvalCommand waits for the run's file to hold the token, then says whether it does, without the token in the
// command: a thread whose run has no value has nothing to redact.
var approvalCommand = fmt.Sprintf(`{"tool":"Bash","input":{"command":%q,"description":"deploy"}}`,
	kit.SourceWhenAllowed("DEPLOY_TOKEN")+`[ "${DEPLOY_TOKEN#tok-e2e-approval-}" = 0123456789 ] && echo token-$((1+1))-matches || echo no-token-$((1+1))`)

func storeDeploy(t *testing.T, app *stack.App) {
	t.Helper()
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
		Kind: "connection", Name: "deploy", Description: "The deploy service of the shop",
		Values: []*pb.CredentialValue{{Key: "DEPLOY_TOKEN", Value: approvalToken}},
	}})
}

func threadShows(app *stack.App, thread string) string {
	var sb strings.Builder
	for _, ev := range app.Events("thread:" + thread) {
		sb.WriteString(ev.String())
	}
	return sb.String()
}

func connectionCards(app *stack.App, thread string) int {
	ids := map[string]bool{}
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "secret" && a.Thread == thread {
			ids[a.Id] = true
		}
	}
	return len(ids)
}

// A thread's first need of a connection is a question in the Inbox naming the thread and the connection. Allowed,
// the run's file gets its values while the run goes on, and the thread does not ask again; another thread asks
// on its own, and denied, its run never gets a value.
func TestAConnectorIsApprovedOncePerThread(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	storeDeploy(t, app)
	co := b.StartCoordinator(fileRule)
	pr := kit.NewProject(t, app, "Shop")
	scenario := `{"rules":[{"match":["start: "],"steps":[` + approvalCommand + `,{"text":"Done."}]}]}`
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: scenario})

	th := kit.StartThread(t, app, pr.Id, "start: ship")
	card := kit.ConnectionCard(t, app, th.Id, "deploy")
	if card.ThreadTitle == "" || card.Status != "pending" {
		t.Fatalf("the question %+v", card)
	}
	if err := kit.Resolve(app, card.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 60*time.Second, "the allowed run has the value", func() bool {
		return strings.Contains(threadShows(app, th.Id), "token-2-matches")
	})
	kit.WaitIdle(t, app, pr.Id, th.Id)
	if strings.Contains(threadShows(app, th.Id), approvalToken) {
		t.Fatal("a value reached the thread")
	}
	// The thread's next turn and its runs from now on do not ask.
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "start: again"}})
	kit.WaitIdle(t, app, pr.Id, th.Id)
	time.Sleep(time.Second)
	if n := connectionCards(app, th.Id); n != 1 {
		t.Fatalf("the thread asked %d times", n)
	}
	if n := b.Strings(`SELECT count(*)::text FROM `+co.RecordsSchema()+`.approvals WHERE thread_id = $1 AND pattern = 'secret|deploy' AND status = 'allowed'`, th.Id); n[0] != "1" {
		t.Fatalf("the thread's answer is not kept: %v", n)
	}

	// Another thread asks again; denied, its run never gets the value.
	other := kit.StartThread(t, app, pr.Id, "start: other")
	if err := kit.Resolve(app, kit.ConnectionCard(t, app, other.Id, "deploy").Id, "deny", "once", nil); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 60*time.Second, "the denied run gives up", func() bool {
		return strings.Contains(threadShows(app, other.Id), "no-token-2")
	})
	if strings.Contains(threadShows(app, other.Id), approvalToken) {
		t.Fatal("a value reached the denied thread")
	}
}

// A scheduled run gets the connections its schedule names, as you saved it, without asking. A schedule the coordinator
// made naming one waits for you in the Inbox and does not run (single-writer D3); once you save it in the app it is
// on, its card goes, and its runs get the connection.
func TestAScheduleNamesItsConnectors(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	storeDeploy(t, app)
	b.StartCoordinator(`{"rules":[
 {"match":["chat.message","schedule the deploy"],"steps":[
   {"mcp":"schedule_create","args":{"name":"Coordinator deploy","every":"24h","kind":"agent","goal":"nightly deploy","secrets":["deploy"]}},
   {"mcp":"post_message","args":{"text":"Scheduled {{last.id}}."}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`)
	pr := kit.NewProject(t, app, "Shop")
	scenario := `{"rules":[{"match":["nightly deploy"],"steps":[` + approvalCommand + `,{"text":"Done."}]}]}`
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: scenario})
	app.Subscribe("schedules:" + pr.Id)

	ranWith := func(id, want string) {
		t.Helper()
		before := len(kit.ScheduleRuns(app, id))
		if _, err := kit.ActSchedule(app, id, "run_now"); err != nil {
			t.Fatal(err)
		}
		runs := kit.WaitRuns(t, app, id, "the run has a thread", func(r []*pb.ScheduleRun) bool { return len(r) > before && r[0].Thread != "" })
		thread := runs[0].Thread
		app.Subscribe("thread:" + thread)
		ok := false
		for end := time.Now().Add(60 * time.Second); time.Now().Before(end) && !ok; time.Sleep(200 * time.Millisecond) {
			ok = strings.Contains(threadShows(app, thread), want)
		}
		if !ok {
			t.Fatalf("the run does not say %q: %s", want, threadShows(app, thread))
		}
		if connectionCards(app, thread) != 0 {
			t.Fatal("a scheduled run asked in the Inbox")
		}
		kit.WaitRuns(t, app, id, "the run ends", func(r []*pb.ScheduleRun) bool {
			return len(r) > before && r[0].State != "queued" && r[0].State != "running"
		})
	}

	mine := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Deploy", Every: "24h", Kind: "agent", Goal: "nightly deploy", Secrets: []string{"deploy"}})
	ranWith(mine.Id, "token-2-matches")

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "schedule the deploy"}})
	msg := kit.ChatSays(t, app, pr.Id, "Scheduled sch_")
	id := strings.TrimSuffix(strings.TrimPrefix(msg.Text, "Scheduled "), ".")
	var card *pb.Approval
	stack.Eventually(t, 30*time.Second, "the schedule's card", func() bool {
		for _, ev := range app.Events("inbox") {
			if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "schedule" && strings.Contains(a.Detail, "uses the connections deploy") {
				card = a
			}
		}
		return card != nil
	})
	if _, err := kit.ActSchedule(app, id, "run_now"); err == nil {
		t.Fatal("a schedule waiting for you ran")
	}

	var theirs *pb.Schedule
	for _, sc := range app.Do(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: pr.Id}}).GetSchedules().GetSchedules() {
		if sc.Id == id {
			theirs = sc
		}
	}
	if theirs.GetState() != "pending_approval" {
		t.Fatalf("the coordinator's schedule: %+v", theirs)
	}
	if saved := kit.SetSchedule(t, app, theirs); saved.State != "active" {
		t.Fatalf("saved by you: %+v", saved)
	}
	stack.Eventually(t, 15*time.Second, "the card goes", func() bool {
		for _, ev := range app.Events("inbox") {
			if a := ev.GetApprovalResolved().GetApproval(); a != nil && a.Id == card.Id && a.Status == "expired" {
				return true
			}
		}
		return false
	})
	ranWith(id, "token-2-matches")
}
