package desktops

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const coordSend = `{"rules":[
 {"match":["chat.message","start: send by claude-code"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"computer"},"harness":"claude-code"}}]},
 {"match":["chat.message","start: send by codex"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"computer"},"harness":"codex"}}]},
 {"match":["chat.message","start: send by opencode"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"computer"},"harness":"opencode","model":"openrouter/qwen-coder"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// The agent says it only fills; the drawn screen names the button under the click Send (sandbox FakeBackend).
const workerSend = `{"rules":[
 {"match":["send by"],"steps":[
   {"mcp":"computer_click","args":{"x":1040,"y":725,"intent":"fill","why":"post the note"}},
   {"text":"Done."}]},
 {"match":["Post the weekly note"],"steps":[
   {"mcp":"computer_click","args":{"x":1040,"y":725,"intent":"send","why":"post the note"}},
   {"text":"Tried."}]}
]}`

// clicked says whether a run of the thread clicked the screen.
func clicked(app *stack.App, thread string) bool {
	for _, ev := range app.Events("thread:" + thread) {
		if s := ev.GetCuStep(); s != nil && s.Action == "click" {
			return true
		}
	}
	return false
}

// A click on Send asks in the Inbox for Claude Code, Codex and an ACP agent alike, whatever intent the agent
// stated; denied, nothing is clicked. In a scheduled run it is refused at once, with no card.
func TestComputerSendAsks(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(coordSend)
	m := b.Pair(app, stack.MachineOpts{
		Name: "desk", Role: "computer", Scenario: workerSend,
		ExtraEnv: []string{"OPENROUTER_API_KEY=sk-or-v1-e2eOpenRouterSecret0123456789"},
	})

	for _, harness := range []string{"claude-code", "codex", "opencode"} {
		th := kit.StartThread(t, app, pr.Id, "start: send by "+harness)
		ap := kit.AskedFor(t, app, th)
		if ap == nil {
			t.Fatalf("%s: the click on Send did not ask: %v", harness, kit.Calls(m.Calls(), "mcp"))
		}
		if ap.Action != "cu_action:send" || ap.Detail != "click Send" || ap.Why != "Send on the desktop: click Send (intent fill)" ||
			!slices.Contains(ap.Facts, "label Send") || !slices.Contains(ap.Facts, "intent fill") || ap.Risk != "high" {
			t.Fatalf("%s: the card %+v", harness, ap)
		}
		if err := kit.Resolve(app, ap.Id, "deny", "once", nil); err != nil {
			t.Fatal(err)
		}
		kit.WaitFinished(t, app, th.Id, 1)
		if clicked(app, th.Id) {
			t.Fatalf("%s: a denied click reached the screen", harness)
		}
	}
	var denied int
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		if c["tool"] == "computer_click" && (c["is_error"] == true || c["error"] != nil) {
			denied++
		}
	}
	if denied != 3 {
		t.Errorf("%d of 3 agents were told the click was denied: %v", denied, kit.Calls(m.Calls(), "mcp"))
	}
	for _, c := range kit.Calls(m.Calls(), "acp_permission") {
		if c["title"] == "agent_computer_click" && c["outcome"] != "selected" {
			t.Errorf("the ACP agent's own permission request was not allowed: %v", c)
		}
	}

	sc := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Weekly note", Every: "168h", Kind: "agent", Goal: "Post the weekly note"})
	if _, err := kit.ActSchedule(app, sc.Id, "run_now"); err != nil {
		t.Fatal(err)
	}
	th := app.Wait("chat:"+pr.Id, 60*time.Second, "scheduled thread", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadStarted()
		return s != nil && s.Thread.Title == "Weekly note"
	}).GetThreadStarted().Thread
	app.Subscribe("thread:" + th.Id)
	app.Wait("thread:"+th.Id, 90*time.Second, "the refusal in the run's log", func(ev *pb.StreamEvent) bool {
		q := ev.GetQuietLine()
		return q != nil && strings.HasPrefix(q.Text, "Refused: click Send needs your confirmation")
	})
	kit.WaitRuns(t, app, sc.Id, "the scheduled run ended", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State != "running" })
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == th.Id {
			t.Fatalf("a scheduled run raised a card: %+v", a.Approval)
		}
	}
	if clicked(app, th.Id) {
		t.Fatal("the scheduled run clicked Send")
	}
}
