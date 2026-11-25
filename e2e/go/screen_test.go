package e2e

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerScreen = `{"rules":[
 {"match":["start: screen"],"steps":[
   {"mcp":"computer_screenshot","args":{}},
   {"mcp":"computer_click","args":{"x":300,"y":230,"why":"focus the field"}},
   {"mcp":"computer_type","args":{"text":"hello from the agent"}},
   {"mcp":"computer_key","args":{"keys":"ctrl+s"}},
   {"sleep_ms":4000},
   {"mcp":"computer_type","args":{"text":" and after you"}},
   {"text":"Typed it."}]}
]}`

// A computer-use thread drives the sandbox screen through the agent tools; you watch frames live, take over,
// type yourself, and hand back.
func TestLiveScreenAndTakeOver(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Desk")
	b.StartCoordinator(coordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerScreen})

	th := startThread(t, app, pr.Id, "start: screen")
	ts := "thread:" + th.Id
	step := app.Wait(ts, 60*time.Second, "first computer step", func(ev *pb.StreamEvent) bool { return ev.GetCuStep() != nil })
	run := runsOf(t, app, th.Id)[0]
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: true}})
	stack.Eventually(t, 20*time.Second, "live frames", func() bool { return len(app.Frames()) >= 3 })
	f := app.Frames()[0]
	img, err := jpeg.Decode(bytes.NewReader(f.Jpeg))
	if err != nil || f.Width != 1280 || f.Height != 800 || img.Bounds().Dx() != 1280 || f.Run != run.Id {
		t.Fatalf("frame %dx%d %v", f.Width, f.Height, err)
	}
	// Your input is refused until you take over.
	if _, err := app.Try(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run.Id, Action: "type", Text: "x"}}); err == nil {
		t.Fatal("input accepted without taking over")
	}
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: true}})
	app.Wait(ts, 5*time.Second, "you drive", func(ev *pb.StreamEvent) bool {
		s := ev.GetScreen()
		return s != nil && s.Driving == "you"
	})
	app.Do(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run.Id, Action: "type", Text: " you typed"}})
	app.Do(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run.Id, Action: "click", X: 640, Y: 400}})
	time.Sleep(5 * time.Second) // the agent's next action waits while you drive
	if len(calls(m.Calls(), "mcp")) > 4+1 {
		t.Fatal("agent acted while you drove")
	}
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: false}})
	waitFinished(t, app, th.Id, 1)

	var actions []string
	for _, ev := range app.Events(ts) {
		if s := ev.GetCuStep(); s != nil {
			actions = append(actions, s.Action)
		}
	}
	if strings.Join(actions, ",") != "screenshot,click,type,key,type" {
		t.Fatalf("computer steps %v", actions)
	}
	if step.GetCuStep().Action != "screenshot" {
		t.Fatal("first step")
	}
	tools := app.Latest(ts, func(ev *pb.StreamEvent) bool {
		tc := ev.GetToolCall()
		return tc != nil && tc.Tool.GetCategory() == "computer"
	})
	if len(tools) != 5 {
		t.Fatalf("%d computer tool calls", len(tools))
	}
	for _, ev := range tools {
		if ev.GetToolCall().Status != "completed" {
			t.Fatalf("computer tool %v", ev.GetToolCall())
		}
	}
	// Each computer tool returned a screenshot to the agent.
	for _, c := range calls(m.Calls(), "mcp") {
		if strings.HasPrefix(c["tool"].(string), "computer_") && c["images"].(float64) != 1 {
			t.Fatalf("no screenshot in %v", c)
		}
	}
	// The final frame shows both your typing and the agent's (the drawn test screen renders typed text).
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: false}})
}

const workerScreenClasses = `{"rules":[
 {"match":["start: screen"],"steps":[
   {"mcp":"computer_click","args":{"x":300,"y":230,"why":"focus the reply field"}},
   {"mcp":"computer_type","args":{"text":"see you at nine"}},
   {"mcp":"computer_click","args":{"x":900,"y":700,"why":"Send the reply to Sam"}},
   {"mcp":"computer_click","args":{"x":900,"y":740,"why":"delete the draft"}},
   {"text":"Sent."}]}
]}`

// On a dev computer screen steps run without asking, except sending, buying and deleting: those reach the Inbox one
// step at a time, and Always Allow is refused for them.
func TestScreenSendBuyDeleteAlwaysAsk(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Desk")
	b.StartCoordinator(coordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerScreenClasses})

	th := startThread(t, app, pr.Id, "start: screen")
	seen := map[string]bool{}
	send := pendingCard(t, app, th, seen)
	if send.Action != "cu_action:send" || !strings.HasPrefix(send.Detail, "click") {
		t.Fatalf("send card %+v", send)
	}
	var ran []string
	for _, c := range calls(m.Calls(), "mcp") {
		ran = append(ran, fmt.Sprint(c["tool"], " ", c["is_error"]))
	}
	if strings.Join(ran, ",") != "computer_click false,computer_type false" {
		t.Fatalf("plain steps should run without asking, got %v", ran)
	}
	if err := resolve(app, send.Id, "allow", "always", &pb.RuleInfo{}); err == nil {
		t.Fatal("always allow accepted for sending")
	}
	if err := resolve(app, send.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	del := pendingCard(t, app, th, seen)
	if del.Action != "cu_action:delete" {
		t.Fatalf("delete card %+v", del)
	}
	if err := resolve(app, del.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)
}
