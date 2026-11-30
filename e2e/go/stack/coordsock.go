package stack

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/services/gen/protocolv1"
)

// CoordSocket is a bare coordinator-service socket: a test plays the service itself, to time or check what the
// broker does with a wake's live output without a host process in between.
type CoordSocket struct {
	b     *Broker
	conn  *conn
	Wakes chan *pb.Wake
}

// DialCoordinator connects to /v1/coordinator with the broker's coordinator token and says hello.
func (b *Broker) DialCoordinator() *CoordSocket {
	b.t.Helper()
	tok, err := os.ReadFile(filepath.Join(b.DataDir, "coordinator-token"))
	if err != nil {
		b.t.Fatal(err)
	}
	h := http.Header{}
	h.Set("Authorization", "Bearer "+strings.TrimSpace(string(tok)))
	ctx, cancel := context.WithCancel(context.Background())
	ws, _, err := websocket.Dial(ctx, strings.Replace(b.URL, "http://", "ws://", 1)+"/v1/coordinator", &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		cancel()
		b.t.Fatalf("dial coordinator socket: %v", err)
	}
	c := &CoordSocket{b: b, Wakes: make(chan *pb.Wake, 64)}
	c.conn = newConn(ws, func(ev *pb.Event) {
		if w := ev.GetWake(); w != nil {
			c.Wakes <- w
		}
	})
	go c.conn.serve(ctx)
	b.t.Cleanup(func() { c.conn.close(); cancel() })
	c.Do(&pb.Request_CoordHello{CoordHello: &pb.CoordHello{Version: "test"}})
	return c
}

// Do sends a coordinator request and fails the test on error.
func (c *CoordSocket) Do(p any) *pb.Response {
	c.b.t.Helper()
	req := &pb.Request{}
	setParams(req, p)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	res, err := c.conn.call(ctx, req)
	if err != nil {
		c.b.t.Fatalf("%T: %v", p, err)
	}
	return res
}
