package coordinator

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common/modelkeys"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link"
)

// broker is the broker's end of the link.
type broker struct {
	mu   sync.Mutex
	reqs []*pb.Request
}

func (b *broker) all() []*pb.Request {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*pb.Request(nil), b.reqs...)
}

// connect is a link to a broker that answers with answer.
func connect(t testing.TB, answer func(*pb.Request) (*pb.Response, error)) (*link.Link, *broker) {
	t.Helper()
	b := &broker{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			b.mu.Lock()
			b.reqs = append(b.reqs, req)
			b.mu.Unlock()
			if answer == nil {
				return nil, nil
			}
			return answer(req)
		}
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	ws, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	c, l := wire.New(ws), link.New("", nil)
	go func() { _ = c.Serve(context.WithoutCancel(t.Context())) }()
	t.Cleanup(func() { c.Close("test over") })
	l.Connected(c)
	return l, b
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// noKeys empties the environment of every provider key.
func noKeys(t *testing.T) {
	t.Helper()
	for _, vs := range modelkeys.ByHarness {
		for _, v := range vs {
			t.Setenv(v, "")
		}
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
