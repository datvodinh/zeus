package inbox

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const coordMachines = `{"rules":[
 {"match":["chat.message","show the fleet"],"steps":[{"mcp":"fleet","args":{}},{"mcp":"post_message","args":{"text":"Listed."}}]},
 {"match":["chat.message","ask for mac"],"steps":[{"mcp":"request_machine","args":{"machines":["mac"]}}]},
 {"match":["decision.answered","not allowed"],"steps":[
   {"mcp":"request_machine","args":{"machines":["mac"]}},
   {"mcp":"post_message","args":{"text":"Planning without it."}}]},
 {"match":["decision.answered"],"steps":[{"mcp":"post_message","args":{"text":"Noted: {{env.text}}"}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const workerDone = `{"rules":[{"match":["start:"],"steps":[{"text":"Done."}]}]}`

func machineAsk(app *stack.App, stream string, f func(*pb.Question) bool) *pb.Question {
	return kit.QuestionIn(app, stream, func(q *pb.Question) bool { return q.Action == "machine" && f(q) })
}

// waitMachineAsk waits for an ask about machines that is open now in the Inbox.
func waitMachineAsk(t *testing.T, app *stack.App, what string, f func(*pb.Question) bool) *pb.Question {
	t.Helper()
	var got *pb.Question
	stack.Eventually(t, 30*time.Second, what, func() bool {
		for _, ev := range app.Latest("inbox", func(ev *pb.StreamEvent) bool { return ev.GetQuestion().GetAction() == "machine" }) {
			if q := ev.GetQuestion(); q.State == "open" && f(q) {
				got = q
				return true
			}
		}
		return false
	})
	return got
}

// openAsks counts the asks about machines still open in the Inbox.
func openAsks(app *stack.App) int {
	n := 0
	for _, ev := range app.Latest("inbox", func(ev *pb.StreamEvent) bool { return ev.GetQuestion().GetAction() == "machine" }) {
		if ev.GetQuestion().State == "open" {
			n++
		}
	}
	return n
}

func projectRow(t *testing.T, app *stack.App, id string) *pb.Project {
	t.Helper()
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id == id {
			return p
		}
	}
	t.Fatalf("no project %s", id)
	return nil
}

func machineNamed(t *testing.T, app *stack.App, name string) *pb.Machine {
	t.Helper()
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("no machine %s", name)
	return nil
}

// setMachines saves the project's settings with machines to always allow or to ask for again.
func setMachines(app *stack.App, p *pb.Project, allow, revoke []string) error {
	_, err := app.Try(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{
		Id: p.Id, Name: p.Name, Instructions: p.Instructions, SessionVisibility: p.SessionVisibility, Icon: p.Icon, Color: p.Color,
		AllowMachines: allow, RevokeMachines: revoke,
	}})
	return err
}

func wantPasskey(t *testing.T, err error, what string) {
	t.Helper()
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != "forbidden" || re.Reason != "passkey" || re.Message != "Confirm with your passkey to always allow a machine" {
		t.Fatalf("%s: %v, want forbidden with reason passkey", what, err)
	}
}

// fleetSeen is the coordinator's last fleet answer, by machine name.
func fleetSeen(t *testing.T, coord *stack.Coordinator) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, c := range kit.Calls(coord.Calls(), "mcp") {
		if c["tool"] != "fleet" {
			continue
		}
		var res struct{ Machines []map[string]any }
		raw, _ := c["result"].(string)
		if err := json.Unmarshal([]byte(raw), &res); err != nil {
			t.Fatalf("fleet answered %q: %v", raw, err)
		}
		out = map[string]map[string]any{}
		for _, m := range res.Machines {
			out[m["name"].(string)] = m
		}
	}
	return out
}

func onMachine(t *testing.T, app *stack.App, thread, name string) {
	t.Helper()
	stack.Eventually(t, 30*time.Second, "a run on "+name, func() bool {
		rs := kit.RunsOf(t, app, thread)
		return len(rs) > 0 && rs[len(rs)-1].MachineName == name
	})
}

// A project asks before it uses a machine (docs/product/agents/approvals.md): each answer, the coordinator's
// request_machine, and taking a computer back in the project's settings, which ends the runs on it.
func TestAProjectAsksBeforeItUsesAMachine(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{AskFirst: true})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	chat := "chat:" + pr.Id
	coord := b.StartCoordinator(coordMachines)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerDone})
	boxID := machineNamed(t, app, "box").Id
	notStepped := func() { b.SQL(`UPDATE web_sessions SET stepup_at = NULL`) }
	say := func(text string) { app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: text}}) }
	posted := func(text string) {
		t.Helper()
		app.Wait(chat, 30*time.Second, "the coordinator says "+text, func(ev *pb.StreamEvent) bool {
			m := ev.GetChatMessage()
			return m != nil && m.Author == "coordinator" && strings.Contains(m.Text, text)
		})
	}

	if row := projectRow(t, app, pr.Id); len(row.Machines) != 0 || len(row.MachinesOnce) != 0 {
		t.Fatalf("a new project already has machines %v, once %v", row.Machines, row.MachinesOnce)
	}
	say("show the fleet")
	posted("Listed.")
	seen := fleetSeen(t, coord)
	if box := seen["box"]; box["access"] != "ask" || box["os"] == nil || box["online"] != true || len(box) != 4 {
		t.Fatalf("before a yes the coordinator sees of box: %v", box)
	}
	if home := seen[stack.CoordinatorName]; home["access"] != "always" {
		t.Fatalf("the coordinator's own computer: %v", home)
	}

	// 1. The first thread asks; the second waits on the same ask.
	one := kit.StartThread(t, app, pr.Id, "start: one")
	q := waitMachineAsk(t, app, "the ask for box", func(q *pb.Question) bool { return q.Thread == one.Id && q.State == "open" })
	if q.From != "policy" || q.AllowText || len(q.Machines) != 1 || q.Machines[0].Id != boxID || q.Machines[0].Name != "box" || q.Machines[0].Os == "" ||
		len(q.Items) != 1 || q.Items[0].Prompt != "Use box for this project?" || len(q.Items[0].Options) != 3 ||
		q.Items[0].Options[0].Label != "Allow Once" || q.Items[0].Options[0].Detail != "This thread only" ||
		q.Items[0].Options[1].Label != "Always Allow" || q.Items[0].Options[1].Detail != "Every thread in Shop" || q.Items[0].Options[2].Label != "Don't Allow" {
		t.Fatalf("the ask: %+v", q)
	}
	for _, stream := range []string{chat, "thread:" + one.Id} {
		stack.Eventually(t, 30*time.Second, "copy in "+stream, func() bool {
			return machineAsk(app, stream, func(x *pb.Question) bool { return x.Id == q.Id }) != nil
		})
	}
	if th := kit.WaitState(t, app, pr.Id, one.Id, "needs_you"); th.Reason != "Waiting for you to allow box" || th.Fix != "Answer in the Inbox" || th.Active {
		t.Fatalf("the waiting thread: %s %q %q active %v", th.State, th.Reason, th.Fix, th.Active)
	}
	two := kit.StartThread(t, app, pr.Id, "start: two")
	kit.WaitState(t, app, pr.Id, two.Id, "needs_you")
	if n := openAsks(app); n != 1 {
		t.Fatalf("%d asks are open for one machine, want 1", n)
	}
	if rs := append(kit.RunsOf(t, app, one.Id), kit.RunsOf(t, app, two.Id)...); len(rs) != 0 {
		t.Fatalf("a thread ran before a yes: %v", rs)
	}

	// 2. Only the three answers are taken, and Always Allow takes the passkey.
	for _, bad := range []*pb.QuestionAnswerItem{{Chosen: []int32{3}}, {Chosen: []int32{0, 1}}, {Text: "sure"}, {Chosen: []int32{0}, Text: "sure"}} {
		if err := kit.Answer(app, q.Id, "inbox", bad); err == nil {
			t.Fatalf("the answer %v was taken", bad)
		}
	}
	notStepped()
	wantPasskey(t, kit.Answer(app, q.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{1}}), "Always Allow without step-up")
	if open := machineAsk(app, "inbox", func(x *pb.Question) bool { return x.Id == q.Id && x.State != "open" }); open != nil {
		t.Fatalf("a refused answer folded the ask: %+v", open)
	}

	// 3. Allow Once: this thread runs there, the other one asks for itself.
	if err := kit.Answer(app, q.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{0}}); err != nil {
		t.Fatalf("Allow Once without step-up: %v", err)
	}
	onMachine(t, app, one.Id, "box")
	kit.WaitFinished(t, app, one.Id, 1)
	if row := projectRow(t, app, pr.Id); len(row.Machines) != 0 || !slices.Equal(row.MachinesOnce, []string{boxID}) {
		t.Fatalf("after Allow Once the project has machines %v, once %v", row.Machines, row.MachinesOnce)
	}
	q2 := waitMachineAsk(t, app, "the second thread's own ask", func(x *pb.Question) bool { return x.Thread == two.Id && x.State == "open" })

	// 4. Don't Allow: the thread waits with the reason, and the next thread does not ask again.
	if err := kit.Answer(app, q2.Id, "thread", &pb.QuestionAnswerItem{Chosen: []int32{2}}); err != nil {
		t.Fatal(err)
	}
	if th := kit.WaitState(t, app, pr.Id, two.Id, "paused"); th.Reason != "You did not allow box for this project" || th.Fix != "Allow it in the project's settings" {
		t.Fatalf("after Don't Allow: %q %q", th.Reason, th.Fix)
	}
	three := kit.StartThread(t, app, pr.Id, "start: three")
	if th := kit.WaitState(t, app, pr.Id, three.Id, "paused"); th.Reason != "You did not allow box for this project" {
		t.Fatalf("the next thread: %q", th.Reason)
	}
	// The answered ask's last event comes on the Inbox stream, after the threads' on the project's.
	stack.Eventually(t, 10*time.Second, "no ask is open after a no", func() bool { return openAsks(app) == 0 })

	// 5. A new computer: the thread that was never asked itself asks for it, the one you said no to does not.
	b.Pair(app, stack.MachineOpts{Name: "mac", Role: "code", Scenario: workerDone})
	macID := machineNamed(t, app, "mac").Id
	q3 := waitMachineAsk(t, app, "the third thread's ask for mac", func(x *pb.Question) bool { return x.Thread == three.Id && x.State == "open" })
	if q3.Machines[0].Id != macID || openAsks(app) != 1 {
		t.Fatalf("after pairing mac: %+v, %d asks open", q3.Machines, openAsks(app))
	}
	if err := kit.Answer(app, q3.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{2}}); err != nil {
		t.Fatal(err)
	}
	app.Wait(chat, 30*time.Second, "the third thread waits with the reason", func(ev *pb.StreamEvent) bool {
		th := ev.GetThreadState().GetThread()
		return th.GetId() == three.Id && th.State == "paused" && th.Reason == "You did not allow mac for this project"
	})

	// 6. You bring it up and the coordinator asks; after a no it cannot ask again until you write.
	say("ask for mac")
	cq := waitMachineAsk(t, app, "the coordinator's ask", func(x *pb.Question) bool { return x.From == "coordinator" && x.State == "open" })
	if cq.Thread != "" || cq.Machines[0].Id != macID || cq.Items[0].Options[0].Detail != "The next thread only" {
		t.Fatalf("the coordinator's ask: %+v", cq)
	}
	if err := kit.Answer(app, cq.Id, "chat", &pb.QuestionAnswerItem{Chosen: []int32{2}}); err != nil {
		t.Fatal(err)
	}
	posted("Planning without it.")
	var again map[string]any
	for _, c := range kit.Calls(coord.Calls(), "mcp") {
		if c["tool"] == "request_machine" {
			again = c
		}
	}
	if res, _ := again["result"].(string); !strings.Contains(res, `"mac":"the person said no`) || strings.Contains(res, `"question"`) {
		t.Fatalf("asking again after a no answered %v", again["result"])
	}
	stack.Eventually(t, 10*time.Second, "the coordinator did not ask again after a no", func() bool { return openAsks(app) == 0 })

	// 7. You bring it up again, and an Allow Once with no thread goes to the next thread that fits.
	say("ask for mac")
	cq2 := waitMachineAsk(t, app, "the ask after your message", func(x *pb.Question) bool { return x.From == "coordinator" && x.State == "open" })
	if err := kit.Answer(app, cq2.Id, "chat", &pb.QuestionAnswerItem{Chosen: []int32{0}}); err != nil {
		t.Fatal(err)
	}
	posted("Noted: About using machines. mac: allowed for one thread")
	if row := projectRow(t, app, pr.Id); !slices.Contains(row.MachinesOnce, macID) {
		t.Fatalf("an Allow Once that waits for its thread is not on the project: %v", row.MachinesOnce)
	}
	// The threads that waited for box take it first: it is the next thread that fits.
	stack.Eventually(t, 30*time.Second, "one waiting thread on mac", func() bool {
		return len(kit.RunsOf(t, app, two.Id))+len(kit.RunsOf(t, app, three.Id)) == 1
	})
	took, left := two, three
	if len(kit.RunsOf(t, app, three.Id)) == 1 {
		took, left = three, two
	}
	onMachine(t, app, took.Id, "mac")
	if used := machineAsk(app, "inbox", func(x *pb.Question) bool { return x.Id == cq2.Id }); used.Machines[0].UsedBy != took.Id {
		t.Fatalf("the ask does not say which thread took it: %+v", used.Machines[0])
	}
	kit.WaitFinished(t, app, took.Id, 1)
	if rs := kit.RunsOf(t, app, left.Id); len(rs) != 0 {
		t.Fatalf("a second thread used one Allow Once: %v", rs)
	}

	// 8. Always Allow from the project's settings takes the passkey and lets the waiting thread in.
	row := projectRow(t, app, pr.Id)
	notStepped()
	wantPasskey(t, setMachines(app, row, []string{boxID}, nil), "Always in settings without step-up")
	if got := projectRow(t, app, pr.Id); len(got.Machines) != 0 {
		t.Fatalf("a refused save allowed %v", got.Machines)
	}
	app.StepUp()
	if err := setMachines(app, row, []string{boxID, "m_nope"}, nil); err == nil || !strings.Contains(err.Error(), "not_found") {
		t.Fatalf("always allowing a machine that does not exist: %v", err)
	}
	if err := setMachines(app, row, []string{boxID}, nil); err != nil {
		t.Fatal(err)
	}
	if got := projectRow(t, app, pr.Id); !slices.Equal(got.Machines, []string{boxID}) || slices.Contains(got.MachinesOnce, boxID) {
		t.Fatalf("after Always the project has machines %v, once %v", got.Machines, got.MachinesOnce)
	}
	onMachine(t, app, left.Id, "box")
	kit.WaitFinished(t, app, left.Id, 1)
	say("show the fleet")
	stack.Eventually(t, 30*time.Second, "the coordinator sees box in full", func() bool {
		box := fleetSeen(t, coord)["box"]
		return box["access"] == "always" && box["role"] == "code"
	})

	// 9. Taking box back ends the runs on it, and its Allow Once too; mac's stays with its thread until it is resolved.
	if err := setMachines(app, projectRow(t, app, pr.Id), nil, []string{boxID}); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 30*time.Second, "no run left on box", func() bool {
		for _, th := range []string{one.Id, left.Id} {
			if rs := kit.RunsOf(t, app, th); rs[len(rs)-1].State != "finished" && rs[len(rs)-1].State != "failed" {
				return false
			}
		}
		return true
	})
	if got := projectRow(t, app, pr.Id); len(got.Machines) != 0 || !slices.Equal(got.MachinesOnce, []string{macID}) {
		t.Fatalf("after taking box back the project has machines %v, once %v", got.Machines, got.MachinesOnce)
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: took.Id, Action: "resolve"}})
	stack.Eventually(t, 30*time.Second, "the Allow Once ends with its thread", func() bool {
		return len(projectRow(t, app, pr.Id).MachinesOnce) == 0
	})
	audits := b.Strings(`SELECT substr(action, 17) FROM ` + coord.RecordsSchema() + `.audit WHERE action LIKE 'project.machine.%' ORDER BY id`)
	if got := strings.Join(audits, " "); got != "once deny deny deny once always revoke" {
		t.Fatalf("audit: %s", got)
	}
}
