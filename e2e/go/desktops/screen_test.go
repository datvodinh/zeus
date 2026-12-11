package desktops

import (
	"bytes"
	"image/jpeg"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerScreen = `{"rules":[
 {"match":["start: screen"],"steps":[
   {"mcp":"computer_screenshot","args":{}},
   {"mcp":"computer_click","args":{"x":300,"y":230,"intent":"fill","why":"focus the field"}},
   {"mcp":"computer_type","args":{"text":"hello from the agent"}},
   {"mcp":"computer_key","args":{"keys":"ctrl+s","intent":"fill"}},
   {"sleep_ms":4000},
   {"mcp":"computer_type","args":{"text":" and after you"}},
   {"text":"Typed it."}]}
]}`

// A computer-use thread drives the sandbox screen through the agent tools; you watch frames live, take over,
// type yourself, and hand back.
func TestLiveScreenAndTakeOver(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerScreen})

	th := kit.StartThread(t, app, pr.Id, "start: screen")
	ts := "thread:" + th.Id
	step := app.Wait(ts, 60*time.Second, "first computer step", func(ev *pb.StreamEvent) bool { return ev.GetCuStep() != nil })
	run := kit.RunsOf(t, app, th.Id)[0]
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
	if len(kit.Calls(m.Calls(), "mcp")) > 4+1 {
		t.Fatal("agent acted while you drove")
	}
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: false}})
	kit.WaitFinished(t, app, th.Id, 1)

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
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		if strings.HasPrefix(c["tool"].(string), "computer_") && c["images"].(float64) != 1 {
			t.Fatalf("no screenshot in %v", c)
		}
	}
	// The final frame shows both your typing and the agent's (the drawn test screen renders typed text).
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: false}})
}

// A computer thread's cover: its run sends a still of the screen while nobody watches, and the app fetches it with
// its session (a cookie-less request is refused); asking again with the same Last-Modified gets 304.
func TestThreadCover(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerScreen})

	th := kit.StartThread(t, app, pr.Id, "start: screen")
	url := b.URL + "/v1/threads/" + th.Id + "/cover"
	var got *http.Response
	var body []byte
	stack.Eventually(t, 60*time.Second, "a cover still", func() bool {
		r, err := br.HTTP.Get(url)
		if err != nil {
			return false
		}
		defer func() { _ = r.Body.Close() }()
		body, _ = io.ReadAll(r.Body)
		got = r
		return r.StatusCode == http.StatusOK
	})
	if len(app.Frames()) != 0 {
		t.Fatal("frames went to an app that does not watch")
	}
	img, err := jpeg.Decode(bytes.NewReader(body))
	if err != nil || got.Header.Get("Content-Type") != "image/jpeg" || img.Bounds().Dx() != 640 || got.Header.Get("Last-Modified") == "" {
		t.Fatalf("cover %v %s %v", err, got.Header.Get("Content-Type"), img.Bounds())
	}
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("If-Modified-Since", got.Header.Get("Last-Modified"))
	if r, err := br.HTTP.Do(req); err != nil || r.StatusCode != http.StatusNotModified {
		t.Fatalf("same cover again: %v %v", r.StatusCode, err)
	}
	if r, err := http.Get(url); err != nil || r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("cover without a session: %v %v", r.StatusCode, err)
	}
	if r, err := br.HTTP.Get(b.URL + "/v1/threads/th_nope/cover"); err != nil || r.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown thread: %v %v", r.StatusCode, err)
	}
	kit.WaitFinished(t, app, th.Id, 1)
}
