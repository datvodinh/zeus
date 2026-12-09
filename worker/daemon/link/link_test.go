package link

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

func noTLS() (*tls.Config, error) { return nil, nil }

// socket is a loopback WebSocket to a broker that answers each request with serve; it returns the computer's end.
func socket(t *testing.T, serve wire.Handler) *wire.Conn {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = serve
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	ws, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	c := wire.New(ws)
	go func() { _ = c.Serve(context.WithoutCancel(t.Context())) }()
	t.Cleanup(func() { c.Close("test over") })
	return c
}

func named(name string) wire.Handler {
	return func(_ context.Context, req *pb.Request) (*pb.Response, error) {
		if req.GetMethod() == "refuse" {
			return nil, wire.Errf("forbidden", "%s says no", name)
		}
		return &pb.Response{Ok: true, Error: &pb.ErrorInfo{Message: name}}, nil
	}
}

func deadline(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestCallGoesOutOnTheCurrentConnection(t *testing.T) {
	t.Parallel()
	l := New("http://127.0.0.1:1", noTLS)
	l.Connected(socket(t, named("first")))
	res, err := l.Call(deadline(t), &pb.Request{Method: "ping"})
	if err != nil || res.GetError().GetMessage() != "first" {
		t.Fatalf("Call = %v, %v", res, err)
	}
	l.Connected(socket(t, named("second")))
	res, err = l.Call(deadline(t), &pb.Request{Method: "ping"})
	if err != nil || res.GetError().GetMessage() != "second" {
		t.Fatalf("after a new connection Call = %v, %v", res, err)
	}
}

func TestCallReturnsTheBrokersRefusalWithoutRetrying(t *testing.T) {
	t.Parallel()
	l := New("http://127.0.0.1:1", noTLS)
	l.Connected(socket(t, named("broker")))
	_, err := l.Call(deadline(t), &pb.Request{Method: "refuse"})
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != "forbidden" || we.Message != "broker says no" {
		t.Fatalf("Call = %v, want the broker's refusal", err)
	}
}

func TestCallWaitsForAConnectionWhenTheBrokerIsAway(t *testing.T) {
	t.Parallel()
	l := New("http://127.0.0.1:1", noTLS)
	conn := socket(t, named("late"))
	got := make(chan error, 1)
	go func() {
		res, err := l.Call(deadline(t), &pb.Request{Method: "ping"})
		if err == nil && res.GetError().GetMessage() != "late" {
			err = errors.New("answered by " + res.GetError().GetMessage())
		}
		got <- err
	}()
	select {
	case err := <-got:
		t.Fatalf("Call returned %v with no connection", err)
	case <-time.After(50 * time.Millisecond):
	}
	l.Connected(conn)
	select {
	case err := <-got:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Call did not go out once the broker connected")
	}
}

func TestCallGivesUpWhenItsContextEnds(t *testing.T) {
	t.Parallel()
	l := New("http://127.0.0.1:1", noTLS)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := l.Call(ctx, &pb.Request{Method: "ping"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Call with no connection = %v, want context.Canceled", err)
	}
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	l.Connected(socket(t, func(context.Context, *pb.Request) (*pb.Response, error) {
		<-block
		return nil, nil
	}))
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := l.Call(ctx, &pb.Request{Method: "ping"}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Call the broker never answers = %v, want the deadline", err)
	}
}

func TestACallOnADroppedConnectionIsSentAgainOnTheNextOne(t *testing.T) {
	t.Parallel()
	l := New("http://127.0.0.1:1", noTLS)
	arrived, block := make(chan struct{}, 1), make(chan struct{})
	t.Cleanup(func() { close(block) })
	first := socket(t, func(context.Context, *pb.Request) (*pb.Response, error) {
		arrived <- struct{}{}
		<-block
		return nil, nil
	})
	l.Connected(first)
	got := make(chan string, 1)
	go func() {
		res, err := l.Call(deadline(t), &pb.Request{Method: "ping"})
		if err != nil {
			got <- err.Error()
			return
		}
		got <- res.GetError().GetMessage()
	}()
	select {
	case <-arrived:
	case <-time.After(30 * time.Second):
		t.Fatal("the request never reached the first connection")
	}
	first.Close("broker restarting")
	l.Dropped(first)
	l.Connected(socket(t, named("second")))
	select {
	case who := <-got:
		if who != "second" {
			t.Fatalf("the call ended with %q, want the answer of the second connection", who)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the call was not retried on the new connection")
	}
}

func TestDroppedForgetsOnlyTheCurrentConnection(t *testing.T) {
	t.Parallel()
	l := New("http://127.0.0.1:1", noTLS)
	old, cur := socket(t, named("old")), socket(t, named("current"))
	l.Connected(old)
	l.Connected(cur)
	l.Dropped(old)
	res, err := l.Call(deadline(t), &pb.Request{Method: "ping"})
	if err != nil || res.GetError().GetMessage() != "current" {
		t.Fatalf("after an older connection dropped, Call = %v, %v", res, err)
	}
	l.Dropped(cur)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := l.Call(ctx, &pb.Request{Method: "ping"}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Call after the current connection dropped = %v, want it to wait", err)
	}
}

func TestHTTPClientReachesTheBrokerAtItsBaseURL(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "path "+r.URL.Path)
	}))
	t.Cleanup(srv.Close)
	c, base, err := New(srv.URL, noTLS).HTTPClient()
	if err != nil {
		t.Fatal(err)
	}
	if base != srv.URL {
		t.Fatalf("base = %q, want %q", base, srv.URL)
	}
	req, err := http.NewRequestWithContext(deadline(t), http.MethodGet, base+"/v1/download/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	if string(b) != "path /v1/download/x" {
		t.Fatalf("the broker saw %q", b)
	}
}

func TestHTTPClientFailsWhenTheMachineCertificateCannotBeLoaded(t *testing.T) {
	t.Parallel()
	want := errors.New("no certificate")
	c, base, err := New("https://broker.example", func() (*tls.Config, error) { return nil, want }).HTTPClient()
	if !errors.Is(err, want) || c != nil || base != "" {
		t.Fatalf("HTTPClient = %v, %q, %v", c, base, err)
	}
}

func TestLifeIsTheBackgroundUntilTheDaemonRuns(t *testing.T) {
	t.Parallel()
	l := New("http://127.0.0.1:1", noTLS)
	if l.Life() == nil || l.Life().Err() != nil {
		t.Fatal("before the daemon runs Life is not a live context")
	}
	ctx, cancel := context.WithCancel(context.Background())
	l.SetLife(ctx)
	cancel()
	if !errors.Is(l.Life().Err(), context.Canceled) {
		t.Fatal("Life did not end with the daemon's context")
	}
}
