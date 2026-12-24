// Package linktest is the broker as what uses the daemon's link meets it, for tests: one socket that answers requests,
// and HTTP routes beside it.
package linktest

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link"
)

// Broker is one, once something is linked to it.
type Broker struct {
	// Answer answers a request; nil is a yes with nothing in it. After Link it is changed by Answers.
	Answer func(req *pb.Request) (*pb.Response, error)
	// Ack says up to which event a batch is taken; nil takes all of it.
	Ack func(ev *pb.RunEvents) uint64
	// HTTP has the routes beside the socket.
	HTTP http.Handler
	URL  string

	mu   sync.Mutex
	reqs []*pb.Request
	seen chan struct{}
}

// Link starts the broker and is a link to it, connected.
func (b *Broker) Link(t testing.TB) *link.Link {
	t.Helper()
	b.seen = make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/socket" {
			if b.HTTP == nil {
				http.NotFound(w, r)
				return
			}
			b.HTTP.ServeHTTP(w, r)
			return
		}
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = b.serve
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	b.URL = srv.URL
	l := link.New(srv.URL, func() (*tls.Config, error) { return nil, nil })
	l.Connected(b.Dial(t))
	return l
}

// Dial opens a connection, as the daemon does each time the one before ended.
func (b *Broker) Dial(t testing.TB) *wire.Conn {
	t.Helper()
	ws, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(b.URL, "http")+"/socket", nil) //nolint:bodyclose // the websocket owns the response body
	if err != nil {
		t.Fatal(err)
	}
	conn := wire.New(ws)
	go func() { _ = conn.Serve(context.WithoutCancel(t.Context())) }()
	t.Cleanup(func() { conn.Close("test over") })
	return conn
}

func (b *Broker) serve(_ context.Context, req *pb.Request) (*pb.Response, error) {
	b.mu.Lock()
	b.reqs = append(b.reqs, req)
	answer := b.Answer
	b.mu.Unlock()
	select {
	case b.seen <- struct{}{}:
	default:
	}
	ev := req.GetRunEvents()
	if answer != nil {
		if res, err := answer(req); err != nil || ev == nil {
			return res, err
		}
	}
	if ev == nil {
		return nil, nil
	}
	upto := ev.GetFirstDseq() + uint64(len(ev.GetEvents())) - 1
	if b.Ack != nil {
		upto = b.Ack(ev)
	}
	return &pb.Response{Ok: true, Result: &pb.Response_RunEventsAck{RunEventsAck: &pb.RunEventsAck{UptoDseq: upto}}}, nil
}

// Answers changes what it answers from now on.
func (b *Broker) Answers(answer func(req *pb.Request) (*pb.Response, error)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Answer = answer
}

// All is every request so far.
func (b *Broker) All() []*pb.Request {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.reqs)
}

// Await waits for the first request that pick takes.
func (b *Broker) Await(t testing.TB, what string, pick func(*pb.Request) bool) *pb.Request {
	t.Helper()
	deadline := time.After(time.Minute)
	for {
		all := b.All()
		if i := slices.IndexFunc(all, pick); i >= 0 {
			return all[i]
		}
		select {
		case <-b.seen:
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			t.Fatalf("the broker never received %s", what)
		}
	}
}

// Approvals are those it was asked, in order.
func (b *Broker) Approvals() (all []*pb.Approval) {
	for _, r := range b.All() {
		if ap := r.GetApprovalAsk().GetApproval(); ap != nil {
			all = append(all, ap)
		}
	}
	return all
}
