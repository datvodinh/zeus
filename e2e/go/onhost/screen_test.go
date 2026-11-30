package onhost

import (
	"bytes"
	"image/jpeg"
	"io"
	"net/http"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerScreen = `{"rules":[
 {"match":["start: screen"],"steps":[
   {"mcp":"computer_screenshot","args":{}},
   {"mcp":"computer_type","args":{"text":"hello from the agent"}},
   {"sleep_ms":4000},
   {"mcp":"computer_type","args":{"text":" and after you"}},
   {"text":"Typed it."}]}
]}`

// The screen of a thread in a project on its computer: the broker shows it as it shows any screen (the frames come
// from the computer that runs the thread), while who drives is the thread's news and is kept with the thread. The
// thread's cover is kept there too.
func TestTheScreenOfAThreadOfAProjectOnItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	br, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerScreen})
	pr := onHost(t, app, "Desk")

	th := kit.StartThread(t, app, pr.Id, "start: screen")
	ts := "thread:" + th.Id
	app.Wait(ts, 60*time.Second, "first computer step", func(ev *pb.StreamEvent) bool { return ev.GetCuStep() != nil })
	run := kit.RunsOf(t, app, th.Id)[0]
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: true}})
	stack.Eventually(t, 20*time.Second, "live frames", func() bool { return len(app.Frames()) >= 3 })
	if f := app.Frames()[0]; f.Run != run.Id || f.Width != 1280 {
		t.Fatalf("frame of %q, %d wide", f.Run, f.Width)
	}
	if _, err := app.Try(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run.Id, Action: "type", Text: "x"}}); err == nil {
		t.Fatal("input accepted without taking over")
	}
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: true}})
	app.Wait(ts, 5*time.Second, "you drive", func(ev *pb.StreamEvent) bool {
		s := ev.GetScreen()
		return s != nil && s.Driving == "you"
	})
	app.Do(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run.Id, Action: "type", Text: " you typed"}})
	time.Sleep(5 * time.Second) // the agent's next action waits while you drive
	if n := len(kit.Calls(m.Calls(), "mcp")); n > 2+1 {
		t.Fatalf("the agent acted while you drove: %d calls", n)
	}
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: false}})
	kit.WaitFinished(t, app, th.Id, 1)
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: false}})

	// The cover came through the broker from the project's computer.
	var body []byte
	stack.Eventually(t, 30*time.Second, "the thread's cover", func() bool {
		r, err := br.HTTP.Get(b.URL + "/v1/threads/" + th.Id + "/cover")
		if err != nil {
			return false
		}
		defer func() { _ = r.Body.Close() }()
		body, _ = io.ReadAll(r.Body)
		return r.StatusCode == http.StatusOK
	})
	if img, err := jpeg.Decode(bytes.NewReader(body)); err != nil || img.Bounds().Dx() != 640 {
		t.Fatalf("cover: %v", err)
	}
	// None of the thread is in the broker's own log, the driver's news included.
	if ours := b.Strings(`SELECT count(*)::text FROM public.events WHERE stream = $1`, ts); ours[0] != "0" {
		t.Fatalf("%s events of the thread in the broker", ours[0])
	}
}
