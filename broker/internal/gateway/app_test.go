package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

const wait = 10 * time.Second

// client is an app's end of the socket.
type client struct {
	conn   *wire.Conn
	events chan *pb.StreamEvent
}

// dial opens a socket to h and serves the client's end until the test ends.
func dial(t *testing.T, h http.Handler, header http.Header) *client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	ws, res, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), &websocket.DialOptions{HTTPHeader: header})
	if res != nil && res.Body != nil {
		_ = res.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	c := &client{conn: wire.New(ws), events: make(chan *pb.StreamEvent, 20000)}
	c.conn.OnEvent = func(_ context.Context, ev *pb.Event) {
		if se := ev.GetStreamEvent(); se != nil {
			c.events <- se
		}
	}
	go func() { _ = c.conn.Serve(context.Background()) }()
	t.Cleanup(func() { c.conn.Close("test over") })
	return c
}

// connect opens a signed-in session on the rig's App, the way Serve does, as who.
func (r *rig) connect(t *testing.T, who auth.Identity) *client {
	t.Helper()
	return dial(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ws, err := websocket.Accept(w, req, nil)
		if err != nil {
			return
		}
		a := r.as(who)
		a.conn = wire.New(ws)
		a.conn.OnRequest = a.handle
		_ = a.conn.Serve(context.WithoutCancel(req.Context()))
		a.closeAll()
	}), nil)
}

func (c *client) call(t *testing.T, req *pb.Request) (*pb.Response, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	return c.conn.Call(ctx, req)
}

func (c *client) subscribe(t *testing.T, cursors ...*pb.StreamCursor) error {
	t.Helper()
	_, err := c.call(t, &pb.Request{Params: &pb.Request_Subscribe{Subscribe: &pb.Subscribe{Streams: cursors}}})
	return err
}

func (c *client) next(t *testing.T) *pb.StreamEvent {
	t.Helper()
	select {
	case ev := <-c.events:
		return ev
	case <-time.After(wait):
		t.Fatal("no event arrived")
		return nil
	}
}

func (c *client) wantSeqs(t *testing.T, want ...uint64) {
	t.Helper()
	for _, seq := range want {
		if ev := c.next(t); ev.Seq != seq {
			t.Fatalf("event seq = %d, want %d", ev.Seq, seq)
		}
	}
}

// follower waits for the one subscription on a stream.
func follower(t *testing.T, f *fakeStreams, stream string) *eventlog.Sub {
	t.Helper()
	subs := f.following(stream)
	if len(subs) != 1 {
		t.Fatalf("%d subscriptions on %s, want 1", len(subs), stream)
	}
	return subs[0]
}

func live(seq uint64) *pb.StreamEvent {
	return &pb.StreamEvent{Stream: "chat:p_1", Seq: seq, Kind: "live"}
}

func TestLiveEventsFollowInOrder(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.streams.store("chat:p_1", 1, 2)
	c := r.connect(t, ada)
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1"}); err != nil {
		t.Fatal(err)
	}
	c.wantSeqs(t, 1, 2)
	sub := follower(t, r.streams, "chat:p_1")

	sub.C <- live(3)
	if ev := c.next(t); ev.Seq != 3 || ev.Kind != "live" {
		t.Fatalf("event = %v, want the live one", ev)
	}
	// One it has already: dropped.
	sub.C <- live(2)
	sub.C <- live(3)
	sub.C <- live(4)
	c.wantSeqs(t, 4)

	// 5 and 6 never came live: 7 shows the gap, and the log fills it.
	r.streams.store("chat:p_1", 5, 7)
	sub.C <- live(7)
	for _, seq := range []uint64{5, 6, 7} {
		if ev := c.next(t); ev.Seq != seq || ev.Kind != "test" {
			t.Fatalf("event = %v, want %d read from the log", ev, seq)
		}
	}
	sub.C <- live(8)
	c.wantSeqs(t, 8)
}

func TestServeAnswersRequestsAndTellsWhenTheViewerLeaves(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.project.gone = make(chan desktops.Viewer, 1)
	c := dial(t, http.HandlerFunc(r.app.Serve), http.Header{"Origin": {"https://app.example.com"}})
	res, err := c.call(t, &pb.Request{Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}})
	if err != nil || len(res.GetMachines().GetMachines()) != 2 {
		t.Fatalf("machine.list = (%v, %v)", res, err)
	}
	_, err = c.call(t, &pb.Request{Method: "run.events", Params: &pb.Request_RunEvents{RunEvents: &pb.RunEvents{}}})
	if we := wantCode(t, err, "forbidden"); we.Message != "run.events is not an app method" {
		t.Errorf("message = %q", we.Message)
	}
	c.conn.Close("bye")
	select {
	case v := <-r.project.gone:
		if !strings.HasPrefix(v.ViewerID(), "v_") {
			t.Errorf("viewer id = %q", v.ViewerID())
		}
	case <-time.After(wait):
		t.Fatal("the project side never heard the viewer left")
	}
}

func TestServeRefusesAnotherSitesPage(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	srv := httptest.NewServer(http.HandlerFunc(r.app.Serve))
	t.Cleanup(srv.Close)
	for _, origin := range []string{"https://evil.example.com", "https://app.example.com.evil.net", "http://localhost:5173"} {
		ctx, cancel := context.WithTimeout(context.Background(), wait)
		ws, res, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
		cancel()
		if err == nil {
			_ = ws.CloseNow()
			t.Errorf("%s: the socket opened", origin)
			continue
		}
		if res == nil || res.StatusCode != http.StatusForbidden {
			t.Errorf("%s: answer = %v, want 403", origin, res)
		}
		if res != nil && res.Body != nil {
			_ = res.Body.Close()
		}
	}
	if got := r.project.all(); len(got) != 0 {
		t.Errorf("a refused socket reached the project side: %q", got)
	}
}
