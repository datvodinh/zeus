package gateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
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

// got is the seqs of the events that have arrived so far, without waiting.
func (c *client) got() []uint64 {
	var out []uint64
	for {
		select {
		case ev := <-c.events:
			out = append(out, ev.Seq)
		default:
			return out
		}
	}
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

func live(stream string, seq uint64) *pb.StreamEvent {
	return &pb.StreamEvent{Stream: stream, Seq: seq, Kind: "live"}
}

func TestSubscribeReplaysBeforeItAnswers(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.streams.store("chat:p_1", 1, 5)
	r.streams.store("inbox", 1, 2)
	c := r.connect(t, ada)
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1", SinceSeq: 2}, &pb.StreamCursor{Stream: "inbox"}); err != nil {
		t.Fatal(err)
	}
	// The response is read after every event sent before it: the replay is whole by now.
	got := c.got()
	slices.Sort(got)
	if !slices.Equal(got, []uint64{1, 2, 3, 4, 5}) {
		t.Errorf("replayed seqs = %v, want chat 3-5 and inbox 1-2", got)
	}
	if rp := r.streams.replayed(); !slices.Contains(rp, "chat:p_1 2-5") || !slices.Contains(rp, "inbox 0-2") || len(rp) != 2 {
		t.Errorf("replays = %q", rp)
	}
}

func TestSubscribeAtTheHeadReplaysNothing(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.streams.store("thread:t_1", 1, 3)
	c := r.connect(t, ada)
	for _, since := range []uint64{3, 99} {
		if err := c.subscribe(t, &pb.StreamCursor{Stream: "thread:t_1", SinceSeq: since}); err != nil {
			t.Fatal(err)
		}
	}
	if got := c.got(); len(got) != 0 {
		t.Errorf("events = %v, want none", got)
	}
	if rp := r.streams.replayed(); len(rp) != 0 {
		t.Errorf("replays = %q, want none", rp)
	}
}

func TestALongReplayIsReadOneWindowAtATime(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.streams.store("chat:p_1", 1, 12000)
	c := r.connect(t, ada)
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1"}); err != nil {
		t.Fatal(err)
	}
	got := c.got()
	if len(got) != 12000 || !slices.IsSorted(got) || got[0] != 1 || got[11999] != 12000 {
		t.Errorf("%d events, want 1..12000 in order", len(got))
	}
	want := []string{"chat:p_1 0-5000", "chat:p_1 5000-10000", "chat:p_1 10000-12000"}
	if rp := r.streams.replayed(); !slices.Equal(rp, want) {
		t.Errorf("replays = %q, want %q", rp, want)
	}
}

func TestSubscribeRefusesAStreamItDoesNotKnow(t *testing.T) {
	t.Parallel()
	for _, stream := range []string{"", "nope", "run:r_1", "Chat:p_1", "inbox:x", " chat:p_1"} {
		r := newRig(t)
		c := r.connect(t, ada)
		err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1"}, &pb.StreamCursor{Stream: stream})
		_ = wantCode(t, err, "bad_request")
		if n := len(r.streams.following("chat:p_1")); n != 0 {
			t.Errorf("%q: the good stream beside it was followed", stream)
		}
	}
}

func TestValidStream(t *testing.T) {
	t.Parallel()
	for stream, want := range map[string]bool{
		"inbox": true, "fleet": true, "projects": true, "chat:p_1": true, "thread:t_1": true, "schedules:p_1": true, "files:p_1": true,
		"chat:": true, "": false, "chat": false, "inbox2": false, "run:r_1": false, "THREAD:t": false, "x chat:p": false,
	} {
		if got := validStream(stream); got != want {
			t.Errorf("validStream(%q) = %v, want %v", stream, got, want)
		}
	}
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

	sub.C <- live("chat:p_1", 3)
	if ev := c.next(t); ev.Seq != 3 || ev.Kind != "live" {
		t.Fatalf("event = %v, want the live one", ev)
	}
	// One it has already: dropped.
	sub.C <- live("chat:p_1", 2)
	sub.C <- live("chat:p_1", 3)
	sub.C <- live("chat:p_1", 4)
	c.wantSeqs(t, 4)

	// 5 and 6 never came live: 7 shows the gap, and the log fills it.
	r.streams.store("chat:p_1", 5, 7)
	sub.C <- live("chat:p_1", 7)
	for _, seq := range []uint64{5, 6, 7} {
		if ev := c.next(t); ev.Seq != seq || ev.Kind != "test" {
			t.Fatalf("event = %v, want %d read from the log", ev, seq)
		}
	}
	sub.C <- live("chat:p_1", 8)
	c.wantSeqs(t, 8)
}

func TestASubscriberThatFellBehindReadsTheLog(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	c := r.connect(t, ada)
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "thread:t_1"}); err != nil {
		t.Fatal(err)
	}
	sub := follower(t, r.streams, "thread:t_1")
	r.streams.store("thread:t_1", 1, 3)
	sub.Behind <- struct{}{}
	c.wantSeqs(t, 1, 2, 3)
	sub.C <- live("thread:t_1", 4)
	c.wantSeqs(t, 4)
}

func TestAReplayThatFailsIsTriedAgain(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.streams.store("chat:p_1", 1, 2)
	r.streams.headErr = errors.New("the stream's computer is away")
	c := r.connect(t, ada)
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1"}); err != nil {
		t.Fatalf("subscribe = %v, want it to hold while the stream cannot be read", err)
	}
	if got := c.got(); len(got) != 0 {
		t.Fatalf("events = %v before the stream could be read", got)
	}
	sub := follower(t, r.streams, "chat:p_1")
	r.streams.mu.Lock()
	r.streams.headErr = nil
	r.streams.mu.Unlock()
	sub.Behind <- struct{}{}
	c.wantSeqs(t, 1, 2)
}

func (f *fakeStreams) waitLeft(t *testing.T, stream string) {
	t.Helper()
	select {
	case got := <-f.left:
		if got != stream {
			t.Fatalf("unsubscribed from %q, want %q", got, stream)
		}
	case <-time.After(wait):
		t.Fatalf("%s was never unsubscribed", stream)
	}
}

func TestUnsubscribeStopsAStream(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	c := r.connect(t, ada)
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1"}, &pb.StreamCursor{Stream: "chat:p_2"}); err != nil {
		t.Fatal(err)
	}
	one, two := follower(t, r.streams, "chat:p_1"), follower(t, r.streams, "chat:p_2")
	if _, err := c.call(t, &pb.Request{Params: &pb.Request_Unsubscribe{Unsubscribe: &pb.Unsubscribe{Streams: []string{"chat:p_1", "chat:never"}}}}); err != nil {
		t.Fatal(err)
	}
	r.streams.waitLeft(t, "chat:p_1")
	if n := len(r.streams.following("chat:p_1")); n != 0 {
		t.Errorf("%d subscriptions left on the stream", n)
	}
	one.C <- live("chat:p_1", 1)
	two.C <- live("chat:p_2", 1)
	if ev := c.next(t); ev.Stream != "chat:p_2" {
		t.Errorf("event on %s arrived after it was unsubscribed", ev.Stream)
	}
}

func TestSubscribingAgainReplacesTheSubscription(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.streams.store("chat:p_1", 1, 3)
	c := r.connect(t, ada)
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1", SinceSeq: 3}); err != nil {
		t.Fatal(err)
	}
	first := follower(t, r.streams, "chat:p_1")
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1", SinceSeq: 1}); err != nil {
		t.Fatal(err)
	}
	r.streams.waitLeft(t, "chat:p_1")
	second := follower(t, r.streams, "chat:p_1")
	if first == second {
		t.Fatal("the old subscription was kept")
	}
	c.wantSeqs(t, 2, 3)
	second.C <- live("chat:p_1", 4)
	c.wantSeqs(t, 4)
}

func TestASocketThatClosesLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.project.gone = make(chan desktops.Viewer, 1)
	c := r.connect(t, ada)
	if err := c.subscribe(t, &pb.StreamCursor{Stream: "chat:p_1"}, &pb.StreamCursor{Stream: "inbox"}); err != nil {
		t.Fatal(err)
	}
	c.conn.Close("bye")
	select {
	case v := <-r.project.gone:
		if v.ViewerID() != "v_test" {
			t.Errorf("viewer gone = %q", v.ViewerID())
		}
	case <-time.After(wait):
		t.Fatal("the project side never heard the viewer left")
	}
	if a, b := len(r.streams.following("chat:p_1")), len(r.streams.following("inbox")); a+b != 0 {
		t.Errorf("%d subscriptions left after the socket closed", a+b)
	}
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

func TestOriginPatterns(t *testing.T) {
	t.Parallel()
	for public, want := range map[string]string{
		"https://app.example.com":       "app.example.com",
		"https://app.example.com/":      "app.example.com",
		"http://localhost:8080":         "localhost:8080",
		"http://localhost:8080///":      "localhost:8080",
		"app.example.com":               "app.example.com",
		"":                              "",
		"https://app.example.com/base/": "app.example.com/base",
	} {
		if got := originPatterns(public); len(got) != 1 || got[0] != want {
			t.Errorf("originPatterns(%q) = %q, want [%q]", public, got, want)
		}
	}
}
