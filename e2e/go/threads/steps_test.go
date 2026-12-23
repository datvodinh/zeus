package threads

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"io"
	"net/http"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerSteps = `{"rules":[
 {"match":["start: screen"],"steps":[
   {"mcp":"post_progress","args":{"checklist":[{"text":"Open the app","state":"done"},{"text":"Fill the form","state":"now"},{"text":"Save","state":"todo"}]}},
   {"tool":"Bash","input":{"command":"echo ready","description":"Check the folder"}},
   {"mcp":"computer_screenshot","args":{}},
   {"mcp":"computer_click","args":{"x":300,"y":230,"intent":"fill","why":"focus the name field"}},
   {"mcp":"computer_type","args":{"text":"hello","why":"enter the name"}},
   {"text":"Filled it."}]},
 {"match":["once more"],"steps":[
   {"mcp":"computer_click","args":{"x":40,"y":50,"intent":"navigate","why":"open the menu"}},
   {"text":"Opened it."}]}
]}`

// A card counts its checklist ("2 of 3"); the steps list holds every tool call and computer action in order, numbered
// across the thread's runs, with the reason and, for computer steps, the screen after the action (for a signed-in
// app only). The live screen's caption follows the latest computer step.
func TestStepsAndPlanCounts(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerSteps, Idle: 2 * time.Second})

	th := kit.StartThread(t, app, pr.Id, "start: screen")
	app.Wait("chat:"+pr.Id, 60*time.Second, "the card says 2 of 3", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadState()
		return s != nil && s.Thread.Id == th.Id && s.Thread.PlanNow == 2 && s.Thread.PlanTotal == 3
	})
	app.Subscribe("thread:" + th.Id)
	kit.WaitFinished(t, app, th.Id, 1)

	steps := app.Do(&pb.Request_ThreadSteps{ThreadSteps: &pb.ThreadSteps{Thread: th.Id}}).GetSteps().Steps
	var got []string
	for i, s := range steps {
		if s.Index != int32(i+1) || s.Status != "done" || s.AtMs == 0 || len(s.Screenshot) != 0 {
			t.Fatalf("step %d %+v", i, s)
		}
		got = append(got, s.Kind+":"+s.Label)
	}
	want := []string{"computer:Look at the screen", "computer:Click (300, 230)", "computer:Type “hello”"}
	var computer []string
	tools := 0
	for _, g := range got {
		switch {
		case len(g) > 9 && g[:9] == "computer:":
			computer = append(computer, g)
		case len(g) > 5 && g[:5] == "tool:":
			tools++
		}
	}
	if fmt.Sprint(computer) != fmt.Sprint(want) || tools < 2 {
		t.Fatalf("steps %v", got)
	}
	var click *pb.Step
	for _, s := range steps {
		if s.Kind == "computer" && s.Label == "Click (300, 230)" {
			click = s
		}
		if s.Kind == "computer" && s.ScreenshotBlob == "" {
			t.Fatalf("computer step without a screenshot %+v", s)
		}
		if s.Kind == "tool" && s.ScreenshotBlob != "" {
			t.Fatalf("tool step with a screenshot %+v", s)
		}
	}
	if click.Why != "focus the name field" || click.X != 300 || click.Y != 230 {
		t.Fatalf("click step %+v", click)
	}

	// Paging: the steps after the first two, one at a time.
	page := app.Do(&pb.Request_ThreadSteps{ThreadSteps: &pb.ThreadSteps{Thread: th.Id, After: 2, Limit: 1}}).GetSteps().Steps
	if len(page) != 1 || page[0].Index != 3 {
		t.Fatalf("page %+v", page)
	}

	// The screen after the click, for a signed-in app only.
	url := fmt.Sprintf("%s/v1/threads/%s/steps/%d", b.URL, th.Id, click.Index)
	r, err := br.HTTP.Get(url)
	if err != nil || r.StatusCode != http.StatusOK || r.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("step screenshot %v %v", r.StatusCode, err)
	}
	body, _ := io.ReadAll(r.Body)
	_ = r.Body.Close()
	if img, err := jpeg.Decode(bytes.NewReader(body)); err != nil || img.Bounds().Dx() != 1280 {
		t.Fatalf("screenshot %v", err)
	}
	if r, err := http.Get(url); err != nil || r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("screenshot without a session: %v %v", r.StatusCode, err)
	}
	if r, err := br.HTTP.Get(fmt.Sprintf("%s/v1/threads/%s/steps/%d", b.URL, th.Id, steps[0].Index)); err != nil || (steps[0].Kind == "tool" && r.StatusCode != http.StatusNotFound) {
		t.Fatalf("a tool step has no screenshot: %v %v", r.StatusCode, err)
	}

	// The live screen's caption is the latest computer step.
	var caption *pb.ScreenInfo
	for _, ev := range app.Events("thread:" + th.Id) {
		if s := ev.GetScreen(); s != nil && s.StepLabel != "" {
			caption = s
		}
	}
	typed := steps[0]
	for _, s := range steps {
		if s.Kind == "computer" {
			typed = s
		}
	}
	if caption == nil || caption.StepLabel != "Type “hello”" || caption.StepIndex != typed.Index || caption.Driving != "agent" {
		t.Fatalf("caption %+v", caption)
	}

	// A second run: the first one idles out, then a message starts another on the same thread.
	stack.Eventually(t, 20*time.Second, "first run ended", func() bool {
		rs := kit.RunsOf(t, app, th.Id)
		return len(rs) == 1 && rs[0].State == "finished"
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "once more"}})
	kit.WaitFinished(t, app, th.Id, 2)
	if rs := kit.RunsOf(t, app, th.Id); len(rs) != 2 {
		t.Fatalf("runs %v", rs)
	}
	all := app.Do(&pb.Request_ThreadSteps{ThreadSteps: &pb.ThreadSteps{Thread: th.Id}}).GetSteps().Steps
	for i, s := range all {
		if s.Index != int32(i+1) {
			t.Fatalf("steps across runs are not numbered in order: %d is %+v", i, s)
		}
	}
	last := all[len(all)-1]
	for _, s := range all[len(steps):] {
		if s.Kind == "computer" {
			last = s
		}
	}
	if len(all) <= len(steps) || last.Label != "Click (40, 50)" || last.Why != "open the menu" || last.ScreenshotBlob == "" {
		t.Fatalf("the second run's steps %+v", all[len(steps):])
	}
	next := app.Do(&pb.Request_ThreadSteps{ThreadSteps: &pb.ThreadSteps{Thread: th.Id, After: int32(len(steps))}}).GetSteps().Steps
	if len(next) != len(all)-len(steps) || next[0].Index != int32(len(steps)+1) {
		t.Fatalf("the page after the first run %+v", next)
	}
	if r, err := br.HTTP.Get(fmt.Sprintf("%s/v1/threads/%s/steps/%d", b.URL, th.Id, last.Index)); err != nil || r.StatusCode != http.StatusOK {
		t.Fatalf("the second run's picture: %v %v", r.StatusCode, err)
	}
}

// Bug: Postgres takes no NUL, so what a command printed with one was refused, the run sent the same events again for
// ever, and the thread never came to its end.
func TestACommandThatPrintsANul(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Binary")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code", Scenario: `{"rules":[
 {"match":["start: list"],"steps":[{"tool":"Bash","input":{"command":"printf 'one\\0two'","description":"List them"}},{"text":"Two of them."}]}
]}`})
	th := kit.StartThread(t, app, pr.Id, "start: list")
	app.Subscribe("thread:" + th.Id)
	kit.WaitFinished(t, app, th.Id, 1)
	if out := kit.ToolBy(app, th.Id, "Bash").GetOutput(); out != "one�two" {
		t.Fatalf("the thread shows %q", out)
	}
}
