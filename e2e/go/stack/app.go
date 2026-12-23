package stack

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/shared/gen/protocolv1"
)

// App is one signed-in client socket (what the web, Mac and iPhone apps hold).
type App struct {
	t      testing.TB
	br     *Browser
	conn   *conn
	mu     sync.Mutex
	events map[string][]*pb.StreamEvent
	frames []*pb.ScreenFrame
	cancel context.CancelFunc
}

// Open dials /v1/ws with the browser's session cookie.
func (br *Browser) Open() *App {
	a, err := br.TryOpen()
	if err != nil {
		br.t.Fatalf("open app socket: %v", err)
	}
	return a
}

// TryOpen dials and returns the error (e.g. signed out).
func (br *Browser) TryOpen() (*App, error) {
	h := http.Header{}
	h.Set("Cookie", br.Cookie())
	h.Set("Origin", br.b.URL)
	ctx, cancel := context.WithCancel(context.Background())
	ws, _, err := websocket.Dial(ctx, strings.Replace(br.b.URL, "http://", "ws://", 1)+"/v1/ws", &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		cancel()
		return nil, err
	}
	a := &App{t: br.t, br: br, events: map[string][]*pb.StreamEvent{}, cancel: cancel}
	a.conn = newConn(ws, func(ev *pb.Event) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if se := ev.GetStreamEvent(); se != nil {
			a.events[se.Stream] = append(a.events[se.Stream], se)
		}
		if f := ev.GetScreenFrame(); f != nil {
			a.frames = append(a.frames, f)
		}
	})
	go a.conn.serve(ctx)
	br.t.Cleanup(a.Close)
	return a, nil
}

// Close ends the socket.
func (a *App) Close() {
	a.conn.close()
	a.cancel()
}

// Try sends a request.
func (a *App) Try(p any) (*pb.Response, error) {
	req := &pb.Request{}
	setParams(req, p)
	if c := req.GetProjectCreate(); c != nil && c.CoordinatorMachine == "" && a.br != nil && a.br.b != nil {
		a.br.b.hostFor(a)
	}
	ctx, cancel := context.WithTimeout(context.Background(), Patience(30*time.Second))
	defer cancel()
	res, err := a.conn.call(ctx, req)
	if err == nil && req.GetProjectCreate() != nil && a.br != nil && a.br.b != nil {
		a.br.b.allowMachines(a)
	}
	return res, err
}

// Do sends a request and fails the test on error.
func (a *App) Do(p any) *pb.Response {
	a.t.Helper()
	res, err := a.Try(p)
	if err != nil {
		a.t.Fatalf("%T: %v", p, err)
	}
	return res
}

// Subscribe follows streams from the start.
func (a *App) Subscribe(streams ...string) {
	a.t.Helper()
	var cs []*pb.StreamCursor
	for _, s := range streams {
		cs = append(cs, &pb.StreamCursor{Stream: s})
	}
	a.Do(&pb.Request_Subscribe{Subscribe: &pb.Subscribe{Streams: cs}})
}

// SubscribeFrom follows one stream from after a seq, the way an app that already holds the stream up to there
// resubscribes.
func (a *App) SubscribeFrom(stream string, since uint64) {
	a.t.Helper()
	a.Do(&pb.Request_Subscribe{Subscribe: &pb.Subscribe{Streams: []*pb.StreamCursor{{Stream: stream, SinceSeq: since}}}})
}

// Events returns what arrived on a stream so far.
func (a *App) Events(stream string) []*pb.StreamEvent {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]*pb.StreamEvent(nil), a.events[stream]...)
}

// Frames returns screen frames received.
func (a *App) Frames() []*pb.ScreenFrame {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]*pb.ScreenFrame(nil), a.frames...)
}

// Wait returns the first event on stream matching f.
func (a *App) Wait(stream string, d time.Duration, what string, f func(*pb.StreamEvent) bool) *pb.StreamEvent {
	a.t.Helper()
	var got *pb.StreamEvent
	Eventually(a.t, d, what, func() bool {
		for _, ev := range a.Events(stream) {
			if f(ev) {
				got = ev
				return true
			}
		}
		return false
	})
	return got
}

// Text folds a stream's agent messages (merge by id, appends concatenate) and returns them in order.
func (a *App) Text(stream string) []string {
	order := []string{}
	byID := map[string]string{}
	for _, ev := range a.Events(stream) {
		var txt string
		var app bool
		switch {
		case ev.GetAgentMessage() != nil:
			txt, app = ev.GetAgentMessage().Text, ev.GetAgentMessage().Append
		case ev.GetChatMessage() != nil:
			txt, app = ev.GetChatMessage().Text, ev.GetChatMessage().Append
		default:
			continue
		}
		if _, ok := byID[ev.Id]; !ok {
			order = append(order, ev.Id)
		}
		if app {
			byID[ev.Id] += txt
		} else {
			byID[ev.Id] = txt
		}
	}
	out := make([]string, len(order))
	for i, id := range order {
		out[i] = byID[id]
	}
	return out
}

// Latest folds events by id and returns the last state of each id that matches f.
func (a *App) Latest(stream string, f func(*pb.StreamEvent) bool) map[string]*pb.StreamEvent {
	out := map[string]*pb.StreamEvent{}
	for _, ev := range a.Events(stream) {
		if f(ev) {
			out[ev.Id] = ev
		}
	}
	return out
}

// Raw sends a whole request (tests driving the broker from outside Go, like the web suite's seeding).
func (a *App) Raw(req *pb.Request) (*pb.Response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), Patience(30*time.Second))
	defer cancel()
	return a.conn.call(ctx, req)
}

// StepUp confirms with the passkey of the browser this socket was opened from, as the apps do before approving a
// computer or opening an editor.
func (a *App) StepUp() { a.br.StepUp() }
