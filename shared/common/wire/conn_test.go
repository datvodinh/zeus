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
func conns(t *testing.T, setup func(a, b *Conn)) *Conn {
	t.Helper()
	wa, wb := sockets(t)
	a, b := New(wa), New(wb)
	if setup != nil {
		setup(a, b)
	}
	go func() { _ = a.Serve(context.Background()) }()
	go func() { _ = b.Serve(context.Background()) }()
	t.Cleanup(func() { a.Close("test over"); b.Close("test over") })
	return a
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

func TestARequestWithNoHandlerIsABadRequest(t *testing.T) {
	t.Parallel()
	a := conns(t, nil)
	_, err := a.Call(ctx5(t), chatSend("x"))
	if we, ok := errors.AsType[*Error](err); !ok || we.Code != "bad_request" {
		t.Fatalf("err = %#v", err)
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

func TestRequestsAreHandledAtTheSameTimeUnlessInOrderPicksThem(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var order []string
	slow := make(chan struct{})
	a := conns(t, func(_, b *Conn) {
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
