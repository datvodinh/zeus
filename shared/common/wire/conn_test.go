package wire

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/shared/gen/protocolv1"
)

// sockets returns the two ends of one WebSocket over loopback.
func sockets(t *testing.T) (client, server *websocket.Conn) {
	t.Helper()
	got := make(chan *websocket.Conn, 1)
	hold := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		got <- ws
		<-hold
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(hold) })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.CloseNow() })
	server = <-got
	t.Cleanup(func() { _ = server.CloseNow() })
	return client, server
}

// conns returns two served Conns joined to each other; setup runs before either serves.
func conns(t *testing.T, setup func(a, b *Conn)) (*Conn, *Conn) {
	t.Helper()
	wa, wb := sockets(t)
	a, b := New(wa), New(wb)
	if setup != nil {
		setup(a, b)
	}
	go func() { _ = a.Serve(context.Background()) }()
	go func() { _ = b.Serve(context.Background()) }()
	t.Cleanup(func() { a.Close("test over"); b.Close("test over") })
	return a, b
}

func ctx5(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func chatSend(text string) *pb.Request {
	return &pb.Request{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p1", Text: text}}}
}

func TestCallFillsIdAndMethodAndReturnsTheHandlersResult(t *testing.T) {
	t.Parallel()
	var seen *pb.Request
	a, _ := conns(t, func(_, b *Conn) {
		b.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			seen = req
			return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: &pb.Project{Id: "p1"}}}}, nil
		}
	})
	req := chatSend("hello")
	res, err := a.Call(ctx5(t), req)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Ok || res.Id != req.Id || res.GetProject().GetProject().GetId() != "p1" {
		t.Fatalf("response = %v", res)
	}
	if seen.Id == "" || seen.Method != "chat.send" || seen.GetChatSend().GetText() != "hello" {
		t.Fatalf("the handler got %v", seen)
	}
	second := chatSend("again")
	if _, err := a.Call(ctx5(t), second); err != nil || second.Id == req.Id {
		t.Fatalf("second call id %q, first %q, err %v", second.Id, req.Id, err)
	}
}

func TestCallKeepsAnIdAndMethodTheCallerSet(t *testing.T) {
	t.Parallel()
	var seen *pb.Request
	a, _ := conns(t, func(_, b *Conn) {
		b.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			seen = req
			return nil, nil
		}
	})
	req := chatSend("x")
	req.Id, req.Method = "mine", "custom.method"
	res, err := a.Call(ctx5(t), req)
	if err != nil || res.Id != "mine" || seen.Method != "custom.method" {
		t.Fatalf("res %v, err %v, seen %v", res, err, seen)
	}
}

func TestANilResultWithNoErrorAnswersOk(t *testing.T) {
	t.Parallel()
	a, _ := conns(t, func(_, b *Conn) {
		b.OnRequest = func(context.Context, *pb.Request) (*pb.Response, error) { return nil, nil }
	})
	res, err := a.Call(ctx5(t), chatSend("x"))
	if err != nil || !res.Ok || res.GetDone() == nil {
		t.Fatalf("Call = %v, %v", res, err)
	}
}

func TestAHandlersErrorReachesTheCallerWithItsCode(t *testing.T) {
	t.Parallel()
	a, _ := conns(t, func(_, b *Conn) {
		b.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			switch req.GetChatSend().GetText() {
			case "refuse":
				return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: &pb.Project{Id: "leak"}}}},
					&Error{Code: "conflict", Message: "too many threads", Reason: "per_thread", Counts: map[string]int32{"open": 8, "limit": 8}}
			case "wrapped":
				return nil, errors.Join(errors.New("context"), Errf("not_found", "no thread %s", "th_1"))
			}
			return nil, errors.New("disk full")
		}
	})
	res, err := a.Call(ctx5(t), chatSend("refuse"))
	we, ok := errors.AsType[*Error](err)
	if !ok || we.Code != "conflict" || we.Message != "too many threads" || we.Reason != "per_thread" || we.Counts["open"] != 8 || we.Counts["limit"] != 8 {
		t.Fatalf("err = %#v", err)
	}
	if res == nil || res.Ok || res.Result != nil {
		t.Fatalf("a refusal carried a result: %v", res)
	}
	if we.Error() != "conflict: too many threads" {
		t.Fatalf("Error() = %q", we.Error())
	}
	_, err = a.Call(ctx5(t), chatSend("wrapped"))
	if we, ok := errors.AsType[*Error](err); !ok || we.Code != "not_found" || we.Message != "no thread th_1" {
		t.Fatalf("err = %#v", err)
	}
	_, err = a.Call(ctx5(t), chatSend("plain"))
	if we, ok := errors.AsType[*Error](err); !ok || we.Code != "internal" || we.Message != "disk full" {
		t.Fatalf("err = %#v", err)
	}
}

func TestARequestWithNoHandlerIsABadRequest(t *testing.T) {
	t.Parallel()
	a, _ := conns(t, nil)
	_, err := a.Call(ctx5(t), chatSend("x"))
	if we, ok := errors.AsType[*Error](err); !ok || we.Code != "bad_request" {
		t.Fatalf("err = %#v", err)
	}
}

func TestPushReachesTheOtherEndsEventHandler(t *testing.T) {
	t.Parallel()
	got := make(chan *pb.Event, 1)
	a, _ := conns(t, func(_, b *Conn) {
		b.OnEvent = func(_ context.Context, ev *pb.Event) { got <- ev }
	})
	if err := a.Push(ctx5(t), &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: "r_1", Reason: "user"}}}); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-got:
		if ev.GetRunCancel().GetRun() != "r_1" || ev.GetRunCancel().GetReason() != "user" {
			t.Fatalf("event = %v", ev)
		}
	case <-ctx5(t).Done():
		t.Fatal("the event did not arrive")
	}
}

func TestAnEventWithNoHandlerIsDroppedAndTheConnectionGoesOn(t *testing.T) {
	t.Parallel()
	a, _ := conns(t, func(_, b *Conn) {
		b.OnRequest = func(context.Context, *pb.Request) (*pb.Response, error) { return nil, nil }
	})
	if err := a.Push(ctx5(t), &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: "r_1"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Call(ctx5(t), chatSend("x")); err != nil {
		t.Fatal(err)
	}
}

func TestServeSkipsFramesItCannotReadAndIgnoresFieldsItDoesNotKnow(t *testing.T) {
	t.Parallel()
	raw, wb := sockets(t)
	b := New(wb)
	b.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
		return nil, Errf("not_found", "%s", req.Method)
	}
	go func() { _ = b.Serve(context.Background()) }()
	t.Cleanup(func() { b.Close("test over") })
	// Closed first, so b's closing handshake does not wait for an end that no longer reads.
	t.Cleanup(func() { _ = raw.CloseNow() })
	ctx := ctx5(t)
	for _, frame := range []string{
		"not json",
		`{"req":`,
		`{"req":{"id":5}}`,
		`[]`,
		`{}`,
		`{"res":{"id":"nobody waits for this","ok":true}}`,
		`{"req":{"id":"q1","method":"m","field_from_the_future":{"a":1}},"also_new":true}`,
	} {
		if err := raw.Write(ctx, websocket.MessageText, []byte(frame)); err != nil {
			t.Fatal(err)
		}
	}
	_, got, err := raw.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	f := &pb.Frame{}
	if err := unmarshal.Unmarshal(got, f); err != nil {
		t.Fatal(err)
	}
	if res := f.GetRes(); res.GetId() != "q1" || res.GetOk() || res.GetError().GetCode() != "not_found" || res.GetError().GetMessage() != "m" {
		t.Fatalf("the first answer is %s, want the refusal of q1", got)
	}
}

func TestServeEndsOnAFrameLargerThanTheReadLimit(t *testing.T) {
	t.Parallel()
	raw, wb := sockets(t)
	b := New(wb)
	done := make(chan error, 1)
	go func() { done <- b.Serve(context.Background()) }()
	// The reader answers the close frame the limit brings, so neither end waits out a closing handshake.
	go func() { _, _, _ = raw.Read(context.Background()) }()
	go func() { _ = raw.Write(context.Background(), websocket.MessageText, make([]byte, 33<<20)) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Serve ended without an error")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("Serve read a frame of 33 MB")
	}
	select {
	case <-b.Closed():
	case <-time.After(5 * time.Second):
		t.Fatal("Closed is still open after Serve ended")
	}
}

func TestCallEndsWhenTheConnectionCloses(t *testing.T) {
	t.Parallel()
	started := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	a, b := conns(t, func(_, b *Conn) {
		b.OnRequest = func(context.Context, *pb.Request) (*pb.Response, error) {
			close(started)
			<-release
			return nil, nil
		}
	})
	errc := make(chan error, 1)
	go func() {
		_, err := a.Call(context.Background(), chatSend("x"))
		errc <- err
	}()
	<-started
	b.Close("going away")
	select {
	case err := <-errc:
		if err == nil || err.Error() != "connection closed" {
			t.Fatalf("Call = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Call still waits on a closed connection")
	}
	a.Close("twice is fine")
	if _, err := a.Call(ctx5(t), chatSend("y")); err == nil {
		t.Fatal("a call on a closed connection was answered")
	}
}

func TestCallEndsWhenItsContextDoes(t *testing.T) {
	t.Parallel()
	started := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	a, _ := conns(t, func(_, b *Conn) {
		b.OnRequest = func(context.Context, *pb.Request) (*pb.Response, error) {
			close(started)
			<-release
			return nil, nil
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()
	if _, err := a.Call(ctx, chatSend("x")); !errors.Is(err, context.Canceled) {
		t.Fatalf("Call = %v", err)
	}
}

func TestRequestsAreHandledAtTheSameTimeUnlessInOrderPicksThem(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var order []string
	slow := make(chan struct{})
	a, _ := conns(t, func(_, b *Conn) {
		b.InOrder = func(req *pb.Request) bool { return strings.HasPrefix(req.GetChatSend().GetText(), "ordered") }
		b.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			text := req.GetChatSend().GetText()
			if text == "slow" {
				<-slow
			}
			mu.Lock()
			order = append(order, text)
			mu.Unlock()
			return nil, nil
		}
	})
	var wg sync.WaitGroup
	wg.Go(func() {
		if _, err := a.Call(ctx5(t), chatSend("slow")); err != nil {
			t.Errorf("slow: %v", err)
		}
	})
	if _, err := a.Call(ctx5(t), chatSend("fast")); err != nil {
		t.Fatalf("a request waited behind a slow one: %v", err)
	}
	close(slow)
	wg.Wait()

	mu.Lock()
	order = nil
	mu.Unlock()
	const n = 200
	for i := range n {
		req := chatSend("ordered " + string(rune('a'+i%26)) + string(rune('a'+i/26)))
		req.Id = "o" + req.GetChatSend().GetText()
		req.Method = "chat.send"
		if err := a.Write(ctx5(t), &pb.Frame{Kind: &pb.Frame_Req{Req: req}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.Call(ctx5(t), chatSend("ordered last")); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(order) != n+1 {
		t.Fatalf("%d requests handled, want %d", len(order), n+1)
	}
	for i := range n {
		want := "ordered " + string(rune('a'+i%26)) + string(rune('a'+i/26))
		if order[i] != want {
			t.Fatalf("request %d handled was %q, want %q", i, order[i], want)
		}
	}
}

func TestMethodNameIsTheParamsCaseWithItsFirstUnderscoreAsADot(t *testing.T) {
	t.Parallel()
	cases := map[string]*pb.Request{
		"":                    {},
		"chat.send":           chatSend("x"),
		"subscribe":           {Params: &pb.Request_Subscribe{}},
		"thread.set_model":    {Params: &pb.Request_ThreadSetModel{}},
		"setup.code_create":   {Params: &pb.Request_SetupCodeCreate{}},
		"credential.revoke":   {Params: &pb.Request_CredentialRevoke{}},
		"integration.propose": {Params: &pb.Request_IntegrationPropose{}},
	}
	for want, req := range cases {
		if got := MethodName(req); got != want {
			t.Errorf("MethodName = %q, want %q", got, want)
		}
	}
}

func TestErrfFormatsItsMessage(t *testing.T) {
	t.Parallel()
	e := Errf("forbidden", "%s may not read %d files", "th_1", 3)
	if e.Code != "forbidden" || e.Message != "th_1 may not read 3 files" || e.Reason != "" || e.Counts != nil {
		t.Fatalf("Errf = %+v", e)
	}
}

// An app re-subscribing to a stream stops the pump that was pushing it: that writer giving up must not end the
// socket the rest of the app still uses.
func TestAWriterThatGivesUpLeavesTheSocketOpen(t *testing.T) {
	t.Parallel()
	got := make(chan string, 64)
	a, _ := conns(t, func(_, b *Conn) {
		b.OnEvent = func(_ context.Context, ev *pb.Event) { got <- ev.GetStreamEvent().GetId() }
	})
	ev := func(id string) *pb.Event {
		return &pb.Event{Kind: &pb.Event_StreamEvent{StreamEvent: &pb.StreamEvent{Id: id, Kind: "note"}}}
	}
	stopped, stop := context.WithCancel(context.Background())
	stop()
	_ = a.Push(stopped, ev("dropped"))
	if err := a.Push(ctx5(t), ev("after")); err != nil {
		t.Fatalf("push after a writer gave up: %v", err)
	}
	for {
		select {
		case id := <-got:
			if id == "after" {
				return
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the event pushed after it never arrived")
		}
	}
}
