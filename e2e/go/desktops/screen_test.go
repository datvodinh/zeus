package desktops

import (
	"bytes"
	"errors"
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

// A computer-use thread drives its sandbox through the agent tools, and you watch it as JPEG frames over the socket:
// full frames for the thread's screen, 320 px thumbnails for lists. The agent's steps run as it chose them.
func TestWatchingAnAgentIsFrames(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerScreen})

	th := kit.StartThread(t, app, pr.Id, "start: screen")
	ts := "thread:" + th.Id
	step := app.Wait(ts, 60*time.Second, "first computer step", func(ev *pb.StreamEvent) bool { return ev.GetCuStep() != nil })
	run := kit.RunsOf(t, app, th.Id)[0]
	if res := app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: true}}); res.GetScreenLive() != nil {
		t.Fatalf("a watch answered %v, want frames only", res)
	}
	stack.Eventually(t, 20*time.Second, "live frames", func() bool { return len(app.Frames()) >= 3 })
	f := app.Frames()[0]
	img, err := jpeg.Decode(bytes.NewReader(f.Jpeg))
	if err != nil || f.Width != 1280 || f.Height != 800 || img.Bounds().Dx() != 1280 || f.Run != run.Id {
		t.Fatalf("frame %dx%d %v", f.Width, f.Height, err)
	}
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: true, Thumb: true}})
	stack.Eventually(t, 20*time.Second, "thumbnails", func() bool {
		for _, f := range app.Frames() {
			if f.Thumb && f.Run == run.Id {
				img, err := jpeg.Decode(bytes.NewReader(f.Jpeg))
				return err == nil && img.Bounds().Dx() == 320
			}
		}
		return false
	})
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
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: false}})
}

// A person only watches an agent's desktop: taking control of it, by its run or its desktop id, and input to it are
// refused with forbidden, reason agent_desktop, and the agent never waits for a person.
func TestAgentDesktopRefusesControl(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerScreen})

	th := kit.StartThread(t, app, pr.Id, "start: screen")
	ts := "thread:" + th.Id
	app.Wait(ts, 60*time.Second, "first computer step", func(ev *pb.StreamEvent) bool { return ev.GetCuStep() != nil })
	run := kit.RunsOf(t, app, th.Id)[0]
	refused := func(what string, p any) {
		t.Helper()
		var re *stack.RPCError
		if _, err := app.Try(p); !errors.As(err, &re) || re.Code != "forbidden" || re.Reason != "agent_desktop" {
			t.Fatalf("%s: %v", what, err)
		}
	}
	refused("take over by run", &pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: true}})
	refused("take over by desktop", &pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: "run:" + run.Id, TakeOver: true}})
	refused("input by run", &pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run.Id, Action: "type", Text: "x"}})
	refused("input by desktop", &pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Desktop: "run:" + run.Id, Action: "click", X: 1, Y: 1}})
	kit.WaitFinished(t, app, th.Id, 1)
	for _, ev := range app.Events(ts) {
		if s := ev.GetScreen(); s != nil && s.Driving == "you" {
			t.Fatal("the thread was told a person drives its desktop")
		}
	}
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
